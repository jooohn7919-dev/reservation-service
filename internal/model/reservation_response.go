package model

//Модель для API ответы
type ReservationResponse struct {
	ID        string `json:"id"`
	OrderID   string `json:"order_id"`
	ProductID string `json:"product_id"`
	Qty       int    `json:"qty"`
	Status    string `json:"status"`
}
