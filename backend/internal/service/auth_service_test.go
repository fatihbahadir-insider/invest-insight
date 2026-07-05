package service

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	golangjwt "github.com/golang-jwt/jwt/v5"

	"investinsight/backend/internal/dto"
	"investinsight/backend/internal/models"
	"investinsight/backend/internal/pkg/apperrors"
	"investinsight/backend/internal/pkg/jwt"
	"investinsight/backend/internal/pkg/password"
	"investinsight/backend/internal/repository"
)

const (
	testAccessSecret  = "test-access-secret"
	testRefreshSecret = "test-refresh-secret"
)

type fakeUserRepository struct {
	byEmail   map[string]*models.User
	byID      map[uint]*models.User
	nextID    uint
	createErr error
}

func newFakeUserRepository() *fakeUserRepository {
	return &fakeUserRepository{byEmail: map[string]*models.User{}, byID: map[uint]*models.User{}}
}

func (f *fakeUserRepository) seed(user *models.User) {
	f.nextID++
	user.ID = f.nextID
	f.byEmail[user.Email] = user
	f.byID[user.ID] = user
}

func (f *fakeUserRepository) Create(_ context.Context, user *models.User) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.nextID++
	user.ID = f.nextID
	f.byEmail[user.Email] = user
	f.byID[user.ID] = user
	return nil
}

func (f *fakeUserRepository) FindByEmail(_ context.Context, email string) (*models.User, error) {
	u, ok := f.byEmail[email]
	if !ok {
		return nil, repository.ErrUserNotFound
	}
	return u, nil
}

func (f *fakeUserRepository) FindByID(_ context.Context, id uint) (*models.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return nil, repository.ErrUserNotFound
	}
	return u, nil
}

func requireAppErrorStatus(t *testing.T, err error, wantStatus int) {
	t.Helper()
	var appErr *apperrors.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected *apperrors.AppError, got %T (%v)", err, err)
	}
	if appErr.Status != wantStatus {
		t.Fatalf("expected status %d, got %d", wantStatus, appErr.Status)
	}
}

func TestAuthService_Register(t *testing.T) {
	tests := []struct {
		name       string
		seed       func(repo *fakeUserRepository)
		req        dto.RegisterRequest
		wantErr    bool
		wantStatus int
	}{
		{
			name: "success",
			req: dto.RegisterRequest{
				Email:     "new@example.com",
				Password:  "supersecret",
				FirstName: "Ada",
				LastName:  "Lovelace",
			},
		},
		{
			name: "duplicate email",
			seed: func(repo *fakeUserRepository) {
				repo.seed(&models.User{Email: "taken@example.com", PasswordHash: "x"})
			},
			req: dto.RegisterRequest{
				Email:     "taken@example.com",
				Password:  "supersecret",
				FirstName: "Ada",
				LastName:  "Lovelace",
			},
			wantErr:    true,
			wantStatus: http.StatusConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeUserRepository()
			if tt.seed != nil {
				tt.seed(repo)
			}
			svc := NewAuthService(repo, testAccessSecret, testRefreshSecret)

			result, err := svc.Register(context.Background(), tt.req)

			if tt.wantErr {
				requireAppErrorStatus(t, err, tt.wantStatus)
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.AccessToken == "" || result.RefreshToken == "" {
				t.Fatal("expected non-empty tokens")
			}
			if result.User.Email != tt.req.Email {
				t.Fatalf("expected user email %q, got %q", tt.req.Email, result.User.Email)
			}
		})
	}
}

func TestAuthService_Login(t *testing.T) {
	hash, err := password.Hash("correct-password")
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	tests := []struct {
		name       string
		seed       func(repo *fakeUserRepository)
		req        dto.LoginRequest
		wantErr    bool
		wantStatus int
	}{
		{
			name: "success",
			seed: func(repo *fakeUserRepository) {
				repo.seed(&models.User{Email: "user@example.com", PasswordHash: hash})
			},
			req: dto.LoginRequest{Email: "user@example.com", Password: "correct-password"},
		},
		{
			name: "wrong password",
			seed: func(repo *fakeUserRepository) {
				repo.seed(&models.User{Email: "user@example.com", PasswordHash: hash})
			},
			req:        dto.LoginRequest{Email: "user@example.com", Password: "wrong-password"},
			wantErr:    true,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "unknown email",
			req:        dto.LoginRequest{Email: "ghost@example.com", Password: "whatever"},
			wantErr:    true,
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeUserRepository()
			if tt.seed != nil {
				tt.seed(repo)
			}
			svc := NewAuthService(repo, testAccessSecret, testRefreshSecret)

			result, err := svc.Login(context.Background(), tt.req)

			if tt.wantErr {
				requireAppErrorStatus(t, err, tt.wantStatus)
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.AccessToken == "" || result.RefreshToken == "" {
				t.Fatal("expected non-empty tokens")
			}
		})
	}
}

func expiredRefreshToken(t *testing.T, userID uint) string {
	t.Helper()
	claims := jwt.Claims{
		UserID: userID,
		RegisteredClaims: golangjwt.RegisteredClaims{
			ExpiresAt: golangjwt.NewNumericDate(time.Now().Add(-time.Hour)),
			IssuedAt:  golangjwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}
	token := golangjwt.NewWithClaims(golangjwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(testRefreshSecret))
	if err != nil {
		t.Fatalf("failed to sign expired token: %v", err)
	}
	return signed
}

func TestAuthService_Refresh(t *testing.T) {
	t.Run("valid token", func(t *testing.T) {
		repo := newFakeUserRepository()
		user := &models.User{Email: "user@example.com", PasswordHash: "x"}
		repo.seed(user)
		svc := NewAuthService(repo, testAccessSecret, testRefreshSecret)

		token, err := jwt.GenerateRefreshToken(user.ID, testRefreshSecret)
		if err != nil {
			t.Fatalf("failed to generate refresh token: %v", err)
		}

		result, err := svc.Refresh(context.Background(), token)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.AccessToken == "" || result.RefreshToken == "" {
			t.Fatal("expected non-empty tokens")
		}
	})

	t.Run("garbage token", func(t *testing.T) {
		repo := newFakeUserRepository()
		svc := NewAuthService(repo, testAccessSecret, testRefreshSecret)

		_, err := svc.Refresh(context.Background(), "not-a-jwt")
		requireAppErrorStatus(t, err, http.StatusUnauthorized)
	})

	t.Run("expired token", func(t *testing.T) {
		repo := newFakeUserRepository()
		user := &models.User{Email: "user@example.com", PasswordHash: "x"}
		repo.seed(user)
		svc := NewAuthService(repo, testAccessSecret, testRefreshSecret)

		_, err := svc.Refresh(context.Background(), expiredRefreshToken(t, user.ID))
		requireAppErrorStatus(t, err, http.StatusUnauthorized)
	})

	t.Run("user no longer exists", func(t *testing.T) {
		repo := newFakeUserRepository()
		svc := NewAuthService(repo, testAccessSecret, testRefreshSecret)

		token, err := jwt.GenerateRefreshToken(999, testRefreshSecret)
		if err != nil {
			t.Fatalf("failed to generate refresh token: %v", err)
		}

		_, err = svc.Refresh(context.Background(), token)
		requireAppErrorStatus(t, err, http.StatusUnauthorized)
	})
}
