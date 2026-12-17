// Command collider is the Assay CLI.
package main

import (
	"os"

	"github.com/johnwangggg/assay/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
