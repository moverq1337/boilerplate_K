package domain

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleManager Role = "manager"
	RoleViewer  Role = "viewer"
)

func (r Role) IsValid() bool {
	switch r {
	case RoleAdmin, RoleManager, RoleViewer:
		return true
	default:
		return false
	}
}

type Permission string

const (
	PermUsersRead       Permission = "users:read"
	PermUsersWrite      Permission = "users:write"
	PermCompaniesRead   Permission = "companies:read"
	PermCompaniesWrite  Permission = "companies:write"
	PermContactsRead    Permission = "contacts:read"
	PermContactsWrite   Permission = "contacts:write"
	PermDealsRead       Permission = "deals:read"
	PermDealsWrite      Permission = "deals:write"
	PermTasksRead       Permission = "tasks:read"
	PermTasksWrite      Permission = "tasks:write"
	PermActivitiesRead  Permission = "activities:read"
	PermActivitiesWrite Permission = "activities:write"
	PermAnalyticsRead   Permission = "analytics:read"
	PermPaymentsRead    Permission = "payments:read"
	PermPaymentsWrite   Permission = "payments:write"
)

var rolePermissions = map[Role]map[Permission]bool{
	RoleAdmin: {
		PermUsersRead:       true,
		PermUsersWrite:      true,
		PermCompaniesRead:   true,
		PermCompaniesWrite:  true,
		PermContactsRead:    true,
		PermContactsWrite:   true,
		PermDealsRead:       true,
		PermDealsWrite:      true,
		PermTasksRead:       true,
		PermTasksWrite:      true,
		PermActivitiesRead:  true,
		PermActivitiesWrite: true,
		PermAnalyticsRead:   true,
		PermPaymentsRead:    true,
		PermPaymentsWrite:   true,
	},
	RoleManager: {
		PermUsersRead:       true,
		PermCompaniesRead:   true,
		PermCompaniesWrite:  true,
		PermContactsRead:    true,
		PermContactsWrite:   true,
		PermDealsRead:       true,
		PermDealsWrite:      true,
		PermTasksRead:       true,
		PermTasksWrite:      true,
		PermActivitiesRead:  true,
		PermActivitiesWrite: true,
		PermAnalyticsRead:   true,
		PermPaymentsRead:    true,
		PermPaymentsWrite:   true,
	},
	RoleViewer: {
		PermUsersRead:      true,
		PermCompaniesRead:  true,
		PermContactsRead:   true,
		PermDealsRead:      true,
		PermTasksRead:      true,
		PermActivitiesRead: true,
		PermAnalyticsRead:  true,
		PermPaymentsRead:   true,
	},
}

func HasPermission(role Role, perm Permission) bool {
	perms, ok := rolePermissions[role]
	if !ok {
		return false
	}
	return perms[perm]
}

type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	FullName     string    `json:"full_name"`
	Role         Role      `json:"role"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type AuthTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

type TokenClaims struct {
	UserID    uuid.UUID
	Email     string
	Role      Role
	TokenID   string
	ExpiresAt time.Time
}
