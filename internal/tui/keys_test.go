package tui

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/charmbracelet/x/ansi"
)

// allBindings lists every binding in keys, by field name.
func allBindings() map[string]binding {
	all := map[string]binding{}
	v := reflect.ValueOf(&keys).Elem()
	for i := range v.NumField() {
		// The fields are unexported, so they're read through their address.
		field := v.Field(i)
		all[v.Type().Field(i).Name] = *(*binding)(unsafe.Pointer(field.UnsafeAddr()))
	}
	return all
}

func TestNoKeyIsBoundTwice(t *testing.T) {
	owner := map[string]string{}
	for name, b := range allBindings() {
		for _, k := range b.keys {
			if other, taken := owner[k]; taken {
				t.Errorf("%q is bound to both %s and %s", k, other, name)
			}
			owner[k] = name
		}
	}
}

func TestEveryBindingIsInTheHelpOrTheFooter(t *testing.T) {
	var shown []binding
	for _, column := range helpColumns {
		for _, section := range column {
			shown = append(shown, section.bindings...)
		}
	}
	shown = append(shown, footerKeys...)
	for name, b := range allBindings() {
		if !slices.ContainsFunc(shown, func(s binding) bool { return reflect.DeepEqual(s, b) }) {
			t.Errorf("%s is in neither the help nor the footer", name)
		}
	}
}

func TestTheFooterReadsAsBefore(t *testing.T) {
	if want := "s start/stop · r restart · m menu · / filter · : commands · ? all keys · q quit"; Footer != want {
		t.Fatalf("got %q", Footer)
	}
}

func TestHelpShowsOneKeyPerRowWithItsOwnDescription(t *testing.T) {
	var rows []string
	for _, l := range helpLines(newTheme(true)) {
		rows = append(rows, ansi.Strip(l.render(200, plain)))
	}
	text := strings.Join(rows, "\n")
	for _, want := range []string{`Move`, `Logs`, `↑↓ j k\s+move\s`, `\se\s+level: all, warn, error`, `n N\s+next, previous match`} {
		if !regexp.MustCompile(want).MatchString(text) {
			t.Errorf("help lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, " · ") {
		t.Errorf("help still pairs keys with ·:\n%s", text)
	}
}
