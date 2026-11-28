package tui

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

// editor is the one text field being typed in: the list filter, the log search, a prompt or the palette query.
// It edits the model's own string for that field, so the rest of the screen reads the text where it always has.
// Being a real text field, it moves the cursor with ←/→, home/end and ctrl+←/→, deletes words with ctrl+w,
// clears with ctrl+u and ctrl+k, and takes pasted text.
type editor struct {
	input  textinput.Model
	target *string
}

func newEditor() editor {
	input := textinput.New()
	input.Prompt = ""
	return editor{input: input}
}

// edit binds the field to target, starting from its text with the cursor at the end.
func (e *editor) edit(target *string) {
	e.target = target
	e.input.SetValue(*target)
	e.input.CursorEnd()
	e.input.Focus()
}

// update passes a key press or paste to the field and reports whether the text changed.
func (e *editor) update(msg tea.Msg) (changed bool, cmd tea.Cmd) {
	if e.target == nil {
		return false, nil
	}
	before := e.input.Value()
	e.input, cmd = e.input.Update(msg)
	*e.target = e.input.Value()
	return *e.target != before, cmd
}

// view is the text with its cursor, in the theme's accent colour.
func (e *editor) view(th theme) string {
	styles := e.input.Styles()
	styles.Focused.Text = th.accent
	styles.Cursor.Color = th.accent.GetForeground()
	styles.Cursor.Blink = false
	e.input.SetStyles(styles)
	return e.input.View()
}
