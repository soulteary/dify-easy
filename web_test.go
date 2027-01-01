package main

import (
	"compress/gzip"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/soulteary/dify-easy/internal/server"
)

func TestServeWeb(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		h := server.Handler("web", EmbedFS, embedded)
		for _, p := range []string{"/", "/app/main.js"} {
			r := httptest.NewRequest("GET", p, nil)
			r.Header.Set("Accept-Encoding", "gzip")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 200 || w.Header().Get("Content-Encoding") != "gzip" {
				t.Fatalf("embedded=%v path=%s status %d %v", embedded, p, w.Code, w.Header())
			}
			zr, err := gzip.NewReader(w.Body)
			if err != nil {
				t.Fatal(err)
			}
			got, err := io.ReadAll(zr)
			zr.Close()
			if err != nil {
				t.Fatal(err)
			}
			if p == "/" {
				p = "/index.html"
			}
			want, err := EmbedFS.ReadFile("web" + p)
			if err != nil || string(got) != string(want) {
				t.Errorf("embedded=%v wrong content for %s: %v", embedded, p, err)
			}
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/missing", nil))
		want := "404 page not found"
		if embedded {
			want += "\n"
		}
		if w.Code != 404 || w.Body.String() != want {
			t.Errorf("embedded=%v %d %q", embedded, w.Code, w.Body.String())
		}
	}
	h := server.Handler("unknown", EmbedFS, true)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 500 || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Errorf("%d %v", w.Code, w.Header())
	}
}
