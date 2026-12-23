package apps

import "testing"

func TestComposeFilesHoldWhatComposeUpWouldStart(t *testing.T) {
	service := func(name, file string, optional bool) App {
		return App{ID: "compose:" + name, Kind: Compose, Name: name, Source: file, Optional: optional}
	}
	files := ComposeFiles([]App{
		service("web", "compose.yml", false), service("backup", "compose.yml", true), service("db", "compose.yml", false),
		service("lone", "tools/compose.yml", false),
		service("a", "extra/compose.yml", true), service("b", "extra/compose.yml", true),
		{ID: "node:web", Kind: Node, Source: "package.json"},
	})
	if len(files) != 1 || files[0].Name != "compose.yml" || len(files[0].Apps) != 2 || files[0].Apps[0].Name != "web" || files[0].Apps[1].Name != "db" {
		t.Fatalf("got %+v", files)
	}
}
