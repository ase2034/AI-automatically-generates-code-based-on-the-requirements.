package api

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/goforge/goforge/internal/agent"
	"github.com/goforge/goforge/internal/sandbox"
	"github.com/goforge/goforge/internal/skill"
	"github.com/goforge/goforge/internal/store"
)

type API struct {
	Store      *store.Store
	Hub        *Hub
	Claude     *agent.ClaudeClient
	Executor   agent.ToolExecutor
	Skills     *skill.Registry
	Sandbox    *sandbox.Runner
	MaxRetries int
}

func (a *API) HandleGenerate(w http.ResponseWriter, r *http.Request) {
	if a.Store == nil {
		http.Error(w, "store not configured", http.StatusInternalServerError)
		return
	}

	var req struct {
		Requirement string `json:"requirement"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Requirement) == "" {
		http.Error(w, "requirement is required", http.StatusBadRequest)
		return
	}

	id, err := a.Store.CreateProject(req.Requirement)
	if err != nil {
		http.Error(w, "failed to create project", http.StatusInternalServerError)
		return
	}

	status := "pending"
	if a.Executor != nil || a.Claude != nil {
		status = "generating"
		go a.runGeneration(id, req.Requirement)
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"project_id": id,
		"status":     status,
	})
}

func (a *API) HandleGetProject(w http.ResponseWriter, r *http.Request, id string) {
	if a.Store == nil {
		http.Error(w, "store not configured", http.StatusInternalServerError)
		return
	}

	project, err := a.Store.GetProject(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "project not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to load project", http.StatusInternalServerError)
		return
	}

	files, err := a.Store.GetFiles(id)
	if err != nil {
		http.Error(w, "failed to load project files", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":          project.ID,
		"requirement": project.Requirement,
		"status":      project.Status,
		"files":       files,
		"created_at":  project.CreatedAt,
		"updated_at":  project.UpdatedAt,
	})
}

func (a *API) HandleExport(w http.ResponseWriter, r *http.Request, id string) {
	if a.Store == nil {
		http.Error(w, "store not configured", http.StatusInternalServerError)
		return
	}

	files, err := a.Store.GetFiles(id)
	if err != nil || len(files) == 0 {
		http.Error(w, "project not found or empty", http.StatusNotFound)
		return
	}

	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for _, file := range files {
		entry, err := writer.Create(file.Filepath)
		if err != nil {
			http.Error(w, "failed to create archive", http.StatusInternalServerError)
			return
		}
		if _, err := entry.Write([]byte(file.Content)); err != nil {
			http.Error(w, "failed to write archive", http.StatusInternalServerError)
			return
		}
	}
	if err := writer.Close(); err != nil {
		http.Error(w, "failed to finalize archive", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=goforge-project.zip")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}

func (a *API) HandleListSkills(w http.ResponseWriter, r *http.Request) {
	if a.Skills == nil {
		writeJSON(w, http.StatusOK, []*skill.Skill{})
		return
	}
	writeJSON(w, http.StatusOK, a.Skills.All())
}

func (a *API) runGeneration(projectID, requirement string) {
	executor := a.Executor
	if executor == nil {
		executor = a.Claude
	}
	if executor == nil {
		_ = a.Store.UpdateProjectStatus(projectID, "pending")
		return
	}

	_ = a.Store.UpdateProjectStatus(projectID, "generating")

	callback := func(event agent.StepEvent) {
		_ = a.Store.SaveEvent(projectID, event.StepName, event.EventType, event.Payload)
		if a.Hub != nil {
			a.Hub.Broadcast(projectID, WSMessage{
				StepName:  event.StepName,
				EventType: event.EventType,
				Payload:   event.Payload,
			})
		}
	}

	engine := agent.NewEngine(executor, callback, a.maxRetries())
	engine.SetRuleProvider(a.Skills)
	if err := engine.Run(context.Background(), requirement); err != nil {
		_ = a.Store.UpdateProjectStatus(projectID, "failed")
		_ = a.Store.SaveEvent(projectID, "engine", "error", err.Error())
		return
	}

	if err := a.persistGeneratedFiles(projectID, engine.Steps()); err != nil {
		_ = a.Store.UpdateProjectStatus(projectID, "failed")
		_ = a.Store.SaveEvent(projectID, "engine", "error", err.Error())
		return
	}

	_ = a.Store.UpdateProjectStatus(projectID, "completed")
}

func (a *API) persistGeneratedFiles(projectID string, steps []agent.Step) error {
	for _, step := range steps {
		if step.Tool != "generate_code" && step.Tool != "generate_test" && step.Tool != "generate_frontend" {
			continue
		}

		files := extractFiles(step.Output)
		for path, content := range files {
			if err := a.Store.SaveFile(projectID, path, content, inferFileType(path, step.Tool)); err != nil {
				return fmt.Errorf("save generated file %s: %w", path, err)
			}
		}
	}
	return nil
}

func (a *API) maxRetries() int {
	if a.MaxRetries <= 0 {
		return 3
	}
	return a.MaxRetries
}

func extractFiles(raw string) map[string]string {
	var payload struct {
		Files map[string]string `json:"files"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err == nil && len(payload.Files) > 0 {
		return payload.Files
	}

	var generic map[string]any
	if err := json.Unmarshal([]byte(raw), &generic); err != nil {
		return nil
	}
	filesValue, ok := generic["files"]
	if !ok {
		return nil
	}

	switch files := filesValue.(type) {
	case map[string]any:
		out := make(map[string]string, len(files))
		for path, content := range files {
			out[path] = fmt.Sprintf("%v", content)
		}
		return out
	case []any:
		out := make(map[string]string, len(files))
		for _, item := range files {
			file, ok := item.(map[string]any)
			if !ok {
				continue
			}
			name, _ := file["filename"].(string)
			code, _ := file["code"].(string)
			if name != "" {
				out[name] = code
			}
		}
		return out
	default:
		return nil
	}
}

func inferFileType(path string, stepTool string) string {
	switch filepath.Ext(path) {
	case ".go":
		if strings.HasSuffix(path, "_test.go") {
			return "test"
		}
		return "go"
	case ".tsx", ".ts", ".jsx", ".js":
		return "tsx"
	case ".yaml", ".yml":
		return "yaml"
	default:
		if stepTool == "generate_frontend" {
			return "tsx"
		}
		return "other"
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
