package agent

import "time"

type StepStatus string

const (
	StepPending   StepStatus = "pending"
	StepRunning   StepStatus = "running"
	StepCompleted StepStatus = "completed"
	StepFailed    StepStatus = "failed"
)

type Step struct {
	Name     string        `json:"name"`
	Tool     string        `json:"tool"`
	Status   StepStatus    `json:"status"`
	Input    string        `json:"input"`
	Output   string        `json:"output"`
	Duration time.Duration `json:"duration"`
	Error    string        `json:"error,omitempty"`
	Retries  int           `json:"retries"`
}

func DefaultPipeline() []Step {
	return []Step{
		{Name: "需求分析", Tool: "analyze_requirement", Status: StepPending},
		{Name: "架构设计", Tool: "design_architecture", Status: StepPending},
		{Name: "代码生成", Tool: "generate_code", Status: StepPending},
		{Name: "测试生成", Tool: "generate_test", Status: StepPending},
		{Name: "代码校验", Tool: "validate_code", Status: StepPending},
		{Name: "前端生成", Tool: "generate_frontend", Status: StepPending},
		{Name: "项目预览", Tool: "preview_project", Status: StepPending},
		{Name: "项目导出", Tool: "export_project", Status: StepPending},
	}
}

const (
	stepGenerateCode = 2
	stepValidateCode = 4
)
