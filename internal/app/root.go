package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/dangnhatphi001/deskforge/internal/action"
	"github.com/dangnhatphi001/deskforge/internal/audio"
	"github.com/dangnhatphi001/deskforge/internal/audit"
	"github.com/dangnhatphi001/deskforge/internal/display"
	"github.com/dangnhatphi001/deskforge/internal/doctor"
	"github.com/dangnhatphi001/deskforge/internal/report"
	"github.com/dangnhatphi001/deskforge/internal/system"
	"github.com/dangnhatphi001/deskforge/internal/tui"
)

type rootOptions struct {
	noColor bool
	verbose bool
	timeout time.Duration
	out     io.Writer
	errOut  io.Writer
	runner  system.CommandRunner
}

type mutationFlags struct {
	dryRun bool
	apply  bool
}

func Execute(ctx context.Context, out io.Writer, errOut io.Writer, args []string) error {
	cmd := NewRootCommand(out, errOut, system.NewRealCommandRunner())
	cmd.SetContext(ctx)
	cmd.SetArgs(args)
	return cmd.Execute()
}

func NewRootCommand(out io.Writer, errOut io.Writer, runner system.CommandRunner) *cobra.Command {
	opts := &rootOptions{
		timeout: 5 * time.Second,
		out:     out,
		errOut:  errOut,
		runner:  runner,
	}

	root := &cobra.Command{
		Use:   "deskforge",
		Short: "Linux desktop repair toolkit",
		Long: "DeskForge helps diagnose and repair common Linux desktop issues including Bluetooth audio profiles, " +
			"system health, and Electron/Wayland display glitches.",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	root.SetOut(out)
	root.SetErr(errOut)
	root.PersistentFlags().BoolVar(&opts.noColor, "no-color", false, "disable colored output")
	root.PersistentFlags().BoolVar(&opts.verbose, "verbose", false, "show technical details where available")
	root.PersistentFlags().DurationVar(&opts.timeout, "timeout", 5*time.Second, "command timeout")

	root.AddCommand(versionCommand(opts))
	root.AddCommand(audioCommand(opts))
	root.AddCommand(doctorCommand(opts))
	root.AddCommand(displayCommand(opts))
	root.AddCommand(tuiCommand(opts))
	root.AddCommand(guiCommand(opts))
	return root
}

func versionCommand(opts *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print DeskForge version",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintln(opts.out, VersionString())
			return nil
		},
	}
}

func audioCommand(opts *rootOptions) *cobra.Command {
	cmd := &cobra.Command{Use: "audio", Short: "Inspect Bluetooth and PipeWire audio state"}
	cmd.AddCommand(&cobra.Command{
		Use:   "status",
		Short: "Show audio tools, services, and Bluetooth profiles",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := opts.commandContext(cmd)
			defer cancel()
			status, err := audio.NewService(opts.runner).Status(ctx)
			if err != nil {
				return err
			}
			audio.PrintStatus(opts.out, status)
			return nil
		},
	})
	cmd.AddCommand(audioModeCommand(opts, "call"))
	cmd.AddCommand(audioModeCommand(opts, "music"))

	flags := mutationFlags{dryRun: true}
	includeBluetooth := false
	repair := &cobra.Command{
		Use:   "repair",
		Short: "Restart audio services safely",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := opts.commandContext(cmd)
			defer cancel()

			svc := audio.NewService(opts.runner)
			status, _ := svc.Status(ctx)
			plan, repairPlan := svc.BuildRepairPlan(ctx, includeBluetooth)

			// Show detailed plan
			fmt.Fprintln(opts.out, audio.FormatRepairPlan(status, repairPlan))

			if !flags.applyRequested() {
				return nil
			}

			// Execute with action executor
			auditWriter := audit.NewWriter()
			executor := action.NewExecutor(action.ExecutorConfig{
				DryRun: false,
				Apply:  true,
				Out:    opts.out,
				ErrOut: opts.errOut,
				ActionFunc: func(ctx context.Context, step action.Step) (string, error) {
					if len(step.Command) < 1 {
						return "", fmt.Errorf("empty command")
					}
					result, err := opts.runner.Run(ctx, step.Command[0], step.Command[1:]...)
					if err != nil {
						return result.Stderr, err
					}
					return result.Stdout, nil
				},
			})

			result := executor.Run(ctx, plan)

			if result.Success {
				fmt.Fprintf(opts.out, "\n✓ Audio services restarted successfully.\n")
				fmt.Fprintf(opts.out, "  Applied: %d, Duration: %v\n", result.Applied, result.Duration)
			} else {
				fmt.Fprintf(opts.out, "\n✗ Audio repair failed: %s\n", result.Error)
			}

			auditWriter.LogAction("audio", "repair", result.Success,
				result.Applied, result.Failed, result.RolledBack, result.Duration, result.Error, "")

			if !result.Success {
				return fmt.Errorf("audio repair failed: %s", result.Error)
			}
			return nil
		},
	}
	repair.Flags().BoolVar(&includeBluetooth, "include-bluetooth", false, "also restart Bluetooth system service (requires root)")
	addMutationFlags(repair, &flags)
	cmd.AddCommand(repair)
	return cmd
}

