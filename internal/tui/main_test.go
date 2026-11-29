package tui

import (
	"os"
	"testing"

	"upkeep/internal/fixtures"
)

func TestMain(m *testing.M) {
	fixtures.RunHelper()
	os.Exit(m.Run())
}
