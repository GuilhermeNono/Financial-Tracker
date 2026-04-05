package financial

import (
	"FinancialTracker/model"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

func FindMovements(db *sql.DB, ctx context.Context) []model.Invoice {
	invoices := make([]model.Invoice, 0)

	var sqlQ strings.Builder

	sqlQ.WriteString(" Select * ")
	sqlQ.WriteString("   From movements")

	rows, err := db.QueryContext(ctx, sqlQ.String())

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return invoices
		}
		return invoices
	}

	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			fmt.Println("Nao foi possivel fechar a conexao com as colunas.")
		}
	}(rows)

	for rows.Next() {
		var invoice model.Invoice
		if err := rows.Scan(&invoice.Id, &invoice.Description, &invoice.Amount, &invoice.CreatedAt); err != nil {
			return invoices
		}
		invoices = append(invoices, invoice)
	}

	return invoices
}
