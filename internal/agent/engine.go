package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type ToolExecutor interface {
	Execute(ctx context.Context, tool, input string) (string, error)
}

type RuleAwareExecutor interface {
	ExecuteWithRules(ctx context.Context, tool, input, skillRules string) (string, error)
}

type SkillRulesProvider interface {
	ToPrompt(trigger string) string
}

type StepEvent struct {
	StepName  string `json:"step_name"`
	EventType string `json:"event_type"`
	Payload   string `json:"payload,omitempty"`
}

type EventCallback func(StepEvent)

type Engine struct {
	steps      []Step
	executor   ToolExecutor
	callback   EventCallback
	maxRetries int
	rules      SkillRulesProvider
}

func NewEngine(executor ToolExecutor, callback EventCallback, maxRetries int) *Engine {
	if maxRetries <= 0 {
		maxRetries = 3
	}

	return &Engine{
		steps:      DefaultPipeline(),
		executor:   executor,
		callback:   callback,
		maxRetries: maxRetries,
	}
}

func (e *Engine) SetRuleProvider(provider SkillRulesProvider) {
	e.rules = provider
}

func (e *Engine) Steps() []Step {
	steps := make([]Step, len(e.steps))
	copy(steps, e.steps)
	return steps
}

func (e *Engine) Run(ctx context.Context, requirement string) error {
	e.steps[0].Input = requirement

	for i := 0; i < len(e.steps); {
		step := &e.steps[i]
		err := e.executeStep(ctx, step)

		if err != nil && i == stepValidateCode {
			step.Retries++
			if step.Retries > e.maxRetries {
				return fmt.Errorf("step %s 达到最大重试次数 %d: %w", step.Name, e.maxRetries, err)
			}

			e.emit(StepEvent{
				StepName:  step.Name,
				EventType: "retry",
				Payload:   fmt.Sprintf("第 %d 次重试，错误: %s", step.Retries, err.Error()),
			})

			e.steps[stepGenerateCode].Input = strings.TrimSpace(
				e.steps[stepGenerateCode].Input + "\n\n[校验错误，请修正]\n" + err.Error(),
			)
			e.steps[stepGenerateCode].Status = StepPending
			e.steps[stepGenerateCode+1].Status = StepPending
			e.steps[stepValidateCode].Status = StepPending
			i = stepGenerateCode
			continue
		}

		if err != nil {
			return fmt.Errorf("step %s failed: %w", step.Name, err)
		}

		if i+1 < len(e.steps) {
			e.steps[i+1].Input = step.Output
		}
		i++
	}

	return nil
}

func (e *Engine) executeStep(ctx context.Context, step *Step) error {
	step.Status = StepRunning
	step.Error = ""
	e.emit(StepEvent{StepName: step.Name, EventType: "start"})

	start := time.Now()
	var (
		output string
		err    error
	)
	rules := ""
	if e.rules != nil {
		rules = e.rules.ToPrompt(step.Tool)
	}
	if executor, ok := e.executor.(RuleAwareExecutor); ok {
		output, err = executor.ExecuteWithRules(ctx, step.Tool, step.Input, rules)
	} else {
		output, err = e.executor.Execute(ctx, step.Tool, step.Input)
	}
	step.Duration = time.Since(start)

	if err == nil && step.Tool == "validate_code" {
		if ok, reason := validationPassed(output); !ok {
			err = fmt.Errorf(reason)
		}
	}
	if err != nil {
		step.Status = StepFailed
		step.Error = err.Error()
		e.emit(StepEvent{StepName: step.Name, EventType: "error", Payload: err.Error()})
		return err
	}

	step.Output = output
	step.Status = StepCompleted
	e.emit(StepEvent{StepName: step.Name, EventType: "complete", Payload: output})
	return nil
}

func (e *Engine) emit(event StepEvent) {
	if e.callback != nil {
		e.callback(event)
	}
}

func validationPassed(output string) (bool, string) {
	var result struct {
		OK     bool     `json:"ok"`
		Errors []string `json:"errors"`
	}
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		return true, ""
	}
	if result.OK {
		return true, ""
	}
	if len(result.Errors) == 0 {
		return false, "validation failed"
	}
	return false, strings.Join(result.Errors, "; ")
}
