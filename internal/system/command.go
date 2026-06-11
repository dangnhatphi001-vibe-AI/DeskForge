package system

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
)

type CommandRunner interface {
	LookPath(name string) (string, error)
	Run(ctx context.Context, name string, args ...string) (CommandResult, error)
}

type CommandResult struct {
	Command  string   `json:"command"`
	Args     []string `json:"args"`
	ExitCode int      `json:"exit_code"`
	Stdout   string   `json:"stdout"`
	Stderr   string   `json:"stderr"`
}

type RealCommandRunner struct{}

func NewRealCommandRunner() RealCommandRunner {
	return RealCommandRunner{}
}

func (RealCommandRunner) LookPath(name string) (string, error) {
	return exec.LookPath(name)
}

func (RealCommandRunner) Run(ctx context.Context, name string, args ...string) (CommandResult, error) {
	result := CommandResult{
		Command:  name,
		Args:     append([]string(nil), args...),
		ExitCode: -1,
	}

	cmd := exec.CommandContext(ctx, name, args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	result.Stdout = stdout.String()
	result.Stderr = stderr.String()

	if cmd.ProcessState != nil {
		result.ExitCode = cmd.ProcessState.ExitCode()
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return result, ctxErr
	}
	if err != nil {
		return result, err
	}
	return result, nil
}

func HasCommand(runner CommandRunner, name string) bool {
	if runner == nil || name == "" {
		return false
	}
	_, err := runner.LookPath(name)
	return err == nil
}

func IsCommandNotFound(err error) bool {
	return errors.Is(err, exec.ErrNotFound)
}
