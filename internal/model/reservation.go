package model

import "time"

//Модель базы данных
type Reservation struct {
	ID        string
	OrderID   string
	ProductID string
	Qty       int
	Status    string
	CreatedAt time.Time
}
