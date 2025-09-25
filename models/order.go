package models

type Order struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`
	Status string `json:"status"` // e.g., "pending", "completed", "canceled"
	Items  []Item `json:"items"`
}

type OrderItem struct {
	ProductID uint
	DcID      uint
	Quantity  int
}
