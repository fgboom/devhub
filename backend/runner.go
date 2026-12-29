package main

import (
	"database/sql"
	"errors"
	"fmt"
	"net"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

type serviceKey struct {
	project int64
	index   int
}
type runtimeInfo struct {
	State     string `json:"state"`
	Run       string `json:"run,omitempty"`
	PID       int    `json:"pid,omitempty"`
	Container string `json:"container,omitempty"`
}
type runner struct {
	mu      sync.Mutex
	runs    map[serviceKey]*process
	locks   sync.Map
	closing bool
}

func newRunner() *runner                    { return &runner{runs: make(map[serviceKey]*process)} }
func (m *runner) get(k serviceKey) *process { m.mu.Lock(); defer m.mu.Unlock(); return m.runs[k] }

// Serialize configuration changes with lifecycle actions. Service indices are
// stable for the entire time a project has managed processes.
func (m *runner) guard(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		c.AbortWithStatusJSON(400, gin.H{"error": "项目编号无效"})
		return
	}
	v, _ := m.locks.LoadOrStore(id, &sync.Mutex{})
	lock := v.(*sync.Mutex)
	if !lock.TryLock() {
		c.AbortWithStatusJSON(409, gin.H{"error": "该项目正在操作中"})
		return
	}
	defer lock.Unlock()
	if c.Param("index") == "" {
		m.mu.Lock()
		for k, p := range m.runs {
			if k.project == id && p.alive() {
				m.mu.Unlock()
				c.AbortWithStatusJSON(409, gin.H{"error": "请先停止由 DevHub 启动的服务，再编辑或移除项目"})
				return
			}
		}
		m.mu.Unlock()
		c.Next()
		if c.Writer.Status() < 300 {
			m.mu.Lock()
			for k := range m.runs {
				if k.project == id {
					delete(m.runs, k)
				}
			}
			m.mu.Unlock()
		}
		return
	}
	c.Next()
}

var composeUp = regexp.MustCompile(`^docker(?: |-)compose\b.*\bup\s+(?:-d|--detach)\s+([\w.-]+)\s*$`)

func (m *runner) describe(p Project, i int, containers []Container) runtimeInfo {
	s := p.Services[i]
	if match := composeUp.FindStringSubmatch(strings.TrimSpace(s.Command)); match != nil {
		for _, c := range containers {
			if c.ComposeDir == filepath.Join(p.Path, s.Directory) && c.ComposeService == match[1] {
				return runtimeInfo{State: c.State, Container: c.ID, Run: c.StartedAt}
			}
		}
		return runtimeInfo{State: "unavailable"}
	}
	proc := m.get(serviceKey{p.ID, i})
	if proc != nil && proc.alive() {
		return runtimeInfo{State: "running", PID: proc.pid, Run: proc.id}
	}
	for _, port := range s.Ports {
		if slices.Contains(p.Ports, port.Number) {
			return runtimeInfo{State: "external"}
		}
	}
	if proc != nil {
		return runtimeInfo{State: "failed", Run: proc.id}
	}
	if strings.TrimSpace(s.Command) == "" {
		return runtimeInfo{State: "unconfigured"}
	}
	return runtimeInfo{State: "exited"}
}

func parseKey(c *gin.Context) (serviceKey, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	i, e := strconv.Atoi(c.Param("index"))
	if err != nil || e != nil || i < 0 || id < 1 {
		c.AbortWithStatus(400)
		return serviceKey{}, false
	}
	return serviceKey{id, i}, true
}
func (m *runner) control(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		k, ok := parseKey(c)
		if !ok {
			return
		}
		projects, err := localProjects(c.Request.Context(), db)
		if err != nil {
			c.JSON(500, gin.H{"error": "项目读取失败"})
			return
		}
		for _, p := range projects {
			if p.ID != k.project || k.index >= len(p.Services) {
				continue
			}
			if err := m.action(p, k, c.Param("action")); err != nil {
				c.JSON(409, gin.H{"error": err.Error()})
				return
			}
			c.Status(204)
			return
		}
		c.JSON(404, gin.H{"error": "未找到该服务，请刷新"})
	}
}
func (m *runner) action(p Project, k serviceKey, action string) error {
	s := p.Services[k.index]
	old := m.get(k)
	switch action {
	case "stop", "restart":
		if old == nil || !old.alive() {
			return errors.New("只能操作由 DevHub 启动的服务")
		}
		if err := old.stop(); err != nil {
			return err
		}
		m.mu.Lock()
		delete(m.runs, k)
		m.mu.Unlock()
		if action == "stop" {
			return nil
		}
	case "start":
		if old != nil && old.alive() {
			return errors.New("服务已启动")
		}
	default:
		return errors.New("无效操作")
	}
	command := strings.TrimSpace(s.Command)
	if command == "" {
		return errors.New("请先填写启动命令")
	}
	if composeUp.MatchString(command) {
		return errors.New("请使用关联容器操作")
	}
	dir, err := resolveFolder(p.Path, s.Directory)
	if err != nil {
		return errors.New("工作目录不可用，请检查项目配置")
	}
	for _, port := range s.Ports {
		l, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port.Number))
		if err != nil {
			return fmt.Errorf("端口 %d 被占用或不可用", port.Number)
		}
		l.Close()
	}
	m.mu.Lock()
	if m.closing {
		m.mu.Unlock()
		return errors.New("DevHub 正在关闭")
	}
	proc, err := launch(dir, command)
	if err == nil {
		m.runs[k] = proc
	}
	m.mu.Unlock()
	if err != nil {
		return fmt.Errorf("启动失败：%w", err)
	}
	select {
	case <-proc.done:
		return errors.New("进程已退出，请查看控制台日志")
	case <-time.After(400 * time.Millisecond):
		return nil
	}
}

