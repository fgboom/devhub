package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type ProjectConfig struct {
	Description string    `json:"description"`
	Tags        string    `json:"tags"`
	Icon        string    `json:"icon"`
	Services    []Service `json:"services"`
}
type Service struct {
	Name      string `json:"name"`
	Directory string `json:"directory"`
	Command   string `json:"command"`
	Ports     []Port `json:"ports"`
}
type Port struct {
	Number   int    `json:"number"`
	Protocol string `json:"protocol"`
	Label    string `json:"label"`
	Path     string `json:"path"`
}

func (cfg *ProjectConfig) normalize() error {
	if cfg.Services == nil {
		cfg.Services = []Service{{Name: "默认服务"}}
	}
	if len(cfg.Services) == 0 {
		return fmt.Errorf("至少保留一个服务")
	}
	used := map[int]bool{}
	for i := range cfg.Services {
		svc := &cfg.Services[i]
		svc.Name = strings.TrimSpace(svc.Name)
		if svc.Name == "" {
			return fmt.Errorf("请填写第 %d 个服务名称", i+1)
		}
		svc.Directory = filepath.Clean(strings.TrimSpace(svc.Directory))
		if !filepath.IsLocal(svc.Directory) {
			return fmt.Errorf("「%s」的工作目录应为项目内的相对路径", svc.Name)
		}
		if svc.Ports == nil {
			svc.Ports = []Port{}
		}
		for _, port := range svc.Ports {
			if port.Number < 1 || port.Number > 65535 {
				return fmt.Errorf("端口范围为 1–65535")
			}
			if used[port.Number] {
				return fmt.Errorf("项目内端口 %d 重复", port.Number)
			}
			used[port.Number] = true
			switch port.Protocol {
			case "HTTP", "HTTPS", "TCP", "WS", "WSS":
			default:
				return fmt.Errorf("不支持的端口协议")
			}
		}
	}
	return nil
}

func localProjects(ctx context.Context, db *sql.DB) ([]Project, error) {
	items := []Project{}
	rows, err := db.QueryContext(ctx, "SELECT id,name,path,stack,config FROM projects ORDER BY id DESC")
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		var p Project
		var raw string
		if err := rows.Scan(&p.ID, &p.Name, &p.Path, &p.Stack, &raw); err != nil {
			return []Project{}, err
		}
		if err := json.Unmarshal([]byte(raw), &p.ProjectConfig); err != nil {
			return []Project{}, err
		}
		if err := p.normalize(); err != nil {
			return []Project{}, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func registerProjects(r *gin.Engine, db *sql.DB, m *runner) {
	group := r.Group("/api/projects", localGuard)
	r.POST("/api/folders", localGuard, browseFolders)
	group.POST("/:id/open", openFolder(db, launchFolder))
	save := func(c *gin.Context) {
		var input struct {
			Name, Path, Stack string
			ProjectConfig
		}
		if c.ShouldBindJSON(&input) != nil || !filepath.IsAbs(strings.TrimSpace(input.Path)) {
			c.JSON(400, gin.H{"error": "请输入项目目录的绝对路径"})
			return
		}
		path, err := filepath.EvalSymlinks(strings.TrimSpace(input.Path))
		if err != nil || path == "/" {
			c.JSON(400, gin.H{"error": "请选择存在且可访问的项目目录"})
			return
		}
		if info, err := os.Stat(path); err != nil || !info.IsDir() {
			c.JSON(400, gin.H{"error": "请填写文件夹路径"})
			return
		}
		name := strings.TrimSpace(input.Name)
		if name == "" {
			name = filepath.Base(path)
		}
		if err := input.normalize(); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		raw, err := json.Marshal(input.ProjectConfig)
		if err != nil {
			c.JSON(400, gin.H{"error": "配置无效"})
			return
		}
		ctx := c.Request.Context()
		status := 201
		var result sql.Result
		if key := c.Param("id"); key != "" {
			id, e := strconv.ParseInt(key, 10, 64)
			if e != nil || id < 1 {
				c.JSON(400, gin.H{"error": "项目编号无效"})
				return
			}
			status = 200
			result, err = db.ExecContext(ctx, "UPDATE OR IGNORE projects SET name=?,path=?,stack=?,config=? WHERE id=?", name, path, strings.TrimSpace(input.Stack), string(raw), id)
		} else {
			result, err = db.ExecContext(ctx, "INSERT INTO projects(name,path,stack,config) VALUES(?,?,?,?) ON CONFLICT(path) DO NOTHING", name, path, strings.TrimSpace(input.Stack), string(raw))
		}
		if err != nil {
			c.JSON(500, gin.H{"error": "项目保存失败"})
			return
		}
		if n, _ := result.RowsAffected(); n == 0 {
			c.JSON(409, gin.H{"error": "此目录已添加或项目已移除，请检查后重试"})
			return
		}
		c.JSON(status, gin.H{"name": name})
	}
	group.POST("", save)
	group.POST("/:id", m.guard, save)
	group.POST("/:id/services/:index/:action", m.guard, m.control(db))
	group.GET("/:id/services/:index/logs", m.logs)
	group.POST("/:id/remove", m.guard, func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id < 1 {
			c.JSON(400, gin.H{"error": "项目编号无效"})
			return
		}
		result, err := db.ExecContext(c.Request.Context(), "DELETE FROM projects WHERE id=?", id)
		if err != nil {
			c.JSON(500, gin.H{"error": "移除失败"})
			return
		}
		if n, _ := result.RowsAffected(); n == 0 {
			c.JSON(404, gin.H{"error": "项目已不存在"})
			return
		}
		c.Status(204)
	})
}
