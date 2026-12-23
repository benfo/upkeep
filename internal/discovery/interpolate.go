package discovery

import (
	"os"
	"strings"
)

// interpolate fills in variables the way compose files and Dockerfiles write them: $NAME, ${NAME}, ${NAME:-default},
// ${NAME-default}, ${NAME:+other} and ${NAME+other}, with $$ for a dollar sign. An unset variable is empty.
func interpolate(text string, lookup func(name string) (string, bool)) string {
	var out strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] != '$' || i+1 == len(text) {
			out.WriteByte(text[i])
			continue
		}
		rest := text[i+1:]
		if rest[0] == '$' {
			out.WriteByte('$')
			i++
			continue
		}
		if rest[0] == '{' {
			end := closingBrace(rest)
			if end < 0 {
				out.WriteByte('$')
				continue
			}
			out.WriteString(expand(rest[1:end], lookup))
			i += end + 1
			continue
		}
		name := variableName(rest)
		if name == "" {
			out.WriteByte('$')
			continue
		}
		value, _ := lookup(name)
		out.WriteString(value)
		i += len(name)
	}
	return out.String()
}

// expand is the value of what stands between the braces of ${...}.
func expand(inner string, lookup func(name string) (string, bool)) string {
	name := variableName(inner)
	value, set := lookup(name)
	operator := inner[len(name):]
	if after, ok := strings.CutPrefix(operator, ":"); ok {
		// With a colon, an empty variable counts as unset.
		operator, set = after, set && value != ""
	}
	switch {
	case strings.HasPrefix(operator, "-") && !set:
		return interpolate(operator[1:], lookup)
	case strings.HasPrefix(operator, "+"):
		if set {
			return interpolate(operator[1:], lookup)
		}
		return ""
	default:
		return value
	}
}

// closingBrace is where the brace that text starts with is closed, or -1. Defaults can hold variables of their own.
func closingBrace(text string) int {
	depth := 0
	for i, c := range text {
		switch c {
		case '{':
			depth++
		case '}':
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return -1
}

// variableName is the variable name text starts with, or empty.
func variableName(text string) string {
	for i, c := range text {
		letter := c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		if !letter && (i == 0 || c < '0' || c > '9') {
			return text[:i]
		}
	}
	return text
}

// environment looks variables up as compose does: in upkeep's own environment, then in the .env file.
func environment(envFile string) func(name string) (string, bool) {
	fromFile := map[string]string{}
	data, _ := os.ReadFile(envFile)
	for _, line := range strings.Split(string(data), "\n") {
		name, value, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(line), "export "), "=")
		if ok && !strings.HasPrefix(name, "#") {
			fromFile[strings.TrimSpace(name)] = envValue(strings.TrimSpace(value))
		}
	}
	return func(name string) (string, bool) {
		if value, ok := os.LookupEnv(name); ok {
			return value, true
		}
		value, ok := fromFile[name]
		return value, ok
	}
}

// envValue drops a .env value's quotes, or the comment after a bare one.
func envValue(value string) string {
	if value != "" && (value[0] == '"' || value[0] == '\'') {
		if end := strings.IndexByte(value[1:], value[0]); end >= 0 {
			return value[1 : end+1]
		}
	}
	bare, _, _ := strings.Cut(value, " #")
	return strings.TrimSpace(bare)
}
