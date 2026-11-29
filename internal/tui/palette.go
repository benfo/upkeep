package tui

import (
	"slices"
	"strings"

	"github.com/sahilm/fuzzy"

	"upkeep/internal/logs"
)

// PaletteCommand is something the command palette can run.
type PaletteCommand struct {
	Label string
	Hint  string
	Run   func()
}

// PaletteMatch is a command found for the query, with the matched characters marked for highlighting.
type PaletteMatch struct {
	Command PaletteCommand
	Parts   []logs.Part
}

// SearchCommands finds the commands matching every word of the query fuzzily, best first;
// every command, in order, when the query is empty.
func SearchCommands(commands []PaletteCommand, query string, limit int) []PaletteMatch {
	terms := strings.Fields(query)
	if len(terms) == 0 {
		var all []PaletteMatch
		for _, c := range commands[:min(limit, len(commands))] {
			all = append(all, PaletteMatch{Command: c, Parts: []logs.Part{{Text: c.Label}}})
		}
		return all
	}

	type scored struct {
		match PaletteMatch
		score int
	}
	var found []scored
	for _, c := range commands {
		score, matched, ok := matchAll(terms, c.Label)
		if ok {
			found = append(found, scored{PaletteMatch{Command: c, Parts: markParts(c.Label, matched)}, score})
		}
	}
	slices.SortStableFunc(found, func(a, b scored) int { return b.score - a.score })

	var best []PaletteMatch
	for _, f := range found[:min(limit, len(found))] {
		best = append(best, f.match)
	}
	return best
}

// matchAll scores a label against every term, and the byte positions the terms matched.
func matchAll(terms []string, label string) (score int, matched map[int]bool, ok bool) {
	matched = map[int]bool{}
	for _, term := range terms {
		results := fuzzy.Find(term, []string{label})
		if len(results) == 0 {
			return 0, nil, false
		}
		score += results[0].Score
		for _, i := range results[0].MatchedIndexes {
			matched[i] = true
		}
	}
	return score, matched, true
}

// markParts splits the label into runs of matched and unmatched characters.
func markParts(label string, matched map[int]bool) []logs.Part {
	var parts []logs.Part
	for i, r := range label {
		isMatch := matched[i]
		if n := len(parts); n > 0 && parts[n-1].Match == isMatch && !isMatch {
			parts[n-1].Text += string(r)
			continue
		}
		parts = append(parts, logs.Part{Text: string(r), Match: isMatch})
	}
	return parts
}
