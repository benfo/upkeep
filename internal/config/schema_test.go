package config

import (
	"encoding/json"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// TestSchemaNamesEveryField keeps upkeep.schema.json in step with the config: a field the schema
// doesn't list would be flagged as unknown in the editor.
func TestSchemaNamesEveryField(t *testing.T) {
	var root map[string]any
	if err := json.Unmarshal(schema, &root); err != nil {
		t.Fatalf("schema isn't JSON: %v", err)
	}
	props := func(node any, path ...string) map[string]any {
		for _, key := range path {
			node = node.(map[string]any)[key]
		}
		return node.(map[string]any)["properties"].(map[string]any)
	}
	overrides := []string{"properties", "overrides", "additionalProperties"}
	for _, c := range []struct {
		value any
		path  []string
	}{
		{Config{}, nil},
		{View{}, []string{"properties", "view"}},
		{CustomApp{}, []string{"properties", "custom", "items"}},
		{Override{}, overrides},
		{ModeConfig{}, append(overrides, "properties", "modes", "items")},
		{Usage{}, []string{"properties", "usage", "additionalProperties"}},
	} {
		listed := props(root, c.path...)
		kind := reflect.TypeOf(c.value)
		for i := range kind.NumField() {
			name := strings.Split(kind.Field(i).Tag.Get("json"), ",")[0]
			if _, ok := listed[name]; !ok {
				t.Errorf("schema doesn't list %s.%s", kind.Name(), name)
			}
		}
		if len(listed) != kind.NumField() {
			t.Errorf("schema lists %d fields for %s, which has %d", len(listed), kind.Name(), kind.NumField())
		}
	}
}

func TestFileURLWorksForWindowsAndUnixPaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		if got := fileURL(`C:\Users\sam\AppData\Roaming\upkeep\upkeep.schema.json`); got != "file:///C:/Users/sam/AppData/Roaming/upkeep/upkeep.schema.json" {
			t.Errorf("windows: %s", got)
		}
		return
	}
	if got := fileURL(`/home/sam/.config/upkeep/upkeep.schema.json`); got != "file:///home/sam/.config/upkeep/upkeep.schema.json" {
		t.Errorf("unix: %s", got)
	}
}

func TestTheSchemaFieldIsWrittenFirstAndOnlyWhenSet(t *testing.T) {
	data, _ := encode(Default())
	if strings.Contains(string(data), "$schema") {
		t.Fatal("written when unset")
	}
	config := Default()
	config.Schema = "file:///upkeep.schema.json"
	data, _ = encode(config)
	if !strings.HasPrefix(string(data), "{\n  \"$schema\"") {
		t.Fatalf("not first:\n%s", data)
	}
}
