package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

// Keep service folders inside their project even through symlinks.
func resolveFolder(root, relative string) (string, error) {
	if !filepath.IsAbs(root) || !filepath.IsLocal(relative) {
		return "", errors.New("目录路径无效")
	}
	base, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	path, err := filepath.EvalSymlinks(filepath.Join(base, relative))
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(base, path)
	if err != nil || !filepath.IsLocal(rel) {
		return "", errors.New("超出项目目录")
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return "", errors.New("目录不可用")
	}
	return path, nil
}

func browseFolders(c *gin.Context) {
	var req struct{ Root, Directory string }
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(400, gin.H{"error": "目录路径无效"})
		return
	}
	if req.Root == "" {
		req.Root, _ = os.UserHomeDir()
	}
	if req.Directory == "" {
		req.Directory = "."
	}
	path, err := resolveFolder(req.Root, req.Directory)
	if err != nil {
		c.JSON(400, gin.H{"error": "无法访问该目录，请检查路径"})
		return
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		c.JSON(403, gin.H{"error": "没有权限读取此目录"})
		return
	}
	names := []string{}
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	c.JSON(200, gin.H{"path": path, "folders": names})
}

func openFolder(db *sql.DB, launch func(context.Context, string) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct{ Directory string }
		if c.ShouldBindJSON(&req) != nil {
			c.AbortWithStatus(400)
			return
		}
		var root string
		var raw string
		var config ProjectConfig
		if db.QueryRowContext(c.Request.Context(), "SELECT path,config FROM projects WHERE id=?", c.Param("id")).Scan(&root, &raw) != nil || json.Unmarshal([]byte(raw), &config) != nil {
			c.JSON(404, gin.H{"error": "请刷新项目后重试"})
			return
		}
		allowed := req.Directory == "."
		for _, s := range config.Services {
			if req.Directory == s.Directory {
				allowed = true
			}
		}
		if !allowed {
			c.JSON(403, gin.H{"error": "仅可打开已登记目录"})
			return
		}
		path, err := resolveFolder(root, req.Directory)
		if err != nil {
			c.JSON(400, gin.H{"error": "目录不存在或不在项目内"})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
		defer cancel()
		if launch(ctx, path) != nil {
			c.JSON(502, gin.H{"error": "无法打开文件管理器，请复制路径"})
			return
		}
		c.Status(204)
	}
}

func launchFolder(ctx context.Context, path string) error {
	return exec.CommandContext(ctx, "xdg-open", path).Run()
}
