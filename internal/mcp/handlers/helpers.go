package handlers

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/goforge/goforge/internal/skill"
)

type LLM interface {
	ExecuteWithRules(ctx context.Context, tool, input, skillRules string) (string, error)
}

func readString(input map[string]any, key string) string {
	value, ok := input[key]
	if !ok {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprintf("%v", value)
}

func cleanJSON(raw string) string {
	cleaned := strings.TrimSpace(raw)

	if strings.HasPrefix(cleaned, "```") {
		lines := strings.Split(cleaned, "\n")
		if len(lines) > 0 {
			lines = lines[1:]
		}
		if len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "```" {
			lines = lines[:len(lines)-1]
		}
		cleaned = strings.Join(lines, "\n")
	}

	start := strings.Index(cleaned, "{")
	end := strings.LastIndex(cleaned, "}")
	if start >= 0 && end > start {
		cleaned = cleaned[start : end+1]
	}

	return strings.TrimSpace(cleaned)
}

func decodeJSONObject(raw string) (map[string]any, error) {
	var object map[string]any
	if err := json.Unmarshal([]byte(cleanJSON(raw)), &object); err != nil {
		return nil, fmt.Errorf("decode json object: %w", err)
	}
	return object, nil
}

func decodeBundle(raw any) (map[string]any, error) {
	switch value := raw.(type) {
	case nil:
		return nil, fmt.Errorf("missing bundle input")
	case map[string]any:
		return value, nil
	case string:
		return decodeJSONObject(value)
	default:
		body, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("marshal bundle: %w", err)
		}
		return decodeJSONObject(string(body))
	}
}

func extractFiles(raw any) (map[string]string, error) {
	switch value := raw.(type) {
	case nil:
		return nil, fmt.Errorf("missing files")
	case map[string]string:
		files := make(map[string]string, len(value))
		for name, content := range value {
			files[name] = content
		}
		return files, nil
	case map[string]any:
		if nested, ok := value["files"]; ok {
			if files, err := extractFiles(nested); err == nil && len(files) > 0 {
				return files, nil
			}
		}

		files := make(map[string]string)
		for name, content := range value {
			switch content.(type) {
			case map[string]any, []any:
				continue
			default:
				files[name] = fmt.Sprintf("%v", content)
			}
		}
		if len(files) == 0 {
			return nil, fmt.Errorf("no files found in object")
		}
		return files, nil
	case string:
		var direct map[string]string
		if err := json.Unmarshal([]byte(cleanJSON(value)), &direct); err == nil && len(direct) > 0 {
			return direct, nil
		}

		object, err := decodeJSONObject(value)
		if err != nil {
			return nil, err
		}
		return extractFiles(object)
	default:
		return nil, fmt.Errorf("unsupported files payload type %T", raw)
	}
}

func mergeFiles(parts ...map[string]string) map[string]string {
	merged := make(map[string]string)
	for _, part := range parts {
		for name, content := range part {
			merged[name] = content
		}
	}
	return merged
}

func callStructuredLLM(ctx context.Context, llm LLM, tool, prompt, skillRules string) (map[string]any, error) {
	if llm == nil {
		return nil, nil
	}

	raw, err := llm.ExecuteWithRules(ctx, tool, prompt, skillRules)
	if err != nil {
		return nil, err
	}

	return decodeJSONObject(raw)
}

func ensureFiles(result map[string]any, defaults map[string]string) map[string]any {
	if result == nil {
		result = make(map[string]any)
	}

	current, err := extractFiles(result)
	if err != nil || len(current) == 0 {
		result["files"] = defaults
		return result
	}

	result["files"] = mergeFiles(defaults, current)
	return result
}

func fileTree(files map[string]string) string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)

	var b strings.Builder
	for _, name := range names {
		fmt.Fprintf(&b, "- %s\n", name)
	}
	return strings.TrimSpace(b.String())
}

func zipFilesBase64(files map[string]string) (string, error) {
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			return "", fmt.Errorf("create zip entry: %w", err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			return "", fmt.Errorf("write zip entry: %w", err)
		}
	}
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("close zip: %w", err)
	}

	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func compactJSON(value any) string {
	body, _ := json.Marshal(value)
	return string(body)
}

func toStringSlice(value any) []string {
	switch raw := value.(type) {
	case []string:
		return append([]string(nil), raw...)
	case []any:
		out := make([]string, 0, len(raw))
		for _, item := range raw {
			out = append(out, fmt.Sprintf("%v", item))
		}
		return out
	default:
		return nil
	}
}

func decodeRules(raw any) ([]skill.Rule, error) {
	switch value := raw.(type) {
	case nil:
		return nil, nil
	case []skill.Rule:
		return append([]skill.Rule(nil), value...), nil
	case []any:
		body, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("marshal rules: %w", err)
		}
		var rules []skill.Rule
		if err := json.Unmarshal(body, &rules); err != nil {
			return nil, fmt.Errorf("decode rules: %w", err)
		}
		return rules, nil
	case string:
		var rules []skill.Rule
		if err := json.Unmarshal([]byte(cleanJSON(value)), &rules); err != nil {
			return nil, fmt.Errorf("decode rules string: %w", err)
		}
		return rules, nil
	default:
		body, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("marshal rules payload: %w", err)
		}
		var rules []skill.Rule
		if err := json.Unmarshal(body, &rules); err != nil {
			return nil, fmt.Errorf("decode rules payload: %w", err)
		}
		return rules, nil
	}
}
