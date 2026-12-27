package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/google/uuid"
)

type AuthUseCase struct {
	users        domain.UserRepository
	tokens       domain.TokenManager
	refreshStore domain.RefreshTokenStore
	hasher       domain.PasswordHasher
}

func NewAuthUseCase(
	users domain.UserRepository,
	tokens domain.TokenManager,
	refreshStore domain.RefreshTokenStore,
	hasher domain.PasswordHasher,
) *AuthUseCase {
	return &AuthUseCase{
		users:        users,
		tokens:       tokens,
		refreshStore: refreshStore,
		hasher:       hasher,
	}
}

type RegisterInput struct {
	Email    string
	Password string
	FullName string
}

type AuthResult struct {
	User   *domain.User       `json:"user"`
	Tokens *domain.AuthTokens `json:"tokens"`
}

func (uc *AuthUseCase) Register(ctx context.Context, in RegisterInput) (*AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	fullName := strings.TrimSpace(in.FullName)
	if email == "" || !strings.Contains(email, "@") {
		return nil, fmt.Errorf("%w: valid email is required", domain.ErrInvalidInput)
	}
	if len(in.Password) < 8 {
		return nil, fmt.Errorf("%w: password must be at least 8 characters", domain.ErrInvalidInput)
	}
	if fullName == "" {
		return nil, fmt.Errorf("%w: full_name is required", domain.ErrInvalidInput)
	}

	if existing, err := uc.users.GetByEmail(ctx, email); err == nil && existing != nil {
		return nil, fmt.Errorf("%w: email already registered", domain.ErrConflict)
	}

	hash, err := uc.hasher.Hash(in.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	// First registered user becomes admin automatically; subsequent self-registrations get manager role in boilerplate mode.
	role := domain.RoleManager
	if count, err := uc.users.Count(ctx); err == nil && count == 0 {
		role = domain.RoleAdmin
	}

	now := time.Now().UTC()
	user := &domain.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: hash,
		FullName:     fullName,
		Role:         role,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := uc.users.Create(ctx, user); err != nil {
		return nil, err
	}

	tokens, err := uc.issueTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	return &AuthResult{User: user, Tokens: tokens}, nil
}

func (uc *AuthUseCase) Login(ctx context.Context, email, password string) (*AuthResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return nil, domain.ErrInvalidCredentials
	}

	user, err := uc.users.GetByEmail(ctx, email)
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	if !user.IsActive {
		return nil, domain.ErrUserInactive
	}
	if err := uc.hasher.Compare(user.PasswordHash, password); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	tokens, err := uc.issueTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	return &AuthResult{User: user, Tokens: tokens}, nil
}

func (uc *AuthUseCase) Refresh(ctx context.Context, refreshToken string) (*AuthResult, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return nil, domain.ErrUnauthorized
	}

	claims, err := uc.tokens.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, domain.ErrUnauthorized
	}

	exists, err := uc.refreshStore.Exists(ctx, claims.TokenID)
	if err != nil || !exists {
		return nil, domain.ErrUnauthorized
	}

	user, err := uc.users.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, domain.ErrUnauthorized
	}
	if !user.IsActive {
		return nil, domain.ErrUserInactive
	}

	// Rotate refresh token.
	_ = uc.refreshStore.Revoke(ctx, claims.TokenID)

	tokens, err := uc.issueTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	return &AuthResult{User: user, Tokens: tokens}, nil
}

func (uc *AuthUseCase) Logout(ctx context.Context, refreshToken string) error {
	if strings.TrimSpace(refreshToken) == "" {
		return nil
	}
	claims, err := uc.tokens.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil
	}
	return uc.refreshStore.Revoke(ctx, claims.TokenID)
}

func (uc *AuthUseCase) Me(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	return uc.users.GetByID(ctx, userID)
}

func (uc *AuthUseCase) ListUsers(ctx context.Context, p domain.Pagination) (domain.PageResult[domain.User], error) {
	p.Normalize()
	return uc.users.List(ctx, p)
}

type UpdateUserInput struct {
	Role     *domain.Role
	IsActive *bool
	FullName *string
}

func (uc *AuthUseCase) UpdateUser(ctx context.Context, actorID, targetID uuid.UUID, in UpdateUserInput) (*domain.User, error) {
	user, err := uc.users.GetByID(ctx, targetID)
	if err != nil {
		return nil, err
	}

	if in.Role != nil {
		if !in.Role.IsValid() {
			return nil, fmt.Errorf("%w: invalid role", domain.ErrInvalidInput)
		}
		if actorID == targetID && *in.Role != domain.RoleAdmin {
			return nil, fmt.Errorf("%w: cannot remove your own admin role", domain.ErrInvalidInput)
		}
		user.Role = *in.Role
	}

	if in.IsActive != nil {
		if actorID == targetID && !*in.IsActive {
			return nil, fmt.Errorf("%w: cannot deactivate your own account", domain.ErrInvalidInput)
		}
		user.IsActive = *in.IsActive
	}

	if in.FullName != nil {
		name := strings.TrimSpace(*in.FullName)
		if name == "" {
			return nil, fmt.Errorf("%w: full_name cannot be empty", domain.ErrInvalidInput)
		}
		user.FullName = name
	}

	user.UpdatedAt = time.Now().UTC()
	if err := uc.users.Update(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (uc *AuthUseCase) issueTokens(ctx context.Context, user *domain.User) (*domain.AuthTokens, error) {
	tokens, tokenID, refreshTTL, err := uc.tokens.GeneratePair(user)
	if err != nil {
		return nil, fmt.Errorf("generate token pair: %w", err)
	}
	if err := uc.refreshStore.Store(ctx, tokenID, user.ID, refreshTTL); err != nil {
		return nil, fmt.Errorf("store refresh token: %w", err)
	}
	return tokens, nil
}
