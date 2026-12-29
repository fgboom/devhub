package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestHealth(t *testing.T) {
	db, err := openDatabase(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	r := router(db)
	check := func(want int) {
		t.Helper()
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/health", nil))
		if w.Code != want {
			t.Errorf("want %d, got %d: %s", want, w.Code, w.Body)
		}
	}
	check(http.StatusOK)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	check(http.StatusServiceUnavailable)
}
