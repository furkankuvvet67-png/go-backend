package services

import (
	"errors"
	"go-backend/auth"
	"go-backend/models"
	"strconv"
)

var ErrInvalidCredentials = errors.New("invalid email or password")

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

// Register user (hashes password)
func (s *UserService) Register(username, email, password, role string) (*models.User, error) {
	hash, err := models.HashPassword(password)
	if err != nil {
		return nil, err
	}
	user := &models.User{
		Username:     username,
		Email:        email,
		PasswordHash: hash,
		Role:         role,
	}
	return s.repo.CreateUser(user)
}

// Login returns JWT token
func (s *UserService) Login(email, password string) (string, error) {
	user, err := s.repo.GetUserByEmail(email)
	if err != nil {
		return "", ErrInvalidCredentials
	}
	if !user.CheckPassword(password) {
		return "", ErrInvalidCredentials
	}

	token, err := auth.GenerateToken(user.ID, user.Role)
	if err != nil {
		return "", err
	}
	return token, nil
}

// --- CRUD ---
func (s *UserService) GetAllUsers() ([]*models.User, error) {
	return s.repo.GetAllUsers()
}

func (s *UserService) GetUserByID(id string) (*models.User, error) {
	uid, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, err
	}
	return s.repo.GetUserByID(uid)
}

func (s *UserService) UpdateUser(id, username, email, password, role string) (*models.User, error) {
	uid, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, err
	}
	user, err := s.repo.GetUserByID(uid)
	if err != nil {
		return nil, err
	}
	user.Username = username
	user.Email = email
	if password != "" {
		hash, err := models.HashPassword(password)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = hash
	}
	user.Role = role
	return s.repo.UpdateUser(user)
}

func (s *UserService) DeleteUser(id string) error {
	uid, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return err
	}
	return s.repo.DeleteUser(uid)
}
