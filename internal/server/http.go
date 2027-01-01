package server

import (
	"compress/gzip"
	"io"
	"log"
	"net/http"
	"path"
	"runtime/debug"
	"strings"
)

func acceptsGzip(r *http.Request) bool {
	if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") || strings.Contains(r.Header.Get("Connection"), "Upgrade") {
		return false
	}
	switch path.Ext(r.URL.Path) {
	case ".png", ".jpg", ".jpeg", ".gif":
		return false
	}
	return true
}

// Choose the encoding on the first write, when both the status and the
// presence of a body are known. Leave errors and pre-encoded content alone.
type response struct {
	http.ResponseWriter
	status         int
	compress, sent bool
	gz             *gzip.Writer
}

func (w *response) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *response) WriteHeader(code int) {
	if w.status != 0 {
		return
	}
	if code < 200 {
		w.ResponseWriter.WriteHeader(code)
		return
	}
	w.status = code
}

func (w *response) send(body bool) {
	if w.sent {
		return
	}
	w.sent = true
	// The file server sends an explicit 200 for files, but directory
	// listings inherit the original unmatched route's 404.
	if w.status == 0 {
		w.status = http.StatusNotFound
	}
	if body && w.compress && w.status < 300 && w.status != http.StatusNoContent && w.Header().Get("Content-Encoding") == "" {
		w.Header().Del("Content-Length")
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Add("Vary", "Accept-Encoding")
		w.gz = gzip.NewWriter(w.ResponseWriter)
	}
	w.ResponseWriter.WriteHeader(w.status)
}

func (w *response) Write(b []byte) (int, error) {
	w.send(true)
	if w.gz != nil {
		return w.gz.Write(b)
	}
	return w.ResponseWriter.Write(b)
}

func middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		out := &response{ResponseWriter: w, compress: acceptsGzip(r)}
		defer func() {
			if p := recover(); p != nil {
				if p == http.ErrAbortHandler {
					panic(p)
				}
				log.Printf("request panic: %v\n%s", p, debug.Stack())
				if !out.sent {
					out.status = http.StatusInternalServerError
				}
			}
			out.send(false)
			if out.gz != nil {
				_ = out.gz.Close()
			}
		}()
		next.ServeHTTP(out, r)
	})
}

func notFound(w http.ResponseWriter, r *http.Request) {
	// Unmatched requests historically return an empty body with gzip enabled.
	if acceptsGzip(r) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusNotFound)
	io.WriteString(w, "404 page not found")
}
