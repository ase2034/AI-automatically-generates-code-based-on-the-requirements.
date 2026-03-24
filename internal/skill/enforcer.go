package skill

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strings"
)

type Violation struct {
	RuleID      string `json:"rule_id"`
	Severity    string `json:"severity"`
	Description string `json:"description"`
	Detail      string `json:"detail"`
}

type Enforcer struct{}

func NewEnforcer() *Enforcer {
	return &Enforcer{}
}

func (e *Enforcer) Check(code string, rules []Rule) []Violation {
	var violations []Violation
	for _, rule := range rules {
		switch rule.ID {
		case "max-function-lines":
			violations = append(violations, e.checkMaxFuncLines(code, rule)...)
		case "no-sql-concat":
			violations = append(violations, e.checkNoSQLConcat(code, rule)...)
		case "no-todo-placeholder":
			violations = append(violations, e.checkNoTODOPlaceholder(code, rule)...)
		}
	}
	return violations
}

func (e *Enforcer) checkMaxFuncLines(code string, rule Rule) []Violation {
	if rule.Value <= 0 {
		return nil
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", code, 0)
	if err != nil {
		return nil
	}

	var violations []Violation
	ast.Inspect(file, func(node ast.Node) bool {
		fn, ok := node.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			return true
		}

		start := fset.Position(fn.Body.Lbrace).Line
		end := fset.Position(fn.Body.Rbrace).Line
		lines := end - start - 1
		if lines > rule.Value {
			violations = append(violations, Violation{
				RuleID:      rule.ID,
				Severity:    rule.Severity,
				Description: rule.Description,
				Detail:      fmt.Sprintf("函数 %s 有 %d 行，超过阈值 %d", fn.Name.Name, lines, rule.Value),
			})
		}
		return true
	})

	return violations
}

var sqlConcatPattern = regexp.MustCompile(`(?i)(db\.|tx\.|sql\.).*\(.*["'].*(?:SELECT|INSERT|UPDATE|DELETE).*["']\s*\+`)

func (e *Enforcer) checkNoSQLConcat(code string, rule Rule) []Violation {
	var violations []Violation
	for i, line := range strings.Split(code, "\n") {
		if sqlConcatPattern.MatchString(line) {
			violations = append(violations, Violation{
				RuleID:      rule.ID,
				Severity:    rule.Severity,
				Description: rule.Description,
				Detail:      fmt.Sprintf("第 %d 行: 检测到 SQL 字符串拼接", i+1),
			})
		}
	}
	return violations
}

func (e *Enforcer) checkNoTODOPlaceholder(code string, rule Rule) []Violation {
	var violations []Violation
	for i, line := range strings.Split(code, "\n") {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "todo") || strings.Contains(lower, "placeholder") {
			violations = append(violations, Violation{
				RuleID:      rule.ID,
				Severity:    rule.Severity,
				Description: rule.Description,
				Detail:      fmt.Sprintf("第 %d 行: 检测到 TODO/placeholder 注释", i+1),
			})
		}
	}
	return violations
}
