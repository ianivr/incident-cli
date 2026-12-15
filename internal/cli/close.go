package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func (a *app) newCloseCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "close <id>",
		Short:   "Close an incident",
		Example: `  incident close 3`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.runClose(cmd, args[0])
		},
	}
}

func (a *app) runClose(cmd *cobra.Command, idArg string) error {
	id, err := strconv.Atoi(idArg)
	if err != nil {
		return fmt.Errorf("invalid incident id %q: %w", idArg, err)
	}

	err = a.store.Close(id)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Closed incident with ID %d\n", id)
	if err != nil {
		return err
	}

	return nil
}
