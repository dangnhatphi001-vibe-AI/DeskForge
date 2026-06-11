package action

import (
	"context"
	"fmt"
	"io"
	"time"
)

// Risk levels for action steps.
const (
	RiskLow    = "low"
	RiskMedium = "medium"
	RiskHigh   = "high"
)

// Step describes a single operation in an action plan.
type Step struct {
	Description    string        `json:"description"`
	Command        []string      `json:"command,omitempty"`
	Risk           string        `json:"risk"`
	RequiresRoot   bool          `json:"requires_root"`
	ExpectedChange string        `json:"expected_change,omitempty"`
	Rollback       *RollbackStep `json:"rollback,omitempty"`
}

// RollbackStep describes how to undo a step.
type RollbackStep struct {
	Description string                          `json:"description"`
	Command     []string                        `json:"command,omitempty"`
	Function    func(ctx context.Context) error `json:"-"`
}

// Plan is a collection of steps to execute.
type Plan struct {
	Steps []Step `json:"steps"`
}

// Result is the outcome of executing a plan.
type Result struct {
	Success    bool          `json:"success"`
	Applied    int           `json:"applied"`
	Failed     int           `json:"failed"`
	RolledBack int           `json:"rolled_back"`
	Steps      []StepResult  `json:"steps"`
	Duration   time.Duration `json:"duration"`
	Error      string        `json:"error,omitempty"`
	RollbackOK bool          `json:"rollback_ok"`
}

// StepResult is the outcome of a single step.
type StepResult struct {
	Step       Step   `json:"step"`
	Success    bool   `json:"success"`
	Skipped    bool   `json:"skipped"`
	RolledBack bool   `json:"rolled_back"`
	Error      string `json:"error,omitempty"`
	Output     string `json:"output,omitempty"`
}

// ActionFunc executes a single step. Returns output and error.
type ActionFunc func(ctx context.Context, step Step) (string, error)

// VerifyFunc verifies the result of executing a step.
type VerifyFunc func(ctx context.Context, step Step) (bool, error)

// ExecutorConfig configures the action executor.
type ExecutorConfig struct {
	DryRun       bool
	Apply        bool
	Force        bool
	Out          io.Writer
	ErrOut       io.Writer
	ActionFunc   ActionFunc
	VerifyFunc   VerifyFunc
	OnStepStart  func(step Step, index int)
	OnStepResult func(result StepResult, index int)
}

// NewExecutor creates a new executor.
func NewExecutor(config ExecutorConfig) *Executor {
	return &Executor{
		config: config,
	}
}

// Executor runs action plans with safety checks.
type Executor struct {
	config ExecutorConfig
}

// Run executes a plan.
func (e *Executor) Run(ctx context.Context, plan Plan) Result {
	start := time.Now()
	result := Result{}

	if !e.config.Apply {
		result.Success = true
		result.Duration = time.Since(start)
		return result
	}

	for i, step := range plan.Steps {
		if e.config.OnStepStart != nil {
			e.config.OnStepStart(step, i)
		}

		sr := e.executeStep(ctx, step, i)
		result.Steps = append(result.Steps, sr)

		if sr.Success {
			result.Applied++
		} else if sr.Skipped {
			// skipped steps don't count as applied or failed
		} else {
			result.Failed++
			result.Error = sr.Error

			// Attempt rollback on failure
			e.rollbackSteps(ctx, plan.Steps[:i], &result)
			break
		}
	}

	if result.Failed == 0 {
		result.Success = true
	}
	result.Duration = time.Since(start)
	return result
}

func (e *Executor) executeStep(ctx context.Context, step Step, index int) StepResult {
	if e.config.ActionFunc == nil {
		return StepResult{
			Step:    step,
			Success: true,
			Output:  "no action function; step recorded but not executed",
		}
	}

	output, err := e.config.ActionFunc(ctx, step)
	if err != nil {
		return StepResult{
			Step:    step,
			Success: false,
			Error:   err.Error(),
			Output:  output,
		}
	}

	// Verify if verifier is set
	if e.config.VerifyFunc != nil {
		ok, verifyErr := e.config.VerifyFunc(ctx, step)
		if verifyErr != nil {
			return StepResult{
				Step:    step,
				Success: false,
				Error:   fmt.Sprintf("verification failed: %v", verifyErr),
				Output:  output,
			}
		}
		if !ok {
			return StepResult{
				Step:    step,
				Success: false,
				Error:   "verification failed: state did not change as expected",
				Output:  output,
			}
		}
	}

	return StepResult{
		Step:    step,
		Success: true,
		Output:  output,
	}
}

func (e *Executor) rollbackSteps(ctx context.Context, steps []Step, result *Result) {
	// Rollback in reverse order
	for i := len(steps) - 1; i >= 0; i-- {
		step := steps[i]
		if step.Rollback == nil {
			continue
		}

		if step.Rollback.Function != nil {
			if err := step.Rollback.Function(ctx); err != nil {
				fmt.Fprintf(e.config.ErrOut, "  rollback %q failed: %v\n", step.Rollback.Description, err)
			} else {
				result.RolledBack++
				// Mark the corresponding step result as rolled back
				for j := range result.Steps {
					if result.Steps[j].Step.Description == step.Description {
						result.Steps[j].RolledBack = true
						break
					}
				}
			}
		} else if len(step.Rollback.Command) > 0 && e.config.ActionFunc != nil {
			rollbackStep := Step{
				Description: step.Rollback.Description,
				Command:     step.Rollback.Command,
			}
			_, err := e.config.ActionFunc(ctx, rollbackStep)
			if err != nil {
				fmt.Fprintf(e.config.ErrOut, "  rollback %q failed: %v\n", step.Rollback.Description, err)
			} else {
				result.RolledBack++
				for j := range result.Steps {
					if result.Steps[j].Step.Description == step.Description {
						result.Steps[j].RolledBack = true
						break
					}
				}
			}
		}
	}
	if result.RolledBack > 0 {
		result.RollbackOK = true
	}
}
