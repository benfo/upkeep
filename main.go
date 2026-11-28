// Command devx starts a project's apps, services and containers from one place.
package main

import (
	"os"

	"devx/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