func audioModeCommand(opts *rootOptions, mode string) *cobra.Command {
	flags := mutationFlags{dryRun: true}
	cmd := &cobra.Command{
		Use:   mode,
		Short: "Switch Bluetooth audio to " + mode + " profile",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := opts.commandContext(cmd)
			defer cancel()

			svc := audio.NewService(opts.runner)
			status, _ := svc.Status(ctx)
			plan, profilePlan, err := svc.BuildProfileSwitchPlan(ctx, mode)
			if err != nil {
				return err
			}

			// Show detailed plan
			fmt.Fprintln(opts.out, audio.FormatProfilePlan(status, profilePlan))

			if !flags.applyRequested() {
				return nil
			}

			// Execute with action executor
			auditWriter := audit.NewWriter()
			executor := action.NewExecutor(action.ExecutorConfig{
				DryRun: false,
				Apply:  true,
				Out:    opts.out,
				ErrOut: opts.errOut,
				ActionFunc: func(ctx context.Context, step action.Step) (string, error) {
					if len(step.Command) < 1 {
						return "", fmt.Errorf("empty command")
					}
					result, err := opts.runner.Run(ctx, step.Command[0], step.Command[1:]...)
					if err != nil {
						return result.Stderr, err
					}
					return result.Stdout, nil
				},
				VerifyFunc: func(ctx context.Context, step action.Step) (bool, error) {
					if len(step.Command) >= 4 && step.Command[0] == "pactl" && step.Command[1] == "set-card-profile" {
						return svc.VerifyProfileSwitch(ctx, step.Command[2], step.Command[3])
					}
					return true, nil
				},
			})

			result := executor.Run(ctx, plan)

			// Print result
			if result.Success {
				fmt.Fprintf(opts.out, "\n✓ Successfully switched to %s mode.\n", mode)
				fmt.Fprintf(opts.out, "  Applied: %d, Duration: %v\n", result.Applied, result.Duration)
			} else {
				fmt.Fprintf(opts.out, "\n✗ Failed to switch to %s mode: %s\n", mode, result.Error)
				if result.RolledBack > 0 {
					fmt.Fprintf(opts.out, "  Rolled back %d step(s).\n", result.RolledBack)
				}
			}

			// Audit log
			auditWriter.LogAction("audio", mode+"-profile", result.Success,
				result.Applied, result.Failed, result.RolledBack, result.Duration, result.Error, "")

			if !result.Success {
				return fmt.Errorf("audio %s failed: %s", mode, result.Error)
			}
			return nil
		},
	}
	addMutationFlags(cmd, &flags)
	return cmd
}

