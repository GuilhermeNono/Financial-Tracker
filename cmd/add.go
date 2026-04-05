package cmd

import (
	"FinancialTracker/database"
	"FinancialTracker/database/financial"
	"FinancialTracker/model"
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

func init() {
	var description string
	var amount float64

	addCommand := &cobra.Command{
		Use:   "add",
		Short: "Adiciona uma entrada na movimentação",
		Run: func(c *cobra.Command, args []string) {
			db := database.OpenDatabase()

			if description == "" {
				fmt.Println("Por favor, informe um nome para identificar a movimentação(--description).")
				return
			}

			if amount == 0 {
				fmt.Println("Por favor, informe um valor para a movimentação(--amount).")
				return
			}

			e := model.Invoice{
				CreatedAt:   time.Now(),
				Amount:      amount,
				Description: description,
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			entity, err := financial.Add(&e, db, ctx)

			if err != nil {
				fmt.Println("Ocorreu um erro durante a inserção: ", err.Error())
				return
			}

			fmt.Printf("Movement added successfully (ID: %s)\n", entity.Id)

			database.CloseDatabase(db)
		},
	}

	addCommand.Flags().StringVarP(&description, "description", "d", "", "Define um nome para a movimentação.")
	addCommand.Flags().Float64VarP(&amount, "amount", "a", 0, "Define um valor para a movimentação.")

	rootCmd.AddCommand(addCommand)
}
