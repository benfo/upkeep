package jsonc

import "testing"

func TestUnmarshalAcceptsBOMCommentsAndTrailingCommas(t *testing.T) {
	text := bom + "{\n  // a comment\n  \"url\": \"http://localhost:5000\", /* block */\n  \"list\": [1, 2,],\n}"
	var got struct {
		URL  string `json:"url"`
		List []int  `json:"list"`
	}
	if err := Unmarshal([]byte(text), &got); err != nil {
		t.Fatal(err)
	}
	if got.URL != "http://localhost:5000" || len(got.List) != 2 {
		t.Fatalf("got %+v", got)
	}
}

func TestCleanLeavesSlashesInStringsAlone(t *testing.T) {
	text := `{"a": "// not a comment", "b": "say \"/*\""}`
	if got := Clean(text); got != text {
		t.Fatalf("got %s", got)
	}
}
