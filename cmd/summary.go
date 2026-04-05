package cmd

import "github.com/spf13/cobra"

func init() {
	summaryCmd := &cobra.Command{
		Use:   "summary",
		Short: "Exibe um relatorio das entradas/saidas.",
		Run: func(c *cobra.Command, args []string) {

		},
	}

	rootCmd.AddCommand(summaryCmd)
}
