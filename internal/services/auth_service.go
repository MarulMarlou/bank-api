package services

import (
	"context"
	"time"

	"bank-api/internal/models"
	"bank-api/internal/repositories"
	"bank-api/internal/utils"
	"github.com/google/uuid"
)

type AuthService struct {
	userRepo  repositories.UserRepository
	jwtSecret string
	tokenTTL  time.Duration
}

func NewAuthService(userRepo repositories.UserRepository, jwtSecret string, ttl time.Duration) *AuthService {
	return &AuthService{userRepo: userRepo, jwtSecret: jwtSecret, tokenTTL: ttl}
}

// Register создаёт нового пользователя
func (s *AuthService) Register(ctx context.Context, username, email, password string) (*models.User, error) {
	// Проверка уникальности
	if u, _ := s.userRepo.GetByEmail(ctx, email); u != nil {
		return nil, ErrUserExists
	}
	if u, _ := s.userRepo.GetByUsername(ctx, username); u != nil {
		return nil, ErrUserExists
	}

	// Хешируем пароль
	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		ID:           uuid.NewString(),
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		CreatedAt:    time.Now(),
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}
	user.PasswordHash = "" // не возвращаем хеш
	return user, nil
}

// Login проверяет учётные данные и возвращает JWT
func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil || user == nil {
		return "", ErrInvalidPassword
	}
	if err := utils.CheckPasswordHash(password, user.PasswordHash); err != nil {
		return "", ErrInvalidPassword
	}
	// Генерация токена
	token, err := utils.GenerateJWT(user.ID, s.jwtSecret, s.tokenTTL)
	if err != nil {
		return "", err
	}
	return token, nil
}