func (m *runner) shutdown() {
	m.mu.Lock()
	m.closing = true
	var wg sync.WaitGroup
	for _, p := range m.runs {
		if p.alive() {
			wg.Go(func() { _ = p.stop() })
		}
	}
	m.mu.Unlock()
	wg.Wait()
}

type process struct {
	pid     int
	id      string
	done    chan struct{}
	mu      sync.Mutex
	lines   []string
	total   int
	partial string
}

func launch(dir, command string) (*process, error) {
	cmd := exec.Command("/bin/sh", "-c", command)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "PYTHONUNBUFFERED=1", "NO_COLOR=1")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = time.Second
	p := &process{done: make(chan struct{}), id: strconv.FormatInt(time.Now().UnixNano(), 10)}
	cmd.Stdout = p
	cmd.Stderr = p
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p.pid = cmd.Process.Pid
	go func() {
		err := cmd.Wait()
		// Clean up remaining workers if a launcher exits first.
		_ = syscall.Kill(-p.pid, syscall.SIGKILL)
		p.mu.Lock()
		if p.partial != "" {
			p.add(p.partial)
			p.partial = ""
		}
		msg := "进程已退出"
		if err != nil {
			msg += " · " + err.Error()
		}
		p.add(msg)
		p.mu.Unlock()
		close(p.done)
	}()
	return p, nil
}
func (p *process) alive() bool {
	select {
	case <-p.done:
		return false
	default:
		return true
	}
}
func (p *process) stop() error {
	if !p.alive() {
		return nil
	}
	if err := syscall.Kill(-p.pid, syscall.SIGTERM); err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}
	select {
	case <-p.done:
		return nil
	case <-time.After(4 * time.Second):
	}
	_ = syscall.Kill(-p.pid, syscall.SIGKILL)
	select {
	case <-p.done:
		return nil
	case <-time.After(2 * time.Second):
		return errors.New("停止超时，请刷新确认状态")
	}
}
func (p *process) add(line string) {
	if len(p.lines) >= 500 {
		p.lines[0] = ""
		p.lines = p.lines[1:]
	}
	p.lines = append(p.lines, strings.Clone(line))
	p.total++
}
func (p *process) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	data := p.partial + string(b)
	for {
		pos := strings.IndexByte(data, '\n')
		if pos < 0 && len(data) < 8192 {
			break
		}
		if pos < 0 || pos > 8192 {
			p.add(data[:8192])
			data = data[8192:]
		} else {
			p.add(strings.TrimSuffix(data[:pos], "\r"))
			data = data[pos+1:]
		}
	}
	p.partial = strings.Clone(data)
	return len(b), nil
}
func (m *runner) logs(c *gin.Context) {
	k, ok := parseKey(c)
	if !ok {
		return
	}
	p := m.get(k)
	if p == nil || p.id != c.Query("run") {
		c.Status(204)
		return
	}
	w := c.Writer
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no")
	w.Flush()
	tick := time.NewTicker(120 * time.Millisecond)
	defer tick.Stop()
	cursor := 0
	for {
		ended := !p.alive()
		p.mu.Lock()
		start := max(0, cursor-p.total+len(p.lines))
		lines := slices.Clone(p.lines[start:])
		cursor = p.total
		p.mu.Unlock()
		for _, line := range lines {
			if sendEvent(w, "entry", line) != nil {
				return
			}
		}
		if ended {
			sendEvent(w, "end", "")
			return
		}
		if len(lines) > 0 {
			w.Flush()
		}
		select {
		case <-c.Request.Context().Done():
			return
		case <-tick.C:
		}
	}
}
