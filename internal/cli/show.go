package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func (a *app) newShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "show <id>",
		Short:   "Show the details of an incident",
		Example: `  incident show 3`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.runShow(cmd, args[0])
		},
	}
}

func (a *app) runShow(cmd *cobra.Command, idArg string) error {
	id, err := strconv.Atoi(idArg)
	if err != nil {
		return fmt.Errorf("invalid incident id %q: %w", idArg, err)
	}

	inc, err := a.store.Get(id)
	if err != nil {
		return err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "ID: %d\n", inc.ID)
	fmt.Fprintf(&b, "Title: %s\n", inc.Title)
	if inc.Description != "" {
		fmt.Fprintf(&b, "Description: %s\n", inc.Description)
	}
	fmt.Fprintf(&b, "Severity: %s\n", inc.Severity)
	fmt.Fprintf(&b, "Status: %s\n", inc.Status)

	const timeLayout = "2006-01-02 15:04:05"
	fmt.Fprintf(&b, "Created At: %s\n", inc.CreatedAt.Format(timeLayout))
	fmt.Fprintf(&b, "Updated At: %s\n", inc.UpdatedAt.Format(timeLayout))
	if !inc.ClosedAt.IsZero() {
		fmt.Fprintf(&b, "Closed At: %s\n", inc.ClosedAt.Format(timeLayout))
	}
	_, err = io.WriteString(cmd.OutOrStdout(), b.String())
	if err != nil {
		return err
	}

	return nil
}
