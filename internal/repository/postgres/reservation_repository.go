package postgres

import (
	"context"
	"errors"
	"fmt"
	appErrors "reservation-service/internal/errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ReservationRepository struct {
}

func NewreservationRepository() *ReservationRepository {
	return &ReservationRepository{}
}

func (r *ReservationRepository) Create(
	ctx context.Context,
	tx pgx.Tx,
	orderID, productID string,
	qty int,
) (string, error) {

	id := uuid.New().String()

	query := `
		INSERT INTO reservations
		(id, order_id, product_id, qty, status, created_at)
		VALUES(
			$1, $2, $3, $4, $5,
			NOW()
		)
	`
	_, err := tx.Exec(
		ctx,
		query,
		id,
		orderID,
		productID,
		qty,
	)

	if err != nil {
		return "", err
	}
	return id, nil
}

func (r *ReservationRepository) GetByID(
	ctx context.Context,
	tx pgx.Tx,
	reservationID string,
) (productID string, qty int, status string, err error) {

	query := `
		SELECT product_id, qty, status
		FROM reservations
		WHERE id = $1
	`
	err = tx.QueryRow(
		ctx, query, reservationID,
	).Scan(&productID, &qty, &status)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", 0, "", appErrors.ErrReservationNotFound
		}
		return "", 0, "", fmt.Errorf("get reservation: %w", err)
	}

	return productID, qty, status, nil
}

func (r *ReservationRepository) UpdateStatus(
	ctx context.Context,
	tx pgx.Tx,
	reservationID string,
	status string,
) error {

	query := `
		UPDATE reservations
		SET status =$1
		WHERE id=$2
	`
	_, err := tx.Exec(
		ctx, query,
		status, reservationID,
	)
	if err != nil {
		return fmt.Errorf("UPDATE reservation STATUS: %w", err)
	}
	return nil
}
