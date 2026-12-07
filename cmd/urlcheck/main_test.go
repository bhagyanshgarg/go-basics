package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		time.Sleep(50 * time.Millisecond)
	}))
}

func TestReadURLs(t *testing.T) {
	p := filepath.Join(t.TempDir(), "u.txt")
	os.WriteFile(p, []byte("http://a\n\n  http://b  \n"), 0o644)
	got, err := readURLs(p)
	if err != nil || len(got) != 2 || got[1] != "http://b" {
		t.Errorf("got %v, %v", got, err)
	}
	if _, err := readURLs(filepath.Join(t.TempDir(), "none")); err == nil {
		t.Error("expected error for missing file")
	}
}

func TestConcurrentMatchesSequentialAndIsFaster(t *testing.T) {
	srv := newServer()
	defer srv.Close()
	var urls []string
	for i := 0; i < 20; i++ {
		urls = append(urls, srv.URL+"/ok")
	}
	urls = append(urls, srv.URL+"/missing")

	t0 := time.Now()
	seq := checkSequential(context.Background(), urls)
	seqTime := time.Since(t0)
	t0 = time.Now()
	con := checkConcurrent(context.Background(), urls, 5)
	conTime := time.Since(t0)

	if len(seq) != len(urls) || len(con) != len(urls) {
		t.Fatalf("got %d and %d results, want %d", len(seq), len(con), len(urls))
	}
	if conTime >= seqTime/2 {
		t.Errorf("concurrent %v not clearly faster than sequential %v", conTime, seqTime)
	}
	notFound := 0
	for _, r := range con {
		if r.Status == "404 Not Found" {
			notFound++
		}
	}
	if notFound != 1 {
		t.Errorf("404 count = %d, want 1", notFound)
	}
}

func TestTimeout(t *testing.T) {
	srv := newServer()
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	for _, r := range checkConcurrent(ctx, []string{srv.URL, srv.URL}, 2) {
		if describe(r) != "timed out" {
			t.Errorf("got %q, want timed out", describe(r))
		}
	}
}
