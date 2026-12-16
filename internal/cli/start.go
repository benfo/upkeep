package cli

import (
	"fmt"
	"os"
	"os/signal"
	"slices"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"upkeep/internal/apps"
	"upkeep/internal/discovery"
	"upkeep/internal/logview"
	"upkeep/internal/runner"
	"upkeep/internal/tui"
)

// startOptions are the flags shared by `up` and `up start`.
type startOptions struct {
	watch, last bool
	mode        string
}

func (o *startOptions) addFlags(command *cobra.Command) {
	command.Flags().BoolVarP(&o.watch, "watch", "w", false, "use dotnet watch for .NET apps")
	command.Flags().BoolVarP(&o.last, "last", "l", false, "also start what was running when upkeep last quit")
	command.Flags().StringVarP(&o.mode, "mode", "m", "", "use this mode for the services that have it, for this run only (see `up ls`)")
}

func startCommand() *cobra.Command {
	var options startOptions
	command := &cobra.Command{
		Use:   "start [targets...]",
		Short: "Open the service list and start a preset or app ids straight away",
		Long:  "Open the service list and start a preset or app ids straight away.\nTargets are preset names or app ids (see `up ls`). With none, it opens the list as `up` does.",
		RunE: func(_ *cobra.Command, requested []string) error {
			return start(options, requested)
		},
	}
	options.addFlags(command)
	return command
}

// start opens the service list with the requested presets and apps started, or without a terminal prints their output.
func start(options startOptions, requested []string) error {
	project, err := loadProject()
	if err != nil {
		return err
	}
	interactive := term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))

	targets := slices.Clone(requested)
	// Apps from the last session may have been removed since, so those are skipped rather than reported.
	if options.last || project.Config.RestoreLastSession {
		for _, id := range project.Config.LastSession {
			if _, ok := project.Find(id); ok {
				targets = append(targets, id)
			}
		}
	}
	if len(targets) == 0 && !interactive {
		fmt.Fprintln(os.Stderr, noTerminalMessage)
		return exitError{1}
	}

	chosen, ok := resolveTargets(project, targets)
	if !ok {
		return exitError{1}
	}

	r := runner.New(runner.Options{Watch: options.watch, Lookup: project.Find})
	if options.mode != "" && !chooseMode(r, chosen, options.mode) {
		return exitError{1}
	}
	if interactive {
		if code := tui.Run(project, r, chosen); code != 0 {
			return exitError{code}
		}
		return nil
	}
	runPlain(r, chosen)
	return nil
}

// noTerminalMessage is said when there is nothing to start and no terminal to show the list in, as in a script.
const noTerminalMessage = "There's no terminal to show the service list in. To start services here, name them: `up start <preset or app ids>`. See `up ls`."

// idleCheck is how often plain mode checks whether everything it started has ended.
const idleCheck = 200 * time.Millisecond

// runPlain prints every app's output until everything it started has ended, or until Ctrl+C,
// which stops everything; a second Ctrl+C exits at once.
func runPlain(r *runner.Runner, chosen []apps.App) {
	logview.Attach(r, chosen, os.Stdout)

	interrupts := make(chan os.Signal, 2)
	signal.Notify(interrupts, os.Interrupt)
	ended := make(chan struct{})
	go func() {
		r.Start(chosen)
		for r.Busy() {
			time.Sleep(idleCheck)
		}
		close(ended)
	}()

	select {
	case <-ended:
		return
	case <-interrupts:
	}
	lipgloss.Println(dim.Render("\nStopping… (Ctrl+C again to force)"))
	go func() {
		<-interrupts
		os.Exit(130)
	}()
	r.Stop()
}

// chooseMode sets the named mode on each service that has it, reporting when none does.
func chooseMode(r *runner.Runner, chosen []apps.App, mode string) bool {
	found := false
	for _, app := range chosen {
		if slices.ContainsFunc(app.Modes, func(m apps.Mode) bool { return m.Name == mode }) {
			r.SetMode(app, mode)
			found = true
		}
	}
	if !found {
		fmt.Fprintf(os.Stderr, "None of the services to start has a mode called %q. See `up ls`.\n", mode)
	}
	return found
}

// resolveTargets turns preset names and app ids into apps, reporting any it doesn't know.
func resolveTargets(project *discovery.Project, targets []string) ([]apps.App, bool) {
	var ids []string
	for _, target := range targets {
		if preset, ok := project.Config.Presets.Get(target); ok {
			ids = append(ids, preset...)
		} else {
			ids = append(ids, target)
		}
	}

	known := true
	var chosen []apps.App
	seen := map[string]bool{}
	for _, id := range ids {
		app, ok := project.Find(id)
		if !ok {
			known = false
			fmt.Fprintf(os.Stderr, "Unknown preset or app: %s%s\n", id, suggestion(project, id))
			continue
		}
		if !seen[id] {
			seen[id] = true
			chosen = append(chosen, app)
		}
	}
	return chosen, known
}

func suggestion(project *discovery.Project, id string) string {
	for _, app := range project.Apps {
		if strings.Contains(strings.ToLower(app.ID), strings.ToLower(id)) {
			return fmt.Sprintf(" (did you mean %s?)", app.ID)
		}
	}
	return ""
}
