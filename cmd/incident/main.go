// Command incident is a CLI tool for creating, listing and closing incidents.
package main

import (
	"fmt"
	"os"

	"github.com/ianivr/incident-cli/internal/cli"
	"github.com/ianivr/incident-cli/internal/store"
)

func main() {
	root := cli.NewRootCmd(func(path string) cli.Store {
		return store.NewJSONStore(path)
	})

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
