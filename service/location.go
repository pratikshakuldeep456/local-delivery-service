package service

import (
	"pratikshakuldeep456/local-delivery-service/models"
	"pratikshakuldeep456/local-delivery-service/utils"
)

var DCs = []models.DCCenter{
	{
		ID:     1111,
		Lat:    28.6139,
		Lng:    77.209,
		Radius: 10.0, // in km
	},
	{
		ID:     22,
		Lat:    19.076,
		Lng:    72.8777,
		Radius: 15.0, // in km
	},
	{
		ID:     3333,
		Lat:    13.0827,
		Lng:    80.2707,
		Radius: 12.0, // in km
	},
}

func GetNearbyDC(Lat, Long float64) []int64 {
	var res []int64
	for _, j := range DCs {
		if utils.Haversine(j.Lat, j.Lng, Lat, Long) <= j.Radius {
			res = append(res, j.ID)
		}
	}
	return res
}
