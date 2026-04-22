package model

import "time"

type ReservationCreatedEvent struct {
	Event         string    `json:"event"`
	ReservationID string    `json:"reservation_id"`
	OrderID       string    `json:"order_id"`
	ProductID     string    `json:"product_id"`
	Qty           int       `json:"qty"`
	CreatedAt     time.Time `json:"created_at"`
}

type ReservationCanceledEvent struct {
	Event         string    `json:"event"`
	ReservationID string    `json:"reservation_id"`
	ProductID     string    `json:"product_id"`
	Qty           int       `json:"qty"`
	CanceledAt    time.Time `json:"canceled_at"`
}
