package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"

	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type Project struct {
	ProjectConfig
	Runtime []runtimeInfo `json:"runtime"`
	ID      int64         `json:"id"`
	Name    string        `json:"name"`
	Path    string        `json:"path"`
	Stack   string        `json:"stack"`
	Ports   []int         `json:"ports"`
}
type Container struct {
	ComposeDir     string   `json:"composeDir,omitempty"`
	ComposeService string   `json:"composeService,omitempty"`
	Name           string   `json:"name"`
	ID             string   `json:"id"`
	Image          string   `json:"image"`
	State          string   `json:"state"`
	StartedAt      string   `json:"startedAt"`
	Network        string   `json:"network"`
	Ports          []string `json:"ports"`
	Compose        string   `json:"compose"`
}

type binding struct{ HostPort string }
type inspection struct {
	Container
	Published, Configured map[string][]binding
}

func (record inspection) result() Container {
	c := record.Container
	c.Name = strings.TrimPrefix(c.Name, "/")
	c.Ports = []string{}
	ports := record.Published
	if c.State != "running" && len(record.Configured) > 0 {
		ports = record.Configured
	}
	for target, bindings := range ports {
		for _, b := range bindings {
			if b.HostPort == "" {
				continue
			}
			item := b.HostPort + " → " + target
			if !slices.Contains(c.Ports, item) {
				c.Ports = append(c.Ports, item)
			}
		}
	}
	slices.Sort(c.Ports)
	return c
}

// Ask the CLI only for display metadata, never environment variables or commands.
const inspectTemplate = `{"composeDir":{{json (index .Config.Labels "com.docker.compose.project.working_dir")}},"composeService":{{json (index .Config.Labels "com.docker.compose.service")}},"id":{{json .Id}},"name":{{json .Name}},"image":{{json .Config.Image}},"state":{{json .State.Status}},"startedAt":{{json .State.StartedAt}},"network":{{json .HostConfig.NetworkMode}},"compose":{{json (index .Config.Labels "com.docker.compose.project")}},"published":{{json .NetworkSettings.Ports}},"configured":{{json .HostConfig.PortBindings}}}`

func dockerContainers(ctx context.Context) ([]Container, error) {
	items := []Container{}
	docker := func(args ...string) ([]byte, error) {
		return dockerCommand(ctx, args...).Output()
	}
	out, err := docker("ps", "-aq", "--no-trunc")
	if err != nil {
		return items, err
	}
	ids := strings.Fields(string(out))
	if len(ids) == 0 {
		return items, nil
	}
	out, err = docker(append([]string{"container", "inspect", "--format", inspectTemplate}, ids...)...)
	if err != nil {
		return items, err
	}
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var record inspection
		if err := dec.Decode(&record); err == io.EOF {
			break
		} else if err != nil {
			return items, err
		}
		items = append(items, record.result())
	}
	slices.SortFunc(items, func(a, b Container) int { return strings.Compare(a.Name, b.Name) })
	return items, nil
}

func discovery(db *sql.DB, m *runner) gin.HandlerFunc {
	return func(c *gin.Context) {
		host, _, err := net.SplitHostPort(c.Request.Host)
		if err != nil {
			host = c.Request.Host
		}
		if host != "localhost" && host != "127.0.0.1" && host != "::1" {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 6*time.Second)
		defer cancel()
		projects, localErr := localProjects(ctx, db)
		containers, dockerErr := dockerContainers(ctx)
		warnings := []string{}
		if localErr == nil && len(projects) > 0 {
			if err := detectListeners(ctx, projects); err != nil {
				log.Print(err)
				warnings = append(warnings, "无法读取本地 TCP 监听状态，未检测的项目仅在全部中显示。")
			}
		}
		for i, p := range projects {
			for j := range p.Services {
				projects[i].Runtime = append(projects[i].Runtime, m.describe(p, j, containers))
			}
		}
		if localErr != nil {
			log.Print(localErr)
			warnings = append(warnings, "无法读取已保存的本地项目。")
		}
		if dockerErr != nil {
			log.Print(dockerErr)
			warnings = append(warnings, "无法读取 Docker，请检查本机 Docker 服务和套接字权限。")
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, gin.H{"projects": projects, "containers": containers, "warnings": warnings, "dockerAvailable": dockerErr == nil, "localAvailable": localErr == nil, "scannedAt": time.Now().UTC()})
	}
}
