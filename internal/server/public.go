package server

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"strings"
)

func InternalServer(host string, port int, dirRoot string, embedFS embed.FS, embedMode bool) {
	if err := http.ListenAndServe(fmt.Sprintf("%s:%d", host, port), Handler(dirRoot, embedFS, embedMode)); err != nil {
		log.Print(err)
	}
}

// Handler serves either the embedded application or a local working copy.
func Handler(dirRoot string, embedFS embed.FS, embedMode bool) http.Handler {
	if !embedMode {
		_ = os.MkdirAll(dirRoot, os.ModePerm)
		disk := os.DirFS(dirRoot)
		files := http.FileServerFS(disk)
		return middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			name := path.Clean(strings.TrimPrefix(r.URL.Path, "/"))
			if _, err := fs.Stat(disk, name); err != nil || strings.Contains(name, "\\") || strings.Contains(name, "..") {
				notFound(w, r)
				return
			}
			files.ServeHTTP(w, r)
		}))
	}
	root := strings.TrimSpace(dirRoot)
	if root == "" {
		root = "."
	}
	sub, err := fs.Sub(embedFS, root)
	if err == nil {
		_, err = fs.Stat(embedFS, root)
	}
	if err != nil {
		data, _ := json.Marshal(map[string]string{"message": "initialization of embed folder failed", "error": err.Error()})
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusInternalServerError)
			w.Write(data)
		})
	}
	return middleware(http.FileServerFS(sub))
}
