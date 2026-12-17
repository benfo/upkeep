package tui

import (
	"slices"
	"strings"
)

// binding is one main-screen action: the keys that do it and how the help describes it.
// Handling and help both read these, so a key can't change in one and not the other.
type binding struct {
	// keys are key names as keyOf gives them, such as "up", "ctrl+u" or "G". Mouse actions have none.
	keys []string
	// label shows the keys in the help; does says what they do. A binding shown by its neighbour in the
	// same help row, as ↓ is by ↑, leaves both empty.
	label, does string
	// short is the binding's wording in the footer, when it's there.
	short string
}

func (b binding) matches(k key) bool { return slices.Contains(b.keys, k.name) }

func bind(keys ...string) binding { return binding{keys: keys} }

func (b binding) help(label, does string) binding {
	b.label, b.does = label, does
	return b
}

func (b binding) footer(short string) binding {
	b.short = short
	return b
}

// keys are every main-screen binding. Keys inside overlays, prompts and text fields are described where they're used.
var keys = struct {
	up, down, deeper, back, switchPane, click, wheel            binding
	pageUp, pageDown, halfUp, halfDown, top, bottom             binding
	startStop, start, restart, menu, open, pin, combined        binding
	level, timestamps, find, nextMatch, prevMatch, clear        binding
	extendUp, extendDown, visual, copy, copyScreen, drag, shift binding
	clearLogs                                                   binding
	palette, settings, toggleList, narrow, widen, help          binding
	deleteWord, deleteLine, leave, quit, quitNow                binding
}{
	up:         bind("up", "k").help("↑↓ j k", "move"),
	down:       bind("down", "j"),
	deeper:     bind("right", "l").help("→ l", "deeper: preset, logs"),
	back:       bind("left", "h").help("← h", "back out"),
	switchPane: bind("tab").help("tab", "switch pane"),
	pageUp:     bind("pgup").help("pgup pgdn", "page up, down"),
	pageDown:   bind("pgdown"),
	halfUp:     bind("ctrl+u").help("ctrl+u/d", "half a page"),
	halfDown:   bind("ctrl+d"),
	top:        bind("home", "g").help("home g", "top"),
	bottom:     bind("end", "G").help("end G", "bottom; follows output"),
	click:      bind().help("click", "pick, run menu entries"),
	wheel:      bind().help("wheel", "scroll"),

	startStop: bind("s").help("s", "start or stop").footer("start/stop"),
	start:     bind("enter").help("enter", "start"),
	restart:   bind("r").help("r", "restart").footer("restart"),
	menu:      bind("m").help("m", "mode, watch, hide…").footer("menu"),
	open:      bind("o").help("o", "browser or VS Code"),
	pin:       bind("p").help("p", "pin for combined logs"),
	combined:  bind("c").help("c", "combined logs"),

	level:      bind("e").help("e", "level: all, warn, error"),
	timestamps: bind("t").help("t", "line times"),
	find:       bind("/").help("/", "filter or search").footer("filter"),
	nextMatch:  bind("n").help("n N", "next, previous match"),
	prevMatch:  bind("N"),
	clear:      bind("esc").help("esc", "clear selection, search"),
	// One row for both ways to select lines by key: v then grows the selection with plain ↑↓, as its footer says.
	extendUp:   bind("shift+up").help("shift+↑↓ v V", "select lines"),
	extendDown: bind("shift+down"),
	visual:     bind("v", "V"),
	drag:       bind().help("drag", "lines, or part of one"),
	copy:       bind("y").help("y Y", "copy selection, screen"),
	copyScreen: bind("Y"),
	clearLogs:  bind("ctrl+l").help("ctrl+l", "clear, or to selection"),
	shift:      bind().help("shift+drag", "terminal's own select"),

	palette:    bind(":", "ctrl+p").help(": ctrl+p", "command palette").footer("commands"),
	settings:   bind(",").help(",", "settings"),
	toggleList: bind("z").help("z", "hide the list"),
	narrow:     bind("[").help("[ ]", "narrow, widen the list"),
	widen:      bind("]"),
	help:       bind("?").footer("all keys"),
	// The text field handles these itself; they're listed so people know they exist.
	deleteWord: bind().help("ctrl+w/u", "text: delete word, line"),
	deleteLine: bind(),
	leave:      bind("d").help("d", "close, services stay up"),
	// ctrl+c quits as q does, without asking first.
	quit:    bind("q").help("q ctrl+c", "stop everything, quit").footer("quit"),
	quitNow: bind("ctrl+c"),
}

// helpSection is a heading in the help screen and the bindings under it, one row each.
// A binding with no label is described by the one before it, as ↓ is by ↑.
type helpSection struct {
	heading  string
	bindings []binding
}

// helpColumns lay the help out in two columns, so it fits an 80x24 terminal.
var helpColumns = [][]helpSection{
	{
		{"Move", []binding{
			keys.up, keys.down, keys.deeper, keys.back, keys.switchPane,
			keys.pageUp, keys.pageDown, keys.halfUp, keys.halfDown, keys.top, keys.bottom, keys.click, keys.wheel,
		}},
		{"Service", []binding{keys.startStop, keys.start, keys.restart, keys.menu, keys.open, keys.pin, keys.combined}},
	},
	{
		{"Logs", []binding{
			keys.level, keys.timestamps, keys.find, keys.nextMatch, keys.prevMatch, keys.clear,
			keys.extendUp, keys.extendDown, keys.visual, keys.drag, keys.copy, keys.copyScreen, keys.clearLogs, keys.shift,
		}},
		{"More", []binding{keys.palette, keys.settings, keys.toggleList, keys.narrow, keys.widen, keys.deleteWord, keys.deleteLine, keys.leave, keys.quit, keys.quitNow}},
	},
}

// footerKeys are the keys used most, in the order the footer shows them; ? lists the rest.
var footerKeys = []binding{keys.startStop, keys.restart, keys.menu, keys.find, keys.palette, keys.help, keys.quit}

// footerText is the footer's line of the most used keys.
func footerText() string {
	parts := make([]string, len(footerKeys))
	for i, b := range footerKeys {
		parts[i] = b.keys[0] + " " + b.short
	}
	return strings.Join(parts, " · ")
}
