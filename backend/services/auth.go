package services

import (
	"context"
	"errors"
	"os"
	"time"

	"log-backend/models"
	"log-backend/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Login(ctx context.Context, req models.LoginRequest) (string, *models.User, error)
}

type authService struct {
	repo repository.UserRepo
}

func NewAuthService(repo repository.UserRepo) AuthService {
	return &authService{repo: repo}
}

func (s *authService) Login(ctx context.Context, req models.LoginRequest) (string, *models.User, error) {
	user, err := s.repo.GetUserByUsername(ctx, req.Username)
	if err != nil {
		return "", nil, err
	}
	if user == nil {
		return "", nil, errors.New("invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	//JWT TOKEN
	secretKey := os.Getenv("JWT_SECRET")
	claims := jwt.MapClaims{
		"user_id":   user.ID,
		"tenant_id": user.TenantID, // fix: was "tenent_id" (typo) → Multi-tenant จะพังถ้าไม่แก้
		"role":      user.Role,
		"exp":       time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", nil, errors.New("failed to generated token")
	}
	return tokenString, user, nil
}
