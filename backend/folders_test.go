package main

import (
	"context"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFolders(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"web app", "private"} {
		if err := os.Mkdir(filepath.Join(root, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"link", "..", "/", "missing"} {
		if _, err := resolveFolder(root, bad); err == nil {
			t.Fatal(bad)
		}
	}
	db, err := openDatabase(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`INSERT INTO projects(name,path,stack,config) VALUES('test',?,'','{"services":[{"directory":"web app"}]}')`, root); err != nil {
		t.Fatal(err)
	}
	opened := ""
	r := gin.New()
	r.POST("/open/:id", localGuard, openFolder(db, func(_ context.Context, path string) error { opened = path; return nil }))
	r.POST("/browse", localGuard, browseFolders)
	check := func(url, body string, status int) string {
		t.Helper()
		req := httptest.NewRequest("POST", "http://127.0.0.1:5173"+url, strings.NewReader(body))
		req.Header.Set("X-DevHub", "1")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatal(w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	if !strings.Contains(check("/browse", `{"root":"`+root+`"}`, 200), "web app") {
		t.Fatal("missing directory")
	}
	check("/open/1", `{"directory":"private"}`, 403)
	check("/open/1", `{"directory":"web app"}`, 204)
	if opened != filepath.Join(root, "web app") {
		t.Fatal(opened)
	}
}
