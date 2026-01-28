package service

import (
	"errors"

	"galenai-assignment/models"
	"galenai-assignment/repository"
	"galenai-assignment/utils"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{
		userRepo: userRepo,
	}
}

func (s *AuthService) Register(req *models.RegisterRequest) (*models.RegisterResponse, error) {
	// Check if user already exists
	exists, err := s.userRepo.UserExists(req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("email already exists")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create user
	user, err := s.userRepo.CreateUser(req.Email, hashedPassword)
	if err != nil {
		return nil, errors.New("failed to create user")
	}

	return &models.RegisterResponse{
		Message: "User registered successfully",
		UserID:  user.ID,
	}, nil
}

func (s *AuthService) Login(req *models.LoginRequest) (*models.LoginResponse, error) {
	// Get user by email
	user, err := s.userRepo.GetUserByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Verify password
	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, errors.New("invalid credentials")
	}

	// Generate JWT token
	token, err := utils.GenerateToken(user.ID)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &models.LoginResponse{
		Token:     token,
		ExpiresIn: 3600, // 1 hour in seconds
	}, nil
}
