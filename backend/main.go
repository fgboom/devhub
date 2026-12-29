package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "modernc.org/sqlite"
)

func openDatabase(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS projects (
 id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, path TEXT NOT NULL UNIQUE, stack TEXT NOT NULL
)`); err != nil {
		db.Close()
		return nil, err
	}
	var hasConfig bool
	if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_table_info('projects') WHERE name='config')").Scan(&hasConfig); err != nil {
		db.Close()
		return nil, err
	}
	if !hasConfig {
		if _, err := db.Exec("ALTER TABLE projects ADD COLUMN config TEXT NOT NULL DEFAULT '{}'"); err != nil {
			db.Close()
			return nil, err
		}
	}
	return db, nil
}

func router(db *sql.DB) *gin.Engine {
	return buildRouter(db, newRunner())
}
func buildRouter(db *sql.DB, m *runner) *gin.Engine {
	r := gin.Default()
	r.GET("/api/discovery", discovery(db, m))
	registerProjects(r, db, m)
	registerDocker(r)
	r.GET("/api/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		var version int
		if err := db.QueryRowContext(ctx, "PRAGMA schema_version").Scan(&version); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "database": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "database": "connected"})
	})
	return r
}

func run() error {
	path, err := filepath.Abs("devhub.db")
	if err != nil {
		return err
	}
	db, err := openDatabase(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer db.Close()
	log.Printf("SQLite: %s", path)
	m := newRunner()
	defer m.shutdown()
	r := buildRouter(db, m)
	if err := r.SetTrustedProxies(nil); err != nil {
		return err
	}
	server := &http.Server{Addr: "127.0.0.1:9000", Handler: r, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("DevHub API: http://%s/api/health", server.Addr)
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	go func() { <-ctx.Done(); server.Close() }()
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
