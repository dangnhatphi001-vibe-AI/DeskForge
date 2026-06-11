package system

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestFakeCommandRunner(t *testing.T) {
	runner := NewFakeCommandRunner()
	runner.AddPath("echo", "/usr/bin/echo")
	runner.SetResult("echo", []string{"hello"}, CommandResult{
		Command:  "echo",
		Args:     []string{"hello"},
		ExitCode: 0,
		Stdout:   "hello\n",
	})

	if !HasCommand(runner, "echo") {
		t.Fatal("expected echo to be available")
	}

	result, err := runner.Run(context.Background(), "echo", "hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Stdout != "hello\n" {
		t.Fatalf("unexpected stdout: %q", result.Stdout)
	}
	if len(runner.Calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(runner.Calls))
	}
}

func TestFakeCommandRunnerError(t *testing.T) {
	runner := NewFakeCommandRunner()
	want := errors.New("boom")
	runner.SetError("bad", nil, want)

	_, err := runner.Run(context.Background(), "bad")
	if !errors.Is(err, want) {
		t.Fatalf("expected %v, got %v", want, err)
	}
}

func TestFakeCommandRunnerTimeout(t *testing.T) {
	runner := NewFakeCommandRunner()
	runner.Delays[CommandKey("slow")] = time.Second

	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()

	_, err := runner.Run(ctx, "slow")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
}
