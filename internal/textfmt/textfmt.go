// Package textfmt formats counts and durations the way upkeep's messages read.
package textfmt

import (
	"fmt"
)

// Plural is "1 service" or "2 services"; many overrides the plural form, as in "match"/"matches".
func Plural(count int, one string, many ...string) string {
	if count == 1 {
		return fmt.Sprintf("%d %s", count, one)
	}
	if len(many) > 0 {
		return fmt.Sprintf("%d %s", count, many[0])
	}
	return fmt.Sprintf("%d %ss", count, one)
}

// OnOff is a switch's state in a menu.
func OnOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}
