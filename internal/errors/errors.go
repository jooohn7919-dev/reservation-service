package errors

import "errors"

var (
	ErrNotEnoughStock       = errors.New("NOT_ENOUGH_STOCK")
	ErrReservationNotFound  = errors.New("RESERVATION_NOT_FOUND")
	ErrREservationNotActive = errors.New("RESERVATION_NOT_ACTIVE")
)
