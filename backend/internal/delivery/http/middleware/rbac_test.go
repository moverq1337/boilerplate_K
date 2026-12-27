package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/crm-boilerplate/backend/internal/delivery/http/middleware"
	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/crm-boilerplate/backend/internal/infrastructure/security"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestAuthAndRBACMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtMgr := security.NewJWTManager("access-secret-for-test-1234567890", "refresh-secret-for-test-1234567890", 15*time.Minute, time.Hour)

	r := gin.New()
	r.Use(middleware.Auth(jwtMgr))
	r.GET("/deals", middleware.RequirePermission(domain.PermDealsRead), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	r.POST("/deals", middleware.RequirePermission(domain.PermDealsWrite), func(c *gin.Context) {
		c.Status(http.StatusCreated)
	})
	r.PATCH("/users", middleware.RequirePermission(domain.PermUsersWrite), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	makeToken := func(role domain.Role) string {
		pair, _, _, err := jwtMgr.GeneratePair(&domain.User{
			ID:    uuid.New(),
			Email: string(role) + "@crm.local",
			Role:  role,
		})
		if err != nil {
			t.Fatalf("generate token: %v", err)
		}
		return pair.AccessToken
	}

	cases := []struct {
		name   string
		method string
		path   string
		token  string
		want   int
	}{
		{"unauthenticated blocked", http.MethodGet, "/deals", "", http.StatusUnauthorized},
		{"viewer can read deals", http.MethodGet, "/deals", makeToken(domain.RoleViewer), http.StatusOK},
		{"viewer cannot create deals", http.MethodPost, "/deals", makeToken(domain.RoleViewer), http.StatusForbidden},
		{"manager can create deals", http.MethodPost, "/deals", makeToken(domain.RoleManager), http.StatusCreated},
		{"manager cannot edit users", http.MethodPatch, "/users", makeToken(domain.RoleManager), http.StatusForbidden},
		{"admin can edit users", http.MethodPatch, "/users", makeToken(domain.RoleAdmin), http.StatusOK},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatalf("got status %d, want %d", w.Code, tc.want)
			}
		})
	}
}
