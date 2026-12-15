package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// app holds what every subcommand shares: the --file flag value and the
// Store built from it once flags have been parsed.
type app struct {
	newStore func(path string) Store
	file     string
	store    Store
}

// NewRootCmd builds the incident command tree. newStore is called with the
// value of --file before any subcommand runs, so the caller decides which
// Store implementation backs the CLI.
func NewRootCmd(newStore func(path string) Store) *cobra.Command {
	a := &app{newStore: newStore}

	root := &cobra.Command{
		Use:           "incident",
		Short:         "Create, list, show and close incidents",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(_ *cobra.Command, _ []string) error {
			if err := os.MkdirAll(filepath.Dir(a.file), 0o700); err != nil {
				return fmt.Errorf("create data directory: %w", err)
			}
			a.store = a.newStore(a.file)
			return nil
		},
	}

	root.PersistentFlags().StringVar(&a.file, "file", defaultFile(), "path to the incidents JSON file")

	root.AddCommand(
		a.newCreateCmd(),
		a.newListCmd(),
		a.newShowCmd(),
		a.newCloseCmd(),
	)
	return root
}

// defaultFile returns ~/.incident/incidents.json, or incidents.json in the
// current directory if the home directory cannot be determined.
func defaultFile() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "incidents.json"
	}
	return filepath.Join(home, ".incident", "incidents.json")
}
