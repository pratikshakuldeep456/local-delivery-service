package service

import (
	"errors"
	"fmt"
	"pratikshakuldeep456/local-delivery-service/models"
	"pratikshakuldeep456/local-delivery-service/utils"
)

type OrderService struct {
	Orders           map[string]*models.Order // orderID -> Order
	UserService      *UserService
	InventoryService *InventoryService
	// Location         *LocationService
}

func NewOrderService(userService *UserService, inventoryService *InventoryService) *OrderService {
	return &OrderService{
		Orders:           make(map[string]*models.Order),
		UserService:      userService, // shared instance
		InventoryService: inventoryService,
	}
}

func (s *OrderService) CreateOrder(user *models.User, items []models.Item, lat, long float64) (*models.Order, error) {
	// 1. Validate user (call UserService)
	// _, err := s.UserService.QueryUser(userID.String())
	fmt.Println("Creating order for user:", user)
	if !s.UserService.ValidateUser(user.Email) {
		return nil, errors.New("invalid user")
	}

	//nearby dc
	dcList := GetNearbyDC(lat, long)
	if len(dcList) == 0 {
		return nil, errors.New("no nearby DC")
	}
	fmt.Println("Nearby DCs:", dcList)

	// var productIDs []int64
	// for _, item := range items {
	// 	productIDs = append(productIDs, item.ProductID)
	// }

	for i, item := range items {
		reserved := false

		for _, dc := range dcList {
			fmt.Println("Checking inventory for productID", item.ProductID, "in DC", dc, "for quantity", item.Quantity)
			if s.InventoryService.Reserve(dc, item.ProductID, item.Quantity) {
				items[i].DcID = dc
				reserved = true
				break
			}

			if !reserved {
				return nil, errors.New("item out of stock: productID " + fmt.Sprint(item.ProductID))
			}
		}
	}
	// inventroydata := s.InventoryService.Query(dcList, productIDs)
	// if len(inventroydata) == 0 {
	// 	return nil, errors.New("no inventory data found")
	// }
	// 2. Check & reserve inventory (call InventoryService)

	// 3. Create order record

	order := &models.Order{
		ID:     utils.GenerateUUID(),
		UserID: user.ID.String(),
		Items:  items,
		Status: "created",
	}
	s.Orders[order.ID] = order
	return order, nil
}

func (s *OrderService) GetOrder(orderID string) *models.Order {
	return s.Orders[orderID]
}
