package main

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDockerGuard(t *testing.T) {
	r := gin.New()
	registerDocker(r)
	base := "/api/containers/" + strings.Repeat("a", 64)
	for _, tc := range []struct {
		method, path, host, origin, header string
		want                               int
	}{
		{"GET", base + "/stop", "localhost:9000", "", "", 404},
		{"POST", base + "/remove", "localhost:9000", "", "1", 404},
		{"POST", base + "/restart", "localhost:5173", "http://other.test", "1", 403},
		{"POST", base + "/stop", "localhost:5173", "", "", 403},
		{"GET", base + "/logs", "other.test:5173", "", "", 403},
		{"POST", "/api/containers/--help/start", "127.0.0.1:9000", "", "1", 400},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Host = tc.host
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("X-DevHub", tc.header)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%v got %d", tc, w.Code)
		}
	}
}

func TestCurrentRun(t *testing.T) {
	const started = "2026-12-25T09:25:22.123456789Z"
	for _, status := range []string{"running", "paused", "exited", "created", "restarting", "dead"} {
		want := ""
		if status == "running" || status == "paused" {
			want = started
		}
		since, err := logStart(status + " " + started)
		if since != want || err != nil {
			t.Errorf("%s: %q, %v", status, since, err)
		}
	}
	for _, bad := range []string{"", "running invalid", "running 0001-01-01T00:00:00Z"} {
		if _, err := logStart(bad); err == nil {
			t.Error("accepted invalid start time")
		}
	}
}
