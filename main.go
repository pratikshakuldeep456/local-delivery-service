package main

import (
	"fmt"
	"pratikshakuldeep456/local-delivery-service/models"
	"pratikshakuldeep456/local-delivery-service/service"
)

func main() {
	fmt.Println("Hello, World!")

	userService := service.UserServiceinstance()
	user, err := userService.CreateUser("Pratiksha", "pratiksha@example.com", "Pune", "1234")
	if err != nil {
		fmt.Println("Error creating user:", err)
	}
	// Later, when creating order:
	if !userService.ValidateUser("pratiksha@example.com") {
		fmt.Println("invalid user")
	}

	inventoryService := service.NewInventoryService()
	inventoryService.AddStock(1111, 101, 10) // DC 1111, Product 101, 10 units

	// userID := u1.ID
	items := []models.Item{{ProductID: 101, Quantity: 200}}
	userLat, userLng := 28.6139, 77.2090
	orderService := service.NewOrderService(userService, inventoryService)

	fmt.Println("Creating order for user:", user)
	order, err := orderService.CreateOrder(
		user,
		items,
		userLat,
		userLng,
	)
	if err != nil {
		fmt.Println("Error creating order:", err)
	} else {
		fmt.Printf("Order created successfully: %+v\n", order)
	}

}
