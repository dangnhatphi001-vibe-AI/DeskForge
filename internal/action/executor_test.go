package action

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestExecutorDryRun(t *testing.T) {
	exec := NewExecutor(ExecutorConfig{
		DryRun: true,
		Apply:  false,
	})

	plan := Plan{
		Steps: []Step{
			{Description: "step1", Command: []string{"echo", "hello"}, Risk: RiskLow},
			{Description: "step2", Command: []string{"echo", "world"}, Risk: RiskLow},
		},
	}

	result := exec.Run(context.Background(), plan)
	if !result.Success {
		t.Fatal("expected success in dry-run mode")
	}
	if result.Applied != 0 {
		t.Fatalf("expected 0 applied in dry-run, got %d", result.Applied)
	}
	if len(result.Steps) != 0 {
		t.Fatalf("expected 0 step results in dry-run, got %d", len(result.Steps))
	}
}

func TestExecutorApplySuccess(t *testing.T) {
	var executed []string
	exec := NewExecutor(ExecutorConfig{
		DryRun: false,
		Apply:  true,
		ActionFunc: func(ctx context.Context, step Step) (string, error) {
			executed = append(executed, step.Description)
			return "ok", nil
		},
	})

	plan := Plan{
		Steps: []Step{
			{Description: "step1", Command: []string{"echo"}, Risk: RiskLow},
			{Description: "step2", Command: []string{"echo"}, Risk: RiskLow},
		},
	}

	result := exec.Run(context.Background(), plan)
	if !result.Success {
		t.Fatal("expected success")
	}
	if result.Applied != 2 {
		t.Fatalf("expected 2 applied, got %d", result.Applied)
	}
	if len(executed) != 2 {
		t.Fatalf("expected 2 executed, got %d", len(executed))
	}
}

func TestExecutorApplyFailure(t *testing.T) {
	exec := NewExecutor(ExecutorConfig{
		DryRun: false,
		Apply:  true,
		ActionFunc: func(ctx context.Context, step Step) (string, error) {
			if step.Description == "fail" {
				return "error output", errors.New("command failed")
			}
			return "ok", nil
		},
	})

	plan := Plan{
		Steps: []Step{
			{Description: "step1", Command: []string{"echo"}, Risk: RiskLow},
			{Description: "fail", Command: []string{"bad"}, Risk: RiskHigh},
			{Description: "step3", Command: []string{"echo"}, Risk: RiskLow},
		},
	}

	result := exec.Run(context.Background(), plan)
	if result.Success {
		t.Fatal("expected failure")
	}
	if result.Failed != 1 {
		t.Fatalf("expected 1 failed, got %d", result.Failed)
	}
	if result.Applied != 1 {
		t.Fatalf("expected 1 applied before failure, got %d", result.Applied)
	}
}

func TestExecutorRollback(t *testing.T) {
	var rollbackExecuted bool
	exec := NewExecutor(ExecutorConfig{
		DryRun: false,
		Apply:  true,
		ErrOut: &testWriter{},
		ActionFunc: func(ctx context.Context, step Step) (string, error) {
			if step.Description == "undo step1" {
				rollbackExecuted = true
				return "rolled back", nil
			}
			if step.Command != nil && len(step.Command) > 0 && step.Command[0] == "bad" {
				return "fail", errors.New("command failed")
			}
			return "ok", nil
		},
	})

	plan := Plan{
		Steps: []Step{
			{
				Description: "step1",
				Command:     []string{"echo"},
				Risk:        RiskLow,
				Rollback: &RollbackStep{
					Description: "undo step1",
					Command:     []string{"undo"},
				},
			},
			{
				Description: "step2",
				Command:     []string{"bad"},
				Risk:        RiskHigh,
			},
		},
	}

	result := exec.Run(context.Background(), plan)
	if result.Success {
		t.Fatal("expected failure")
	}
	if result.RolledBack != 1 {
		t.Fatalf("expected 1 rolled back, got %d", result.RolledBack)
	}
	if !rollbackExecuted {
		t.Fatal("expected rollback to be executed")
	}
}

