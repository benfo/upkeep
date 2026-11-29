package logs

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// RowsOf is the rows a line takes when hard-wrapped at width, ignoring colour codes.
func RowsOf(text string, width int) int {
	if width <= 0 {
		return 1
	}
	return strings.Count(ansi.Hardwrap(text, width, true), "\n") + 1
}

// FitToHeight keeps the newest lines whose rows fit in height, keeping at least one so a very long line still shows.
// rows lists how many rows each kept line takes, oldest first, for mapping a click to a line.
func FitToHeight[T any](lines []T, rowsOfLine func(T) int, height int) (kept []T, rows []int) {
	used := 0
	start := len(lines)
	for i := len(lines) - 1; i >= 0; i-- {
		needed := rowsOfLine(lines[i])
		if start < len(lines) && used+needed > height {
			break
		}
		start = i
		rows = append([]int{needed}, rows...)
		used += needed
	}
	return lines[start:], rows
}

// LineAtRow says which line a 0-based row within the pane falls on, given each line's row count.
func LineAtRow(rows []int, row int) (int, bool) {
	start := 0
	for i, n := range rows {
		if row >= start && row < start+n {
			return i, true
		}
		start += n
	}
	return 0, false
}
