package cmd

import (
	"github.com/spf13/cobra"
)

func Execute() error {
	root := &cobra.Command{
		Use:          "currency-converter",
		Short:        "Convert currency amounts using Frankfurter (ECB) rates",
		SilenceUsage: true,
	}
	root.AddCommand(newConvertCmd(), newCurrenciesCmd())
	return root.Execute()
}
