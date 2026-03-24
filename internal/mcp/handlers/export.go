package handlers

import (
	"context"
	"fmt"

	"github.com/goforge/goforge/internal/store"
)

type ExportHandler struct {
	Store *store.Store
}

func (h *ExportHandler) Handle(ctx context.Context, input map[string]any) (any, error) {
	projectID, ok := input["project_id"].(string)
	if ok && projectID != "" {
		if h == nil || h.Store == nil {
			return nil, fmt.Errorf("store is not configured")
		}

		storedFiles, err := h.Store.GetFiles(projectID)
		if err != nil {
			return nil, fmt.Errorf("get files: %w", err)
		}

		files := make(map[string]string, len(storedFiles))
		for _, file := range storedFiles {
			files[file.Filepath] = file.Content
		}

		zipBase64, err := zipFilesBase64(files)
		if err != nil {
			return nil, err
		}

		return map[string]any{
			"zip_base64": zipBase64,
			"file_count": len(files),
			"files":      files,
		}, nil
	}

	files, err := extractFiles(input["input"])
	if err != nil {
		files, err = extractFiles(input["files"])
	}
	if err != nil {
		return nil, err
	}

	zipBase64, err := zipFilesBase64(files)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"zip_base64": zipBase64,
		"file_count": len(files),
		"files":      files,
	}, nil
}