func TestExecutorVerification(t *testing.T) {
	exec := NewExecutor(ExecutorConfig{
		DryRun: false,
		Apply:  true,
		ActionFunc: func(ctx context.Context, step Step) (string, error) {
			return "ok", nil
		},
		VerifyFunc: func(ctx context.Context, step Step) (bool, error) {
			if step.Description == "verify-fail" {
				return false, nil
			}
			return true, nil
		},
	})

	plan := Plan{
		Steps: []Step{
			{Description: "good", Command: []string{"echo"}, Risk: RiskLow},
			{Description: "verify-fail", Command: []string{"echo"}, Risk: RiskLow},
		},
	}

	result := exec.Run(context.Background(), plan)
	if result.Success {
		t.Fatal("expected failure due to verification")
	}
}

func TestExecutorCallback(t *testing.T) {
	var starts []string
	var results []string

	exec := NewExecutor(ExecutorConfig{
		DryRun: false,
		Apply:  true,
		ActionFunc: func(ctx context.Context, step Step) (string, error) {
			return "ok", nil
		},
		OnStepStart: func(step Step, index int) {
			starts = append(starts, step.Description)
		},
		OnStepResult: func(result StepResult, index int) {
			results = append(results, result.Step.Description)
		},
	})

	plan := Plan{
		Steps: []Step{
			{Description: "step1", Risk: RiskLow},
		},
	}

	exec.Run(context.Background(), plan)
	if len(starts) != 1 || starts[0] != "step1" {
		t.Fatalf("expected OnStepStart called, got %v", starts)
	}
}

func TestExecutorContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	exec := NewExecutor(ExecutorConfig{
		DryRun: false,
		Apply:  true,
		ActionFunc: func(ctx context.Context, step Step) (string, error) {
			return "ok", ctx.Err()
		},
	})

	plan := Plan{
		Steps: []Step{
			{Description: "step1", Risk: RiskLow},
		},
	}

	result := exec.Run(ctx, plan)
	if result.Success {
		t.Fatal("expected failure due to cancellation")
	}
}

func TestStepResultFields(t *testing.T) {
	result := StepResult{
		Step:    Step{Description: "test"},
		Success: true,
		Output:  "output",
	}
	if result.Step.Description != "test" {
		t.Fatal("expected step description")
	}
	if !result.Success {
		t.Fatal("expected success")
	}
}

func TestRiskLevels(t *testing.T) {
	if RiskLow != "low" {
		t.Fatal("expected low")
	}
	if RiskMedium != "medium" {
		t.Fatal("expected medium")
	}
	if RiskHigh != "high" {
		t.Fatal("expected high")
	}
}

func TestPlanEmpty(t *testing.T) {
	exec := NewExecutor(ExecutorConfig{
		DryRun: false,
		Apply:  true,
	})

	plan := Plan{Steps: nil}
	result := exec.Run(context.Background(), plan)
	if !result.Success {
		t.Fatal("expected success for empty plan")
	}
	if result.Applied != 0 {
		t.Fatal("expected 0 applied")
	}
}

func TestExecutorDuration(t *testing.T) {
	exec := NewExecutor(ExecutorConfig{
		DryRun: false,
		Apply:  true,
		ActionFunc: func(ctx context.Context, step Step) (string, error) {
			time.Sleep(10 * time.Millisecond)
			return "ok", nil
		},
	})

	plan := Plan{
		Steps: []Step{
			{Description: "step1", Risk: RiskLow},
		},
	}

	result := exec.Run(context.Background(), plan)
	if result.Duration < 10*time.Millisecond {
		t.Fatal("expected non-zero duration")
	}
}

type testWriter struct{}

func (w *testWriter) Write(p []byte) (n int, err error) {
	return len(p), nil
}
