package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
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
	"upkeep/internal/keeper"
	"upkeep/internal/logview"
	"upkeep/internal/runner"
	"upkeep/internal/textfmt"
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
		Long:  "Open the service list and start a preset or app ids straight away.\nTargets are preset names, compose files or app ids (see `up ls`). With none, it opens the list as `up` does.",
		RunE: func(_ *cobra.Command, requested []string) error {
			return start(options, requested)
		},
	}
	options.addFlags(command)
	return command
}

// start opens the service list with the requested presets and apps started, or without a terminal prints their output.
// The services run in the project's background process, which is started when there is none.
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

	client, err := openKeeper(project, interactive)
	if err != nil {
		return err
	}
	defer client.Close()
	if options.watch {
		client.WatchAll(true)
	}
	if options.mode != "" && !chooseMode(client, chosen, options.mode) {
		return exitError{1}
	}
	if interactive {
		if code := tui.Run(project, client, client.Logs(), chosen, whyEnded(client)); code != 0 {
			return exitError{code}
		}
		return nil
	}
	runPlain(client, chosen, client.Gone())
	// Ending on purpose says so first; anything else took the services' output with it.
	select {
	case <-client.Gone():
		if !client.Stopped() {
			fmt.Fprintln(os.Stderr, lostKeeper)
			return exitError{1}
		}
	default:
	}
	return nil
}

// openKeeper connects to the project's background process, starting one when there is none.
// Services left by one that died are dealt with first, so the new one starts clean.
func openKeeper(project *discovery.Project, interactive bool) (*keeper.Client, error) {
	options := keeper.ClientOptions{Lookup: project.Find}
	client, err := keeper.Dial(project.Root, options)
	if errors.Is(err, keeper.ErrNotRunning) {
		settleLeftovers(project.Root, interactive)
		client, err = keeper.Open(project.Root, options)
	}
	if err != nil {
		return nil, err
	}
	// Another release may speak to the list differently, so the two aren't mixed.
	if client.Version() != version {
		client.Close()
		fmt.Fprintf(os.Stderr, "This project's services are running under upkeep %s, and this is upkeep %s.\nStop them with `up stop`, then run `up` again.\n", client.Version(), version)
		return nil, exitError{1}
	}
	return client, nil
}

// settleLeftovers says which services a background process that died left running, and stops them:
// after asking, where there is someone to ask.
func settleLeftovers(root string, interactive bool) {
	left := keeper.Leftovers(root)
	if len(left) == 0 {
		return
	}
	fmt.Fprintf(os.Stderr, "upkeep's background process ended without stopping %s: %s.\n", textfmt.Plural(len(left), "service"), leftoverNames(left))
	if interactive {
		fmt.Fprint(os.Stderr, "Stop them now? [Y/n] ")
		answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if answer = strings.ToLower(strings.TrimSpace(answer)); answer != "" && answer != "y" && answer != "yes" {
			fmt.Fprintln(os.Stderr, "Left them running.")
			return
		}
	}
	stopLeftovers(root, left, os.Stderr)
}

func leftoverNames(left []keeper.Leftover) string {
	names := make([]string, len(left))
	for i, service := range left {
		names[i] = service.ID
	}
	return strings.Join(names, ", ")
}

// stopLeftovers stops the services and says on out how it went.
func stopLeftovers(root string, left []keeper.Leftover, out io.Writer) {
	if failed := keeper.StopLeftovers(root, left); len(failed) > 0 {
		fmt.Fprintf(out, "Couldn't stop %s.\n", leftoverNames(failed))
		return
	}
	fmt.Fprintf(out, "Stopped %s.\n", textfmt.Plural(len(left), "service"))
}

// whyEnded says, once the background process has gone, why the list has to close.
func whyEnded(client *keeper.Client) <-chan string {
	why := make(chan string, 1)
	go func() {
		<-client.Gone()
		if client.Stopped() {
			why <- "upkeep was stopped from elsewhere: another service list, or `up stop`."
		} else {
			why <- lostKeeper
		}
	}()
	return why
}

// lostKeeper is said when the background process went away without stopping its services.
const lostKeeper = "upkeep's background process ended unexpectedly. Run `up` to see what it left running."

// noTerminalMessage is said when there is nothing to start and no terminal to show the list in, as in a script.
const noTerminalMessage = "There's no terminal to show the service list in. To start services here, name them: `up start <preset or app ids>`. See `up ls`."

// idleCheck is how often plain mode checks whether everything it started has ended.
const idleCheck = 200 * time.Millisecond

// runPlain prints every app's output until everything upkeep runs has ended, or until Ctrl+C,
// which stops everything; a second Ctrl+C exits at once. gone, when set, is closed if what runs the apps goes away.
func runPlain(r runner.Service, chosen []apps.App, gone <-chan struct{}) {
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
		// Nothing runs any more, so this only ends the background process.
		r.Stop()
		return
	case <-gone:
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
func chooseMode(r runner.Service, chosen []apps.App, mode string) bool {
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

// resolveTargets turns preset names, compose files and app ids into apps, reporting any it doesn't know.
func resolveTargets(project *discovery.Project, targets []string) ([]apps.App, bool) {
	files := apps.ComposeFiles(project.Apps)
	var ids []string
	for _, target := range targets {
		if preset, ok := project.Config.Presets.Get(target); ok {
			ids = append(ids, preset...)
			continue
		}
		file := slices.IndexFunc(files, func(f apps.ComposeFile) bool { return f.Name == target })
		if file < 0 {
			ids = append(ids, target)
			continue
		}
		for _, app := range files[file].Apps {
			ids = append(ids, app.ID)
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
