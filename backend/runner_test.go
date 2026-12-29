package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestServiceLifecycle(t *testing.T) {
	m := newRunner()
	defer m.shutdown()
	key := serviceKey{1, 0}
	p := Project{ID: 1, Path: t.TempDir(), ProjectConfig: ProjectConfig{Services: []Service{{Directory: ".", Command: "echo stdout; echo stderr >&2; sleep 60"}}}}
	if err := m.action(p, key, "start"); err != nil {
		t.Fatal(err)
	}
	first := m.get(key)
	if err := m.action(p, key, "start"); err == nil {
		t.Fatal("duplicate accepted")
	}
	if err := m.action(p, key, "restart"); err != nil {
		t.Fatal(err)
	}
	second := m.get(key)
	if first.alive() || first.id == second.id || !second.alive() {
		t.Fatal("stale run")
	}
	if err := m.action(p, key, "stop"); err != nil {
		t.Fatal(err)
	}
	if second.alive() || m.get(key) != nil {
		t.Fatal("not stopped")
	}
	p.Services[0].Command = "echo last-error >&2; exit 3"
	if err := m.action(p, key, "start"); err == nil {
		t.Fatal("exit not detected")
	}
	failed := m.get(key)
	select {
	case <-failed.done:
	case <-time.After(time.Second):
		t.Fatal("process did not exit")
	}
	r := gin.New()
	r.GET("/:id/:index", m.logs)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/1/0?run="+failed.id, nil))
	if !strings.Contains(w.Body.String(), "last-error") || strings.Contains(w.Body.String(), "stdout") || !strings.Contains(w.Body.String(), "event: end") {
		t.Fatal(w.Body)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/1/0?run="+first.id, nil))
	if w.Code != 204 {
		t.Fatal(w.Code)
	}
}
func TestExternalAndConflict(t *testing.T) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	port := l.Addr().(*net.TCPAddr).Port
	m := newRunner()
	p := Project{ID: 1, Path: t.TempDir(), Ports: []int{port}, ProjectConfig: ProjectConfig{Services: []Service{{Directory: ".", Command: "echo test", Ports: []Port{{Number: port}}}}}}
	if m.describe(p, 0, nil).State != "external" {
		t.Fatal("not external")
	}
	for _, action := range []string{"start", "stop", "restart"} {
		if m.action(p, serviceKey{1, 0}, action) == nil {
			t.Fatal(action)
		}
	}
	p.Services[0].Command = "docker compose -f stack.yml up -d app"
	r := m.describe(p, 0, []Container{{ID: "demo", ComposeService: "app", ComposeDir: p.Path, State: "running"}})
	if r.Container != "demo" {
		t.Fatal(r)
	}
}
func TestLogLimit(t *testing.T) {
	p := new(process)
	for i := 0; i < 520; i++ {
		fmt.Fprintln(p, i)
	}
	if len(p.lines) != 500 || p.lines[0] != "20" || p.lines[499] != "519" {
		t.Fatal(len(p.lines))
	}
}
