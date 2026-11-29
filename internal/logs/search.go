package logs

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Part is a run of a line's visible text, marked when it matches a search.
type Part struct {
	Text  string
	Match bool
}

// FindMatches gives the positions of the lines whose visible text contains term, ignoring case and colour codes.
func FindMatches(lines []Line, term string) []int {
	needle := strings.ToLower(term)
	var found []int
	for i, line := range lines {
		if strings.Contains(strings.ToLower(ansi.Strip(line.Text)), needle) {
			found = append(found, i)
		}
	}
	return found
}

// NextMatch is the match to jump to from `from`: the closest older one, or with newer the closest newer one.
// It wraps around at either end, like less and vim. matches must be in ascending order.
func NextMatch(matches []int, from int, newer bool) (int, bool) {
	if len(matches) == 0 {
		return 0, false
	}
	if newer {
		for _, m := range matches {
			if m > from {
				return m, true
			}
		}
		return matches[0], true
	}
	for i := len(matches) - 1; i >= 0; i-- {
		if matches[i] < from {
			return matches[i], true
		}
	}
	return matches[len(matches)-1], true
}

// MatchAtOrBefore is the match at or before from, which is where a fresh search starts.
func MatchAtOrBefore(matches []int, from int) (int, bool) {
	for i := len(matches) - 1; i >= 0; i-- {
		if matches[i] <= from {
			return matches[i], true
		}
	}
	if len(matches) == 0 {
		return 0, false
	}
	return matches[len(matches)-1], true
}

// SplitOnMatches splits the line's visible text into plain runs and matching runs, for highlighting.
func SplitOnMatches(text, term string) []Part {
	plain := ansi.Strip(text)
	lower := strings.ToLower(plain)
	needle := strings.ToLower(term)
	var parts []Part
	at := 0
	for needle != "" && len(lower) == len(plain) {
		found := strings.Index(lower[at:], needle)
		if found == -1 {
			break
		}
		found += at
		if found > at {
			parts = append(parts, Part{plain[at:found], false})
		}
		parts = append(parts, Part{plain[found : found+len(needle)], true})
		at = found + len(needle)
	}
	if at < len(plain) {
		parts = append(parts, Part{plain[at:], false})
	}
	return parts
}
