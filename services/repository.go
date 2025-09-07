package services

import "go-backend/models"

type UserRepository interface {
	CreateUser(user *models.User) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)
	GetUserByID(id int64) (*models.User, error)
	GetAllUsers() ([]*models.User, error)
	UpdateUser(user *models.User) (*models.User, error)
	DeleteUser(id int64) error
}

type TransactionRepository interface {
	Save(transaction *models.Transaction) error
	FindByID(id int) (*models.Transaction, error)
}

type BalanceRepository interface {
	GetBalance(userID int) (*models.Balance, error)
	Save(balance *models.Balance) error
}
