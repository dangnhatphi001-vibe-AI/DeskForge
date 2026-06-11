package system

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type FakeCommandRunner struct {
	mu      sync.Mutex
	Paths   map[string]string
	Results map[string]CommandResult
	Errors  map[string]error
	Delays  map[string]time.Duration
	Calls   []FakeCommandCall
}

type FakeCommandCall struct {
	Command string
	Args    []string
}

func NewFakeCommandRunner() *FakeCommandRunner {
	return &FakeCommandRunner{
		Paths:   make(map[string]string),
		Results: make(map[string]CommandResult),
		Errors:  make(map[string]error),
		Delays:  make(map[string]time.Duration),
	}
}

func (f *FakeCommandRunner) LookPath(name string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Paths == nil {
		return "", exec.ErrNotFound
	}
	path, ok := f.Paths[name]
	if !ok {
		return "", exec.ErrNotFound
	}
	return path, nil
}

func (f *FakeCommandRunner) Run(ctx context.Context, name string, args ...string) (CommandResult, error) {
	key := CommandKey(name, args...)

	f.mu.Lock()
	f.Calls = append(f.Calls, FakeCommandCall{
		Command: name,
		Args:    append([]string(nil), args...),
	})
	delay := f.Delays[key]
	f.mu.Unlock()

	if delay > 0 {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return CommandResult{Command: name, Args: append([]string(nil), args...), ExitCode: -1}, ctx.Err()
		case <-timer.C:
		}
	}

	f.mu.Lock()
	result, ok := f.Results[key]
	errVal := f.Errors[key]
	f.mu.Unlock()

	if !ok {
		result = CommandResult{Command: name, Args: append([]string(nil), args...), ExitCode: 0}
	}
	if result.Command == "" {
		result.Command = name
	}
	if result.Args == nil {
		result.Args = append([]string(nil), args...)
	}
	if errVal != nil {
		return result, errVal
	}
	if result.ExitCode != 0 {
		return result, errors.New("command exited with non-zero status")
	}
	return result, nil
}

func (f *FakeCommandRunner) AddPath(name, path string) {
	if f.Paths == nil {
		f.Paths = make(map[string]string)
	}
	f.Paths[name] = path
}

func (f *FakeCommandRunner) SetResult(name string, args []string, result CommandResult) {
	if f.Results == nil {
		f.Results = make(map[string]CommandResult)
	}
	f.Results[CommandKey(name, args...)] = result
}

func (f *FakeCommandRunner) SetError(name string, args []string, err error) {
	if f.Errors == nil {
		f.Errors = make(map[string]error)
	}
	f.Errors[CommandKey(name, args...)] = err
}

func CommandKey(name string, args ...string) string {
	parts := append([]string{name}, args...)
	return strings.Join(parts, "\x00")
}
