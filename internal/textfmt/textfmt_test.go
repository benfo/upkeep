package textfmt

import "testing"

func TestPlural(t *testing.T) {
	if Plural(1, "line") != "1 line" || Plural(3, "line") != "3 lines" || Plural(2, "match", "matches") != "2 matches" {
		t.Fatal("wrong plural")
	}
}
