package models

type DCCenter struct {
	ID     int64   `json:"id" gorm:"primaryKey"`
	Lat    float64 `json:"lat"`
	Lng    float64 `json:"lng"`
	Radius float64 `json:"radius"`
}
