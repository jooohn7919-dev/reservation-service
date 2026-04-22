package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type StockRepository struct {
}

func NewStockRepository() *StockRepository {
	return &StockRepository{}
}

func (r *StockRepository) GetForUpdate(
	ctx context.Context,
	tx pgx.Tx,
	productID string,
) (available int, reserved int, err error) {

	query := `
		SELECT available, reserved
		FROM stock
		WHERE product_id = $1
		FOR UPDATE
	`

	err = tx.QueryRow(ctx, query, productID).
		Scan(&available, &reserved)
	if err != nil {
		return 0, 0, fmt.Errorf("get Stock FOR UPDATE: %w", err)
	}

	return available, reserved, nil
}

func (r *StockRepository) Update(
	ctx context.Context,
	tx pgx.Tx,
	productID string,
	available, reserved int,
) error {

	query := `
		UPDATE stock
		SET available = $1, reserved =$2
		WHERE product_id = $3
	`
	_, err := tx.Exec(
		ctx,
		query,
		available, reserved,
		productID,
	)

	if err != nil {
		return fmt.Errorf("UPDATE stock: %w", err)
	}
	return nil
}