func doctorCommand(opts *rootOptions) *cobra.Command {
	cmd := &cobra.Command{Use: "doctor", Short: "Run Linux desktop health diagnostics"}
	cmd.AddCommand(&cobra.Command{
		Use:   "scan",
		Short: "Scan system health",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := opts.commandContext(cmd)
			defer cancel()
			scan, err := doctor.NewScanner(opts.runner).Scan(ctx)
			if err != nil {
				return err
			}
			doctor.PrintScan(opts.out, scan)
			return nil
		},
	})

	format := "text"
	reportCmd := &cobra.Command{
		Use:   "report",
		Short: "Generate a text or JSON doctor report",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := opts.commandContext(cmd)
			defer cancel()
			scan, err := doctor.NewScanner(opts.runner).Scan(ctx)
			if err != nil {
				return err
			}
			switch strings.ToLower(format) {
			case "text", "":
				doctor.PrintScan(opts.out, scan)
			case "json":
				return report.WriteJSON(opts.out, scan)
			default:
				return fmt.Errorf("unsupported report format %q", format)
			}
			return nil
		},
	}
	reportCmd.Flags().StringVar(&format, "format", "text", "report format: text or json")
	cmd.AddCommand(reportCmd)

	flags := mutationFlags{dryRun: true}
	safe := false
	fix := &cobra.Command{
		Use:   "fix",
		Short: "Apply safe doctor fixes",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !safe {
				return fmt.Errorf("doctor fix requires --safe flag")
			}
			ctx, cancel := opts.commandContext(cmd)
			defer cancel()
			scan, err := doctor.NewScanner(opts.runner).Scan(ctx)
			if err != nil {
				return err
			}

			// Show detailed plan
			fmt.Fprintln(opts.out, doctor.FormatDoctorPlan(scan, flags.applyRequested()))

			plan, _ := doctor.BuildSafeFixPlan(ctx, opts.runner, scan)

			if !flags.applyRequested() {
				return nil
			}

			// Execute with action executor
			auditWriter := audit.NewWriter()
			executor := action.NewExecutor(action.ExecutorConfig{
				DryRun: false,
				Apply:  true,
				Out:    opts.out,
				ErrOut: opts.errOut,
				ActionFunc: func(ctx context.Context, step action.Step) (string, error) {
					if len(step.Command) < 1 {
						return "", fmt.Errorf("empty command")
					}
					result, err := opts.runner.Run(ctx, step.Command[0], step.Command[1:]...)
					if err != nil {
						return result.Stderr, err
					}
					return result.Stdout, nil
				},
			})

			result := executor.Run(ctx, plan)

			if result.Success {
				fmt.Fprintf(opts.out, "\n✓ Safe fixes applied successfully.\n")
				fmt.Fprintf(opts.out, "  Applied: %d, Duration: %v\n", result.Applied, result.Duration)
			} else {
				fmt.Fprintf(opts.out, "\n✗ Some fixes failed: %s\n", result.Error)
			}

			auditWriter.LogAction("doctor", "fix-safe", result.Success,
				result.Applied, result.Failed, result.RolledBack, result.Duration, result.Error, "")

			if !result.Success {
				return fmt.Errorf("doctor fix failed: %s", result.Error)
			}
			return nil
		},
	}
	fix.Flags().BoolVar(&safe, "safe", false, "only apply safe fixes from the whitelist")
	addMutationFlags(fix, &flags)
	cmd.AddCommand(fix)
	return cmd
}

func displayCommand(opts *rootOptions) *cobra.Command {
	cmd := &cobra.Command{Use: "display", Short: "Inspect Electron and Wayland desktop app issues"}
	cmd.AddCommand(&cobra.Command{
		Use:   "scan",
		Short: "Scan likely Electron/Chromium desktop apps",
		RunE: func(cmd *cobra.Command, args []string) error {
			apps, err := display.NewScanner().Scan()
			if err != nil {
				return err
			}
			display.PrintScan(opts.out, apps)
			return nil
		},
	})
	cmd.AddCommand(displayPlanCommand(opts, "fix"))
	cmd.AddCommand(displayPlanCommand(opts, "restore"))
	return cmd
}

func displayPlanCommand(opts *rootOptions, action_name string) *cobra.Command {
	flags := mutationFlags{dryRun: true}
	cmd := &cobra.Command{
		Use:   action_name + " <app>",
		Short: "Display " + action_name + " plan for a desktop app",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			apps, err := display.NewScanner().Scan()
			if err != nil {
				return err
			}
			var plan display.DisplayPlan
			if action_name == "fix" {
				plan, err = display.BuildFixPlan(apps, args[0])
			} else {
				plan, err = display.BuildRestorePlan(apps, args[0])
			}
			if err != nil {
				return err
			}
			fmt.Fprintln(opts.out, display.FormatDisplayPlan("Display "+action_name+" plan", plan))

			if !flags.applyRequested() {
				return nil
			}

			// Execute with action executor
			auditWriter := audit.NewWriter()
			var actionPlan action.Plan

			if action_name == "fix" {
				actionPlan, err = display.BuildFixActionPlan(plan)
			} else {
				actionPlan, err = display.BuildRestoreActionPlan(plan)
			}
			if err != nil {
				return err
			}

			exec := action.NewExecutor(action.ExecutorConfig{
				DryRun: false,
				Apply:  true,
				Out:    opts.out,
				ErrOut: opts.errOut,
				ActionFunc: func(ctx context.Context, step action.Step) (string, error) {
					if step.Command != nil && len(step.Command) > 0 {
						result, err := opts.runner.Run(ctx, step.Command[0], step.Command[1:]...)
						if err != nil {
							return result.Stderr, err
						}
						return result.Stdout, nil
					}
					return "", nil
				},
			})

			result := exec.Run(ctx, actionPlan)

			if result.Success {
				fmt.Fprintf(opts.out, "\n✓ Display %s applied successfully.\n", action_name)
				fmt.Fprintf(opts.out, "  Applied: %d, Duration: %v\n", result.Applied, result.Duration)
			} else {
				fmt.Fprintf(opts.out, "\n✗ Display %s failed: %s\n", action_name, result.Error)
				if result.RolledBack > 0 {
					fmt.Fprintf(opts.out, "  Rolled back %d step(s).\n", result.RolledBack)
				}
			}

			auditWriter.LogAction("display", action_name, result.Success,
				result.Applied, result.Failed, result.RolledBack, result.Duration, result.Error, plan.AppName)

			if !result.Success {
				return fmt.Errorf("display %s failed: %s", action_name, result.Error)
			}
			return nil
		},
	}
	addMutationFlags(cmd, &flags)
	return cmd
}

