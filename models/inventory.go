package models

type Item struct {
	ProductID int64 `json:"product_id"`
	DcID      int64 `json:"dci_id"`
	Quantity  int   `json:"quantity"`
}
