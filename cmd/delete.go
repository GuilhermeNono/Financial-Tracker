package cmd

import "github.com/spf13/cobra"

func init() {
	deleteCmd := &cobra.Command{
		Use:   "delete",
		Short: "Adiciona uma saída na movimentação.",
		Run: func(c *cobra.Command, args []string) {

		},
	}

	rootCmd.AddCommand(deleteCmd)
}
