package model

import (
	"time"

	"github.com/google/uuid"
)

type Invoice struct {
	Id          uuid.UUID `db:"id"`
	CreatedAt   time.Time `db:"createdAt"`
	Description string    `db:"description"`
	Amount      float64   `db:"amount"`
}
