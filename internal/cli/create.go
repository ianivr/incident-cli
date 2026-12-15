package cli

import (
	"fmt"

	"github.com/ianivr/incident-cli/internal/incident"
	"github.com/spf13/cobra"
)

func (a *app) newCreateCmd() *cobra.Command {
	var description, severity string

	cmd := &cobra.Command{
		Use:   "create <title>",
		Short: "Create a new incident",
		Example: `  incident create "DB down" --severity critical
  incident create "Disk almost full" --severity low --description "node-3 at 92%"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.runCreate(cmd, args[0], description, severity)
		},
	}

	cmd.Flags().StringVar(&severity, "severity", "", "low, medium, high or critical (required)")
	cmd.Flags().StringVar(&description, "description", "", "optional longer description")
	_ = cmd.MarkFlagRequired("severity")
	return cmd
}

func (a *app) runCreate(cmd *cobra.Command, title, description, severity string) error {
	sev, err := incident.ParseSeverity(severity)
	if err != nil {
		return err
	}

	inc, err := incident.New(title, description, sev)
	if err != nil {
		return err
	}

	err = a.store.Create(inc)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Created incident %q with ID %d\n", inc.Title, inc.ID)
	if err != nil {
		return err
	}

	return nil
}
