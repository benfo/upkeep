// Package textfmt formats counts and durations the way devx's messages read.
package textfmt

import (
	"fmt"
	"strconv"
	"time"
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

// Seconds is "1s" or "2.5s": restart delays as people read them.
func Seconds(d time.Duration) string {
	tenths := (d.Milliseconds() + 50) / 100
	return strconv.FormatFloat(float64(tenths)/10, 'f', -1, 64) + "s"
}

// OnOff is a switch's state in a menu.
func OnOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}
