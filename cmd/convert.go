package cmd

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"currencyconverter/internal/rates"

	"github.com/spf13/cobra"
)

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

func newConvertCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "convert <amount> <from> <to>",
		Short:   "Convert an amount from one currency to another",
		Example: "  currency-converter convert 100 USD THB",
		Args:    cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			amount, err := parseAmount(args[0])
			if err != nil {
				return err
			}
			from, err := parseCode(args[1])
			if err != nil {
				return err
			}
			to, err := parseCode(args[2])
			if err != nil {
				return err
			}
			result, err := rates.NewClient().Convert(amount, from, to)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s = %.2f %s\n",
				strconv.FormatFloat(amount, 'f', -1, 64), from, result, to)
			return nil
		},
	}
}

func parseAmount(s string) (float64, error) {
	amount, err := strconv.ParseFloat(s, 64)
	if err != nil || !(amount > 0) || math.IsInf(amount, 0) {
		return 0, fmt.Errorf("amount must be a positive number, got %q", s)
	}
	return amount, nil
}

func parseCode(s string) (string, error) {
	code := strings.ToUpper(s)
	if !currencyCode.MatchString(code) {
		return "", fmt.Errorf("currency code must be 3 letters, got %q", s)
	}
	return code, nil
}
