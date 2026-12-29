package main

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDockerPorts(t *testing.T) {
	item := inspection{Container: Container{Name: "/demo", State: "exited"}, Configured: map[string][]binding{"80/tcp": {{"8000"}}}, Published: map[string][]binding{"80/tcp": {{"9000"}, {"9000"}}}}
	if c := item.result(); c.Name != "demo" || !slices.Equal(c.Ports, []string{"8000 → 80/tcp"}) {
		t.Fatal(c)
	}
	item.State = "running"
	if c := item.result(); !slices.Equal(c.Ports, []string{"9000 → 80/tcp"}) {
		t.Fatal(c)
	}
}

func TestAssignPorts(t *testing.T) {
	items := []Project{{Path: "/work/app"}, {Path: "/work/ap"}}
	assignPorts(items, `LISTEN 0 128 [::]:9000 [::]:* users:(("api",pid=1,fd=4))
LISTEN 0 128 127.0.0.1:5173 *:* users:(("node",pid=1,fd=5))
LISTEN 0 128 *:9000 *:* users:(("api",pid=1,fd=6))
LISTEN 0 128 *:4000 *:* users:(("other",pid=2,fd=6))`, func(pid string) (string, error) {
		if pid == "1" {
			return "/work/app/src", nil
		}
		return "/work/apple", nil
	})
	if !slices.Equal(items[0].Ports, []int{5173, 9000}) || items[1].Ports == nil || len(items[1].Ports) > 0 {
		t.Fatal(items)
	}
}

func TestManualProject(t *testing.T) {
	dir := t.TempDir()
	db, err := openDatabase(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := router(db)
	post := func(url, body string, want int) {
		t.Helper()
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "http://127.0.0.1:5173/api/projects"+url, strings.NewReader(body))
		req.Header.Set("X-DevHub", "1")
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%d: %s", w.Code, w.Body)
		}
	}
	post("", `{"path":"relative"}`, 400)
	post("", `{"path":"`+dir+`"}`, 201)
	post("", `{"path":"`+dir+`/."}`, 409)
	items, err := localProjects(context.Background(), db)
	if err != nil || len(items) != 1 || items[0].Name != filepath.Base(dir) {
		t.Fatal(items, err)
	}
	post("/1", `{"path":"`+dir+`","services":[{"name":"web","ports":[{"protocol":"HTTP","number":8080},{"protocol":"TCP","number":9999}]},{"name":"worker"}]}`, 200)
	post("/1", `{"path":"`+dir+`","services":[{"name":"bad","ports":[{"protocol":"HTTP","number":99999}]}]}`, 400)
	items, err = localProjects(context.Background(), db)
	if err != nil || len(items) != 1 || len(items[0].Services) != 2 || len(items[0].Services[0].Ports) != 2 {
		t.Fatal(items, err)
	}
	post("/1/remove", "", 204)
	post("/1/remove", "", 404)
}
