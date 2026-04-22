package user_test

import (
	"context"
	"testing"
	"time"

	"github.com/ducnpdev/godev-kit/pkg/auth"
	"github.com/ducnpdev/godev-kit/pkg/errutil"
	"github.com/ducnpdev/godev-kit/services/user/internal/entity"
	usecase "github.com/ducnpdev/godev-kit/services/user/internal/usecase/user"
	"github.com/rs/zerolog"
	"errors"
)

// mockUserRepo is a simple test double for repo.UserRepo.
type mockUserRepo struct {
	users map[string]*entity.User
	nextID int64
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[string]*entity.User), nextID: 1}
}

func (m *mockUserRepo) Create(_ context.Context, user entity.User) (*entity.User, error) {
	user.ID = m.nextID
	m.nextID++
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	m.users[user.Email] = &user
	return &user, nil
}

func (m *mockUserRepo) GetByID(_ context.Context, id int64) (*entity.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, errutil.ErrNotFound
}

func (m *mockUserRepo) GetByEmail(_ context.Context, email string) (*entity.User, error) {
	u, ok := m.users[email]
	if !ok {
		return nil, errutil.ErrNotFound
	}
	return u, nil
}

func TestRegister_Success(t *testing.T) {
	repo := newMockUserRepo()
	uc := usecase.New(repo, "test-secret-key-32-chars-long!!", 15*time.Minute, 168*time.Hour, zerolog.Nop())

	user, err := uc.Register(context.Background(), entity.RegisterInput{
		FullName: "John Doe",
		Email:    "john@example.com",
		Password: "securePassword123",
	})

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if user.ID == 0 {
		t.Fatal("expected user ID to be set")
	}
	if user.Email != "john@example.com" {
		t.Fatalf("expected email john@example.com, got %s", user.Email)
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	repo := newMockUserRepo()
	uc := usecase.New(repo, "test-secret-key-32-chars-long!!", 15*time.Minute, 168*time.Hour, zerolog.Nop())

	_, _ = uc.Register(context.Background(), entity.RegisterInput{
		FullName: "John Doe", Email: "john@example.com", Password: "password123",
	})

	_, err := uc.Register(context.Background(), entity.RegisterInput{
		FullName: "Jane Doe", Email: "john@example.com", Password: "password456",
	})

	if !errors.Is(err, errutil.ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists, got: %v", err)
	}
}

func TestLogin_Success(t *testing.T) {
	repo := newMockUserRepo()
	uc := usecase.New(repo, "test-secret-key-32-chars-long!!", 15*time.Minute, 168*time.Hour, zerolog.Nop())

	_, _ = uc.Register(context.Background(), entity.RegisterInput{
		FullName: "John Doe", Email: "john@example.com", Password: "securePassword123",
	})

	tokenPair, user, err := uc.Login(context.Background(), entity.LoginInput{
		Email: "john@example.com", Password: "securePassword123",
	})

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if tokenPair.AccessToken == "" {
		t.Fatal("expected access token to be set")
	}
	if user.Email != "john@example.com" {
		t.Fatalf("expected email john@example.com, got %s", user.Email)
	}

	// Verify the token is valid
	claims, err := auth.ParseAndValidateToken("test-secret-key-32-chars-long!!", tokenPair.AccessToken)
	if err != nil {
		t.Fatalf("expected valid token, got: %v", err)
	}
	if claims.UserID != user.ID {
		t.Fatalf("expected user_id %d in claims, got %d", user.ID, claims.UserID)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	repo := newMockUserRepo()
	uc := usecase.New(repo, "test-secret-key-32-chars-long!!", 15*time.Minute, 168*time.Hour, zerolog.Nop())

	_, _ = uc.Register(context.Background(), entity.RegisterInput{
		FullName: "John Doe", Email: "john@example.com", Password: "securePassword123",
	})

	_, _, err := uc.Login(context.Background(), entity.LoginInput{
		Email: "john@example.com", Password: "wrongPassword",
	})

	if !errors.Is(err, errutil.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized, got: %v", err)
	}
}