func tuiCommand(opts *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Open minimal DeskForge TUI",
		RunE: func(cmd *cobra.Command, args []string) error {
			return tui.Run(opts.out)
		},
	}
}

func guiCommand(opts *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "gui",
		Short: "Open DeskForge desktop GUI",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGUIHelper(cmd.Context(), opts)
		},
	}
}

func runGUIHelper(ctx context.Context, opts *rootOptions) error {
	command, args, err := guiHelperCommand(opts.timeout)
	if err != nil {
		return err
	}
	child := exec.CommandContext(ctx, command, args...)
	child.Stdout = opts.out
	child.Stderr = opts.errOut
	child.Stdin = os.Stdin
	child.Env = guiChildEnv()
	return child.Run()
}

func guiHelperCommand(timeout time.Duration) (string, []string, error) {
	args := []string{"--timeout", timeout.String()}
	if explicit := os.Getenv("DESKFORGE_GUI_HELPER"); explicit != "" {
		if isExecutable(explicit) {
			return explicit, args, nil
		}
		return "", nil, fmt.Errorf("DESKFORGE_GUI_HELPER is set but not executable: %s", explicit)
	}

	if exe, err := os.Executable(); err == nil {
		local := filepath.Join(filepath.Dir(exe), "deskforge-gui")
		if isExecutable(local) {
			return local, args, nil
		}
	}

	installed := "/usr/lib/deskforge/deskforge-gui"
	if isExecutable(installed) {
		return installed, args, nil
	}

	if _, err := os.Stat(filepath.Join("cmd", "deskforge-gui", "main.go")); err == nil && system.HasCommand(system.NewRealCommandRunner(), "go") {
		return "go", append([]string{"run", "./cmd/deskforge-gui"}, args...), nil
	}

	return "", nil, fmt.Errorf("DeskForge GUI helper was not found; run scripts/build.sh or install the .deb package")
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode().Perm()&0111 != 0
}

func guiChildEnv() []string {
	env := os.Environ()
	env = ensureGUILocale(env, "LANG", true)
	env = ensureGUILocale(env, "LC_ALL", true)
	env = ensureGUILocale(env, "LANGUAGE", false)
	return env
}

func ensureGUILocale(env []string, key string, addIfMissing bool) []string {
	prefix := key + "="
	for i, value := range env {
		if strings.HasPrefix(value, prefix) {
			current := strings.TrimPrefix(value, prefix)
			if current == "" || current == "C" || current == "POSIX" || strings.HasPrefix(current, "C.") {
				env[i] = prefix + "en"
			}
			return env
		}
	}
	if !addIfMissing {
		return env
	}
	return append(env, prefix+"en")
}

func (o *rootOptions) commandContext(cmd *cobra.Command) (context.Context, context.CancelFunc) {
	return context.WithTimeout(cmd.Context(), o.timeout)
}

func addMutationFlags(cmd *cobra.Command, flags *mutationFlags) {
	cmd.Flags().BoolVar(&flags.dryRun, "dry-run", true, "print the execution plan without applying changes")
	cmd.Flags().BoolVar(&flags.apply, "apply", false, "execute the action plan (requires explicit opt-in)")
}

func (f mutationFlags) applyRequested() bool {
	return f.apply || !f.dryRun
}
