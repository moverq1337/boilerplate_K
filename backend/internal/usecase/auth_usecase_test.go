package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/crm-boilerplate/backend/internal/infrastructure/security"
	"github.com/crm-boilerplate/backend/internal/usecase"
	"github.com/google/uuid"
)

type memUserRepo struct {
	users map[uuid.UUID]*domain.User
}

func newMemUserRepo() *memUserRepo {
	return &memUserRepo{users: make(map[uuid.UUID]*domain.User)}
}

func (r *memUserRepo) Create(_ context.Context, u *domain.User) error {
	cp := *u
	r.users[u.ID] = &cp
	return nil
}

func (r *memUserRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (r *memUserRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	for _, u := range r.users {
		if u.Email == email {
			cp := *u
			return &cp, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *memUserRepo) List(_ context.Context, p domain.Pagination) (domain.PageResult[domain.User], error) {
	items := make([]domain.User, 0, len(r.users))
	for _, u := range r.users {
		items = append(items, *u)
	}
	return domain.NewPageResult(items, int64(len(items)), p), nil
}

func (r *memUserRepo) Update(_ context.Context, u *domain.User) error {
	if _, ok := r.users[u.ID]; !ok {
		return domain.ErrNotFound
	}
	cp := *u
	r.users[u.ID] = &cp
	return nil
}

func (r *memUserRepo) Count(_ context.Context) (int64, error) {
	return int64(len(r.users)), nil
}

type memRefreshStore struct {
	tokens map[string]uuid.UUID
}

func newMemRefreshStore() *memRefreshStore {
	return &memRefreshStore{tokens: make(map[string]uuid.UUID)}
}

func (s *memRefreshStore) Store(_ context.Context, tokenID string, userID uuid.UUID, _ time.Duration) error {
	s.tokens[tokenID] = userID
	return nil
}

func (s *memRefreshStore) Exists(_ context.Context, tokenID string) (bool, error) {
	_, ok := s.tokens[tokenID]
	return ok, nil
}

func (s *memRefreshStore) Revoke(_ context.Context, tokenID string) error {
	delete(s.tokens, tokenID)
	return nil
}

func TestAuthUseCase_RegisterLoginRefreshLogout(t *testing.T) {
	ctx := context.Background()
	users := newMemUserRepo()
	refreshStore := newMemRefreshStore()
	tokens := security.NewJWTManager("test-access-secret-key-32-chars!!", "test-refresh-secret-key-32-chars!", 15*time.Minute, 24*time.Hour)
	hasher := security.NewBcryptHasher()

	uc := usecase.NewAuthUseCase(users, tokens, refreshStore, hasher)

	// First user becomes admin
	res1, err := uc.Register(ctx, usecase.RegisterInput{
		Email:    "first@crm.local",
		Password: "Password123!",
		FullName: "First Admin",
	})
	if err != nil {
		t.Fatalf("unexpected register error: %v", err)
	}
	if res1.User.Role != domain.RoleAdmin {
		t.Fatalf("expected first user role admin, got %s", res1.User.Role)
	}

	// Duplicate email returns ErrConflict
	if _, err := uc.Register(ctx, usecase.RegisterInput{
		Email:    "first@crm.local",
		Password: "Password123!",
		FullName: "Duplicate",
	}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}

	// Second user becomes manager
	res2, err := uc.Register(ctx, usecase.RegisterInput{
		Email:    "second@crm.local",
		Password: "Password123!",
		FullName: "Second Manager",
	})
	if err != nil {
		t.Fatalf("unexpected second register error: %v", err)
	}
	if res2.User.Role != domain.RoleManager {
		t.Fatalf("expected second user role manager, got %s", res2.User.Role)
	}

	// Login with wrong password fails
	if _, err := uc.Login(ctx, "first@crm.local", "wrong"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	// Login with valid credentials succeeds
	loginRes, err := uc.Login(ctx, "first@crm.local", "Password123!")
	if err != nil {
		t.Fatalf("unexpected login error: %v", err)
	}

	// Refresh rotates token and revokes old one
	refreshed, err := uc.Refresh(ctx, loginRes.Tokens.RefreshToken)
	if err != nil {
		t.Fatalf("unexpected refresh error: %v", err)
	}
	if refreshed.Tokens.RefreshToken == loginRes.Tokens.RefreshToken {
		t.Fatalf("expected rotated refresh token")
	}
	if _, err := uc.Refresh(ctx, loginRes.Tokens.RefreshToken); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected reused refresh token to fail with ErrUnauthorized, got %v", err)
	}

	// Logout revokes active refresh token
	if err := uc.Logout(ctx, refreshed.Tokens.RefreshToken); err != nil {
		t.Fatalf("unexpected logout error: %v", err)
	}
	if _, err := uc.Refresh(ctx, refreshed.Tokens.RefreshToken); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected logged out refresh token to fail, got %v", err)
	}

	// Admin cannot demote themselves
	viewerRole := domain.RoleViewer
	if _, err := uc.UpdateUser(ctx, res1.User.ID, res1.User.ID, usecase.UpdateUserInput{Role: &viewerRole}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput when admin demotes self, got %v", err)
	}
}
