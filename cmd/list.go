package cmd

import (
	"FinancialTracker/database"
	"FinancialTracker/database/financial"
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

func init() {
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "Extrato atual.",
		Run: func(c *cobra.Command, args []string) {
			db := database.OpenDatabase()

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			movements := financial.FindMovements(db, ctx)

			for _, movement := range movements {
				fmt.Printf("%s %s %s %f \n", movement.Id, movement.CreatedAt, movement.Description, movement.Amount)
			}

			database.CloseDatabase(db)
		},
	}

	rootCmd.AddCommand(listCmd)
}
