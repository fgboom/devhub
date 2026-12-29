package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

func dockerCommand(ctx context.Context, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, "docker", append([]string{"--host", "unix:///var/run/docker.sock"}, args...)...)
}

var fullID = regexp.MustCompile("^[0-9a-f]{64}$")
var localHost = regexp.MustCompile(`^(localhost|127\.0\.0\.1|\[::1\]):(5173|9000)$`)

func localGuard(c *gin.Context) {
	r := c.Request
	origin := r.Header.Get("Origin")
	site := r.Header.Get("Sec-Fetch-Site")
	if !localHost.MatchString(r.Host) || (origin != "" && origin != "http://"+r.Host) || (site != "" && site != "same-origin") || (r.Method == http.MethodPost && r.Header.Get("X-DevHub") != "1") {
		c.AbortWithStatusJSON(403, gin.H{"error": "仅允许本机 DevHub 页面访问"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
}
func dockerGuard(c *gin.Context) {
	if !fullID.MatchString(c.Param("id")) {
		c.AbortWithStatusJSON(400, gin.H{"error": "容器 ID 无效"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
}

func registerDocker(r *gin.Engine) {
	group := r.Group("/api/containers/:id", localGuard, dockerGuard)
	group.GET("/logs", streamLogs)
	var pending sync.Map
	for _, action := range []string{"start", "stop", "restart"} {
		group.POST("/"+action, func(c *gin.Context) {
			id := c.Param("id")
			if _, loaded := pending.LoadOrStore(id, true); loaded {
				c.JSON(http.StatusConflict, gin.H{"error": "该容器正在执行其他操作"})
				return
			}
			defer pending.Delete(id)
			ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
			defer cancel()
			if err := dockerCommand(ctx, "container", action, id).Run(); err != nil {
				if ctx.Err() != nil {
					c.JSON(504, gin.H{"error": "操作超时，请刷新确认实际状态"})
				} else {
					c.JSON(502, gin.H{"error": "Docker 操作失败，请检查容器状态、端口占用和 Docker 服务"})
				}
				return
			}
			c.Status(http.StatusNoContent)
		})
	}
}

// JSON framing preserves log text without interpreting embedded SSE directives.
func sendEvent(w gin.ResponseWriter, event string, text string) error {
	data, _ := json.Marshal(text)
	_, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
	if err == nil {
		w.Flush()
	}
	return err
}

func streamLogs(c *gin.Context) {
	ctx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()
	// Resolve the start boundary on the server, including after a page reload.
	inspectCtx, stopInspect := context.WithTimeout(ctx, 5*time.Second)
	out, err := dockerCommand(inspectCtx, "container", "inspect", "--format", "{{.State.Status}} {{.State.StartedAt}}", c.Param("id")).Output()
	stopInspect()
	if err != nil {
		c.Status(http.StatusBadGateway)
		return
	}
	since, err := logStart(string(out))
	if err != nil {
		c.Status(http.StatusBadGateway)
		return
	}
	if since == "" {
		c.Status(http.StatusNoContent)
		return
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		c.Status(500)
		return
	}
	defer reader.Close()
	cmd := dockerCommand(ctx, "logs", "--since", since, "--tail", "500", "--timestamps", "--follow", c.Param("id"))
	cmd.Stdout, cmd.Stderr = writer, writer
	err = cmd.Start()
	writer.Close()
	if err != nil {
		c.Status(502)
		return
	}
	defer func() {
		cancel()
		if cmd.ProcessState == nil {
			cmd.Wait()
		}
	}()
	c.Header("Content-Type", "text/event-stream; charset=utf-8")
	c.Header("X-Accel-Buffering", "no")
	c.Writer.Flush()
	// Split oversized lines so a single message cannot exhaust memory.
	buf := bufio.NewReaderSize(reader, 32*1024)
	for {
		line, readErr := buf.ReadSlice('\n')
		if len(line) > 0 {
			if sendEvent(c.Writer, "entry", strings.TrimSuffix(string(line), "\n")) != nil {
				return
			}
		}
		if readErr != nil && !errors.Is(readErr, bufio.ErrBufferFull) {
			if ctx.Err() != nil {
				return
			}
			if readErr != io.EOF || cmd.Wait() != nil {
				sendEvent(c.Writer, "failed", "无法继续读取日志，请检查容器和日志驱动")
			} else {
				sendEvent(c.Writer, "end", "日志已结束")
			}
			return
		}
	}
}

// A stopped or restarting container must never fall back to its previous logs.
func logStart(state string) (string, error) {
	fields := strings.Fields(state)
	if len(fields) != 2 {
		return "", errors.New("missing container state")
	}
	if fields[0] != "running" && fields[0] != "paused" {
		return "", nil
	}
	started, err := time.Parse(time.RFC3339Nano, fields[1])
	if err != nil || started.IsZero() {
		return "", errors.New("invalid container start time")
	}
	return fields[1], nil
}
