package service

import (
	"fmt"
	"pratikshakuldeep456/local-delivery-service/models"

	"github.com/google/uuid"
)

type IUserService interface {
	CreateUser(name string, email, address string, pass string) *models.User
	LoginUser(name string, pass string) *models.User
	QueryUser(name string) *models.User
	ValidateUser(userID uuid.UUID) bool
}

type UserService struct {
	Users map[string]*models.User
}

func UserServiceinstance() *UserService {
	return &UserService{
		Users: make(map[string]*models.User),
	}
}

func (u *UserService) CreateUser(name string, email, address string, pass string) (*models.User, error) {

	if _, exists := u.Users[email]; exists {
		return nil, fmt.Errorf("user already exists")
	}
	user := &models.User{
		ID:        uuid.New(),
		Name:      name,
		Passsword: pass,
		Address:   address,
		Email:     email,
	}
	u.Users[email] = user
	return user, nil
}

// get user
func (u *UserService) QueryUser(email string) (*models.User, error) {
	if user, exists := u.Users[email]; exists {
		return user, nil
	}
	fmt.Println("UserService users map:", u.Users)
	return nil, fmt.Errorf("user not found")
}

func (u *UserService) ValidateUser(email string) bool {
	fmt.Println("Validating user with email:", u.Users)
	_, exists := u.Users[email]
	return exists
}
