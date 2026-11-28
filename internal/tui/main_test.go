package tui

import (
	"os"
	"testing"

	"devx/internal/fixtures"
)

func TestMain(m *testing.M) {
	fixtures.RunHelper()
	os.Exit(m.Run())
}
