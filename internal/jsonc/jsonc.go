// Package jsonc reads the loose JSON that tools write.
package jsonc

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
)

var trailingComma = regexp.MustCompile(`,(\s*[}\]])`)

// ReadFile decodes a JSON file that may start with a UTF-8 BOM, as Visual Studio saves launchSettings.json,
// and may carry // or /* */ comments and trailing commas, as tsconfig-style files do.
func ReadFile(file string, into any) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return Unmarshal(data, into)
}

// Unmarshal decodes loose JSON; see ReadFile.
func Unmarshal(data []byte, into any) error {
	text := strings.TrimPrefix(string(data), bom)
	return json.Unmarshal([]byte(Clean(text)), into)
}

// Clean drops comments and trailing commas, leaving strings untouched.
func Clean(text string) string {
	var out strings.Builder
	inString := false
	for i := 0; i < len(text); i++ {
		ch := text[i]
		switch {
		case inString:
			out.WriteByte(ch)
			if ch == '\\' && i+1 < len(text) {
				i++
				out.WriteByte(text[i])
			} else if ch == '"' {
				inString = false
			}
		case ch == '"':
			inString = true
			out.WriteByte(ch)
		case ch == '/' && i+1 < len(text) && text[i+1] == '/':
			for i < len(text) && text[i] != '\n' {
				i++
			}
			out.WriteByte('\n')
		case ch == '/' && i+1 < len(text) && text[i+1] == '*':
			end := strings.Index(text[i+2:], "*/")
			if end == -1 {
				return trailingComma.ReplaceAllString(out.String(), "$1")
			}
			i += 2 + end + 1
		default:
			out.WriteByte(ch)
		}
	}
	return trailingComma.ReplaceAllString(out.String(), "$1")
}

// bom is the UTF-8 byte order mark.
const bom = "\xef\xbb\xbf"
