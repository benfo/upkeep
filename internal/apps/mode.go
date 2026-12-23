package apps

import "slices"

// Mode is a named way to run an app, such as against a local API or a hosted one:
// environment variables to set and other apps it needs running first.
type Mode struct {
	Name      string
	Env       []string
	DependsOn []string
}

// ModeNamed returns the named mode, or the first one when none has that name.
// It reports false when the app has no modes.
func (a *App) ModeNamed(name string) (Mode, bool) {
	if len(a.Modes) == 0 {
		return Mode{}, false
	}
	if i := slices.IndexFunc(a.Modes, func(m Mode) bool { return m.Name == name }); i >= 0 {
		return a.Modes[i], true
	}
	return a.Modes[0], true
}

// NextMode is the mode after the named one, wrapping around, for cycling through them.
func (a *App) NextMode(name string) string {
	current, ok := a.ModeNamed(name)
	if !ok {
		return ""
	}
	i := slices.IndexFunc(a.Modes, func(m Mode) bool { return m.Name == current.Name })
	return a.Modes[(i+1)%len(a.Modes)].Name
}

// EnvIn is the environment the app runs with in the named mode: its terminal's, then what is set for the app.
func (a *App) EnvIn(mode string) []string {
	return append(slices.Clone(a.Terminal), a.OwnEnvIn(mode)...)
}

// OwnEnvIn is what is set for the app itself in the named mode: the mode's env after the app's own, so the mode wins.
func (a *App) OwnEnvIn(mode string) []string {
	m, _ := a.ModeNamed(mode)
	return append(slices.Clone(a.Env), m.Env...)
}

// DependsOnIn is what the app needs running in the named mode: its own dependencies, then the mode's.
func (a *App) DependsOnIn(mode string) []string {
	m, _ := a.ModeNamed(mode)
	dependsOn := slices.Clone(a.DependsOn)
	for _, id := range m.DependsOn {
		if !slices.Contains(dependsOn, id) {
			dependsOn = append(dependsOn, id)
		}
	}
	return dependsOn
}
