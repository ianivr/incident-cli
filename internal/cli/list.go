package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/ianivr/incident-cli/internal/incident"
	"github.com/spf13/cobra"
)

func (a *app) newListCmd() *cobra.Command {
	var status, severity string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List incidents, optionally filtered",
		Example: `  incident list
  incident list --status open --severity critical`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.runList(cmd, status, severity)
		},
	}

	cmd.Flags().StringVar(&status, "status", "", "filter by status: open, in_progress or closed")
	cmd.Flags().StringVar(&severity, "severity", "", "filter by severity: low, medium, high or critical")
	return cmd
}

func (a *app) runList(cmd *cobra.Command, status, severity string) error {
	var incFilter incident.Filter
	if status != "" {
		s, err := incident.ParseStatus(status)
		if err != nil {
			return err
		}
		incFilter.Status = s
	}

	if severity != "" {
		s, err := incident.ParseSeverity(severity)
		if err != nil {
			return err
		}
		incFilter.Severity = s
	}

	incs, err := a.store.List(incFilter)
	if err != nil {
		return err
	}

	if len(incs) == 0 {
		_, err = fmt.Fprintln(cmd.OutOrStdout(), "No incidents found")
		if err != nil {
			return err
		}
		return nil
	}

	var b strings.Builder
	fmt.Fprintf(&b, "ID\tSTATUS\tSEVERITY\tTITLE\n")
	for _, inc := range incs {
		fmt.Fprintf(&b, "%d\t%s\t%s\t%s\n", inc.ID, inc.Status, inc.Severity, inc.Title)
	}

	tw := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)

	_, err = io.WriteString(tw, b.String())
	if err != nil {
		return err
	}

	err = tw.Flush()
	if err != nil {
		return err
	}

	return nil
}
