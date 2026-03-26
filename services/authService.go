package service

import (
	"fmt"
	"task-mangement/dto"
	"task-mangement/models"
	"task-mangement/repository"
	"task-mangement/utils"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AuthService struct {
	repo *repository.UserRepository
}

func NewAuthService(r *repository.UserRepository) *AuthService {
	return &AuthService{repo: r}
}

func (s *AuthService) Signup(req dto.SignupRequest) (map[string]interface{}, error) {

	// check existing user
	_, err := s.repo.FindByEmail(req.Email)
	if err == nil {
		return nil, fmt.Errorf("user already exists")
	}

	// hash password
	hashedPassword, _ := utils.HashPassword(req.Password)

	user := models.User{
		ID:       primitive.NewObjectID(),
		UserName: req.UserName,
		Email:    req.Email,
		Password: hashedPassword,
		UserType: "USER",
	}

	// generate tokens
	token, refreshToken, _ := utils.GenerateAllTokens(
		user.Email,
		user.UserName,
		user.UserType,
		user.ID.Hex(),
	)

	user.Token = token
	user.RefreshToken = refreshToken

	// save to DB
	err = s.repo.CreateUser(user)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"token":        token,
		"refreshToken": refreshToken,
	}, nil
}

func (s *AuthService) GetAllUsers() ([]models.User, error) {
	return s.repo.FindAll()
}

func (s *AuthService) Login(req dto.LoginRequest) (map[string]interface{}, error) {

	// Find user
	user, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	// Verify password
	isValid, _ := utils.VerifyPassword(req.Password, user.Password)
	if !isValid {
		return nil, fmt.Errorf("invalid email or password")
	}

	// Generate tokens
	token, refreshToken, _ := utils.GenerateAllTokens(
		user.Email,
		user.UserName,
		user.UserType,
		user.ID.Hex(),
	)

	// Update refresh token in DB
	err = s.repo.UpdateRefreshToken(user.ID, refreshToken)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"token":        token,
		"refreshToken": refreshToken,
	}, nil
}

func (s *AuthService) RefreshToken(req dto.RefreshTokenRequest) (map[string]interface{}, error) {

	// Validate token (JWT level)
	claims, errMsg := utils.ValidateToken(req.RefreshToken)
	if errMsg != nil {
		return nil, fmt.Errorf("invalid or expired refresh token")
	}

	// Check DB (VERY IMPORTANT)
	user, err := s.repo.FindByRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("refresh token not recognized")
	}

	// Match token with user
	if user.ID.Hex() != claims.UserID {
		return nil, fmt.Errorf("invalid token user mismatch")
	}

	// Generate new tokens
	newToken, newRefreshToken, _ := utils.GenerateAllTokens(
		user.Email,
		user.UserName,
		user.UserType,
		user.ID.Hex(),
	)

	// Rotate refresh token (best practice)
	err = s.repo.UpdateRefreshToken(user.ID, newRefreshToken)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"token":        newToken,
		"refreshToken": newRefreshToken,
	}, nil
}
