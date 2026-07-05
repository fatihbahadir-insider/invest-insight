package service

import (
	"context"
	"errors"

	"investinsight/backend/internal/dto"
	"investinsight/backend/internal/models"
	"investinsight/backend/internal/pkg/apperrors"
	"investinsight/backend/internal/pkg/jwt"
	"investinsight/backend/internal/pkg/password"
	"investinsight/backend/internal/repository"
)

type AuthResult struct {
	AccessToken  string
	RefreshToken string
	User         dto.UserResponse
}

type AuthService interface {
	Register(ctx context.Context, req dto.RegisterRequest) (*AuthResult, error)
	Login(ctx context.Context, req dto.LoginRequest) (*AuthResult, error)
	Refresh(ctx context.Context, refreshToken string) (*AuthResult, error)
	Me(ctx context.Context, userID uint) (*dto.UserResponse, error)
}

type authService struct {
	users         repository.UserRepository
	accessSecret  string
	refreshSecret string
}

func NewAuthService(users repository.UserRepository, accessSecret, refreshSecret string) AuthService {
	return &authService{users: users, accessSecret: accessSecret, refreshSecret: refreshSecret}
}

func (s *authService) Register(ctx context.Context, req dto.RegisterRequest) (*AuthResult, error) {
	_, err := s.users.FindByEmail(ctx, req.Email)
	if err == nil {
		return nil, apperrors.Conflict("EMAIL_ALREADY_REGISTERED", "an account with this email already exists")
	}
	if !errors.Is(err, repository.ErrUserNotFound) {
		return nil, err
	}

	hash, err := password.Hash(req.Password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Email:        req.Email,
		PasswordHash: hash,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}

	return s.issueTokens(user)
}

func (s *authService) Login(ctx context.Context, req dto.LoginRequest) (*AuthResult, error) {
	user, err := s.users.FindByEmail(ctx, req.Email)
	if errors.Is(err, repository.ErrUserNotFound) {
		return nil, apperrors.Unauthorized("INVALID_CREDENTIALS", "invalid email or password")
	}
	if err != nil {
		return nil, err
	}

	if err := password.Compare(user.PasswordHash, req.Password); err != nil {
		return nil, apperrors.Unauthorized("INVALID_CREDENTIALS", "invalid email or password")
	}

	return s.issueTokens(user)
}

func (s *authService) Refresh(ctx context.Context, refreshToken string) (*AuthResult, error) {
	claims, err := jwt.Parse(refreshToken, s.refreshSecret)
	if err != nil {
		return nil, apperrors.Unauthorized("INVALID_REFRESH_TOKEN", "refresh token is invalid or expired")
	}

	user, err := s.users.FindByID(ctx, claims.UserID)
	if errors.Is(err, repository.ErrUserNotFound) {
		return nil, apperrors.Unauthorized("INVALID_REFRESH_TOKEN", "refresh token is invalid or expired")
	}
	if err != nil {
		return nil, err
	}

	return s.issueTokens(user)
}

func (s *authService) Me(ctx context.Context, userID uint) (*dto.UserResponse, error) {
	user, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, repository.ErrUserNotFound) {
		return nil, apperrors.NotFound("USER_NOT_FOUND", "user not found")
	}
	if err != nil {
		return nil, err
	}

	resp := toUserResponse(user)
	return &resp, nil
}

func (s *authService) issueTokens(user *models.User) (*AuthResult, error) {
	accessToken, err := jwt.GenerateAccessToken(user.ID, s.accessSecret)
	if err != nil {
		return nil, err
	}
	refreshToken, err := jwt.GenerateRefreshToken(user.ID, s.refreshSecret)
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         toUserResponse(user),
	}, nil
}

func toUserResponse(user *models.User) dto.UserResponse {
	return dto.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
	}
}
