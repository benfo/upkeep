package textfmt

import (
	"testing"
	"time"
)

func TestSecondsRoundsToTenths(t *testing.T) {
	for d, want := range map[time.Duration]string{time.Second: "1s", 2500 * time.Millisecond: "2.5s", 30 * time.Second: "30s", 10 * time.Millisecond: "0s"} {
		if got := Seconds(d); got != want {
			t.Errorf("%v: got %s, want %s", d, got, want)
		}
	}
}

func TestPlural(t *testing.T) {
	if Plural(1, "line") != "1 line" || Plural(3, "line") != "3 lines" || Plural(2, "match", "matches") != "2 matches" {
		t.Fatal("wrong plural")
	}
}
