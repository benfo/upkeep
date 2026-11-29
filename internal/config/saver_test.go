package config

import (
	"strings"
	"testing"
)

func TestCheckSeesChangesMadeElsewhereButNotUpkeepsOwn(t *testing.T) {
	root := t.TempDir()
	write(t, root, `{"hidden": ["a"]}`)
	saver := NewSaver(root)
	if _, changed, _ := saver.Check(); changed {
		t.Fatal("the file upkeep started from counts as a change")
	}

	config, _ := Load(root)
	config.SetHidden("b", true)
	saver.Save(config)
	saver.Flush()
	if _, changed, _ := saver.Check(); changed {
		t.Fatal("upkeep's own write counts as a change")
	}

	write(t, root, `{"hidden": ["c"]}`)
	reloaded, changed, err := saver.Check()
	if !changed || err != nil || !reloaded.IsHidden("c") {
		t.Fatalf("edit not seen: %v %v %+v", changed, err, reloaded.Hidden)
	}
	if _, changed, _ := saver.Check(); changed {
		t.Fatal("the same edit seen twice")
	}
}

func TestSaverNeverWritesOverAChangeItHasNotRead(t *testing.T) {
	root := t.TempDir()
	write(t, root, `{"hidden": ["a"]}`)
	saver := NewSaver(root)
	write(t, root, `{"hidden": ["edited"]}`)

	saver.Save(Default())
	saver.Flush()
	if text := read(t, root); !strings.Contains(text, "edited") {
		t.Fatalf("wrote over the edit:\n%s", text)
	}

	config, changed, _ := saver.Check()
	if !changed {
		t.Fatal("edit not seen")
	}
	config.SetHidden("b", true)
	saver.Save(config)
	saver.Flush()
	if text := read(t, root); !strings.Contains(text, "edited") || !strings.Contains(text, `"b"`) {
		t.Fatalf("a save after reading the edit should keep it and add to it:\n%s", text)
	}
}

func TestABrokenFileIsReportedOnceAndNeverWrittenOver(t *testing.T) {
	root := t.TempDir()
	write(t, root, `{}`)
	saver := NewSaver(root)
	write(t, root, `{"hidden": [`)

	if _, changed, err := saver.Check(); changed || err == nil {
		t.Fatalf("got %v, %v", changed, err)
	}
	if _, _, err := saver.Check(); err != nil {
		t.Fatalf("reported twice: %v", err)
	}
	saver.Save(Default())
	saver.Flush()
	if text := read(t, root); text != `{"hidden": [` {
		t.Fatalf("wrote over the broken file:\n%s", text)
	}

	write(t, root, `{"hidden": ["fixed"]}`)
	if config, changed, err := saver.Check(); !changed || err != nil || !config.IsHidden("fixed") {
		t.Fatalf("fix not seen: %v %v", changed, err)
	}
}

func TestAnEmptyFileIsTakenAsOneBeingSaved(t *testing.T) {
	root := t.TempDir()
	write(t, root, `{}`)
	saver := NewSaver(root)
	write(t, root, ``)
	if _, changed, err := saver.Check(); changed || err != nil {
		t.Fatalf("got %v, %v", changed, err)
	}
}
