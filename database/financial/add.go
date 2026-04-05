package financial

import (
	"FinancialTracker/model"
	"context"
	"database/sql"
	"fmt"
	"strings"
)

func Add(entity *model.Invoice, db *sql.DB, ctx context.Context) (*model.Invoice, error) {
	var sqlQ strings.Builder

	sqlQ.WriteString(" Insert into movements(description, amount, createdAt) ")
	sqlQ.WriteString(" OUTPUT INSERTED.Id ")
	sqlQ.WriteString(" values(@p1, @p2, getdate())")

	err := db.QueryRowContext(ctx, sqlQ.String(), sql.Named("p1", entity.Description), sql.Named("p2", entity.Amount)).Scan(&entity.Id)

	if err != nil {
		fmt.Printf("Nao foi possível prosseguir com a query.\n %s", err.Error())
		return entity, err
	}

	return entity, nil
}
