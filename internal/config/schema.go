package config

import (
	_ "embed"
	"net/url"
	"os"
	"path/filepath"
)

// schema describes .upkeep.json for editors, so they can complete keys and flag unknown ones.
//
//go:embed upkeep.schema.json
var schema []byte

// WriteSchema puts the schema in upkeep's folder in the user's config directory and returns its file URL,
// for a .upkeep.json's "$schema". It's written each time, so it matches the upkeep that wrote it.
func WriteSchema() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	file := filepath.Join(dir, "upkeep", "upkeep.schema.json")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(file, schema, 0o644); err != nil {
		return "", err
	}
	return fileURL(file), nil
}

// fileURL turns a path into a file:// URL, which editors accept for "$schema" on every platform.
func fileURL(path string) string {
	slashed := filepath.ToSlash(path)
	if filepath.VolumeName(path) != "" {
		slashed = "/" + slashed
	}
	return (&url.URL{Scheme: "file", Path: slashed}).String()
}
