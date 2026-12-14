package cmd

import (
	"fmt"

	"currencyconverter/internal/rates"

	"github.com/spf13/cobra"
)

func newCurrenciesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "currencies",
		Short: "List supported currency codes and names",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			list, err := rates.NewClient().Currencies()
			if err != nil {
				return err
			}
			for _, c := range list {
				fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", c.Code, c.Name)
			}
			return nil
		},
	}
}
