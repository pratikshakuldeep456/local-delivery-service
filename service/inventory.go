package service

import (
	"fmt"
	"pratikshakuldeep456/local-delivery-service/models"
)

type InventoryService struct {
	DCList map[int64]map[int64]*models.Item // dc id, product id , corresponign item
}

func NewInventoryService() *InventoryService {
	return &InventoryService{
		DCList: make(map[int64]map[int64]*models.Item),
	}
}

// Add or update stock
func (s *InventoryService) AddStock(dcID, productID int64, qty int) {
	if _, ok := s.DCList[dcID]; !ok {
		s.DCList[dcID] = make(map[int64]*models.Item)
	}
	if item, ok := s.DCList[dcID][productID]; ok {
		item.Quantity += qty
	} else {
		s.DCList[dcID][productID] = &models.Item{ProductID: productID, DcID: dcID, Quantity: qty}
	}
}

// Query inventory for a list of DCs and products
func (s *InventoryService) Query(dcIDs []int64, productIDs []int64) []*models.Item {
	var result []*models.Item
	for _, dcID := range dcIDs {
		for _, pid := range productIDs {
			if item, ok := s.DCList[dcID][pid]; ok && item.Quantity > 0 {
				result = append(result, item)
			}
		}
	}
	return result
}

// Reserve (decrement) stock for an order
func (s *InventoryService) Reserve(dcID, productID int64, qty int) bool {
	fmt.Println("Reserving", qty, "of productID", productID, "from DC", dcID)
	fmt.Println("Current stock:", s.DCList[dcID])
	if item, ok := s.DCList[dcID][productID]; ok && item.Quantity >= qty {
		item.Quantity -= qty
		return true
	}
	return false
}
