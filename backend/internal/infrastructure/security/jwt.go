package security

import (
	"fmt"
	"time"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTManager struct {
	accessSecret  []byte
	refreshSecret []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
}

type customClaims struct {
	Email     string      `json:"email"`
	Role      domain.Role `json:"role"`
	TokenType string      `json:"token_type"`
	jwt.RegisteredClaims
}

func NewJWTManager(accessSecret, refreshSecret string, accessTTL, refreshTTL time.Duration) *JWTManager {
	return &JWTManager{
		accessSecret:  []byte(accessSecret),
		refreshSecret: []byte(refreshSecret),
		accessTTL:     accessTTL,
		refreshTTL:    refreshTTL,
	}
}

func (m *JWTManager) GeneratePair(user *domain.User) (*domain.AuthTokens, string, time.Duration, error) {
	now := time.Now().UTC()
	accessExp := now.Add(m.accessTTL)
	refreshExp := now.Add(m.refreshTTL)
	refreshJTI := uuid.NewString()

	accessToken, err := m.signToken(user, "access", uuid.NewString(), now, accessExp, m.accessSecret)
	if err != nil {
		return nil, "", 0, err
	}

	refreshToken, err := m.signToken(user, "refresh", refreshJTI, now, refreshExp, m.refreshSecret)
	if err != nil {
		return nil, "", 0, err
	}

	return &domain.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(m.accessTTL.Seconds()),
	}, refreshJTI, m.refreshTTL, nil
}

func (m *JWTManager) ParseAccessToken(tokenStr string) (*domain.TokenClaims, error) {
	return m.parse(tokenStr, "access", m.accessSecret)
}

func (m *JWTManager) ParseRefreshToken(tokenStr string) (*domain.TokenClaims, error) {
	return m.parse(tokenStr, "refresh", m.refreshSecret)
}

func (m *JWTManager) signToken(
	user *domain.User,
	tokenType string,
	jti string,
	now time.Time,
	exp time.Time,
	secret []byte,
) (string, error) {
	claims := customClaims{
		Email:     user.Email,
		Role:      user.Role,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
			ID:        jti,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
			Issuer:    "crm-boilerplate",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func (m *JWTManager) parse(tokenStr, expectedType string, secret []byte) (*domain.TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &customClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return secret, nil
	})
	if err != nil || !token.Valid {
		return nil, domain.ErrUnauthorized
	}

	claims, ok := token.Claims.(*customClaims)
	if !ok || claims.TokenType != expectedType {
		return nil, domain.ErrUnauthorized
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return nil, domain.ErrUnauthorized
	}

	var exp time.Time
	if claims.ExpiresAt != nil {
		exp = claims.ExpiresAt.Time
	}

	return &domain.TokenClaims{
		UserID:    userID,
		Email:     claims.Email,
		Role:      claims.Role,
		TokenID:   claims.ID,
		ExpiresAt: exp,
	}, nil
}
