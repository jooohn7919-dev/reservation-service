package repository

import (
	"context"
	"encoding/json"
	"reservation-service/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OutboxRepository struct {
	db *pgxpool.Pool
}

func NewOutboxRepository(db *pgxpool.Pool) *OutboxRepository {
	return &OutboxRepository{
		db: db,
	}
}

func (r *OutboxRepository) CreateEvent(
	ctx context.Context,
	tx pgx.Tx,
	eventType string,
	payload any,
) error {

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	query := `
		insert into outbox_events(
			id, event_type,
			payload, status,
			created_at
		)
		values ($1, $2, $3, $4, now())
	`
	_, err = tx.Exec(
		ctx, query,
		uuid.New(),
		eventType, data,
		"NEW",
	)

	return err
}
func (r *OutboxRepository) GetNewEvents(
	ctx context.Context,
	limit int,
) ([]model.OutboxEvent, error) {

	query := `
		SELECT id, event_type, payload
		FROM outbox_events
		WHERE status = 'NEW'
		ORDER BY created_at
		LIMIT $1
	`

	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []model.OutboxEvent

	for rows.Next() {

		var e model.OutboxEvent

		err := rows.Scan(
			&e.ID,
			&e.EventType,
			&e.PayLoad,
		)

		if err != nil {
			return nil, err
		}

		events = append(events, e)
	}

	return events, nil
}

func (r *OutboxRepository) MarkAsSent(
	ctx context.Context,
	id string,
) error {

	query := `
		UPDATE outbox_events
		SET status = 'SENT'
		WHERE id = $1
	`

	_, err := r.db.Exec(
		ctx,
		query,
		id,
	)

	return err
}
