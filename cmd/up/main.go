// Command up is upkeep: it starts a project's apps, services and containers from one place.
package main

import (
	"os"

	"upkeep/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
