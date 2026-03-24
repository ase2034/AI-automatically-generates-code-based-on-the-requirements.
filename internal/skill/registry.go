package skill

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Registry struct {
	skills []*Skill
}

func NewRegistry() *Registry {
	return &Registry{}
}

func (r *Registry) Register(s *Skill) {
	if s == nil {
		return
	}
	r.skills = append(r.skills, s)
}

func (r *Registry) Count() int {
	return len(r.skills)
}

func (r *Registry) All() []*Skill {
	out := make([]*Skill, 0, len(r.skills))
	out = append(out, r.skills...)
	return out
}

func (r *Registry) LoadDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read skill dir: %w", err)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		if entry.IsDir() || !isYAML(entry.Name()) {
			continue
		}
		s, err := ParseFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return fmt.Errorf("parse %s: %w", entry.Name(), err)
		}
		r.Register(s)
	}

	return nil
}

func (r *Registry) FindByTrigger(trigger string) []*Skill {
	var matched []*Skill
	for _, s := range r.skills {
		if s.Trigger == trigger {
			matched = append(matched, s)
		}
	}
	return matched
}

func (r *Registry) ToPrompt(trigger string) string {
	skills := r.FindByTrigger(trigger)
	if len(skills) == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString("## 技能规则\n")
	b.WriteString("生成结果必须满足以下约束：\n")
	for _, s := range skills {
		fmt.Fprintf(&b, "\n### %s\n", s.Name)
		for _, rule := range s.Rules {
			fmt.Fprintf(&b, "- [%s] %s", strings.ToUpper(rule.Severity), rule.Description)
			if rule.Value > 0 {
				fmt.Fprintf(&b, "（阈值: %d）", rule.Value)
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

func isYAML(name string) bool {
	return strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml")
}
