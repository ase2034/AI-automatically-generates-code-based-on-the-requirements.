package api

import (
	"net/http"
	"strings"
)

func (a *API) SetupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/generate", a.HandleGenerate)
	mux.HandleFunc("/api/v1/projects/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/v1/projects/")
		parts := strings.Split(path, "/")
		id := parts[0]
		if id == "" {
			http.NotFound(w, r)
			return
		}
		if len(parts) > 1 && parts[1] == "export" {
			a.HandleExport(w, r, id)
			return
		}
		a.HandleGetProject(w, r, id)
	})
	mux.HandleFunc("/api/v1/skills", a.HandleListSkills)
}
