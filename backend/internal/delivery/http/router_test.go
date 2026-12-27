package httpdelivery_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	httpdelivery "github.com/crm-boilerplate/backend/internal/delivery/http"
	"github.com/crm-boilerplate/backend/internal/delivery/http/handler"
	"github.com/crm-boilerplate/backend/internal/infrastructure/security"
)

func TestHealthAndReadyEndpoints(t *testing.T) {
	jwtMgr := security.NewJWTManager("test-access-secret-12345678901234", "test-refresh-secret-1234567890123", 15*time.Minute, time.Hour)

	okRouter := httpdelivery.NewRouter(httpdelivery.RouterDeps{
		Env:    "test",
		Tokens: jwtMgr,
		Health: handler.NewHealthHandler(
			func(_ context.Context) error { return nil },
			func(_ context.Context) error { return nil },
		),
		Auth:       &handler.AuthHandler{},
		Companies:  &handler.CompanyHandler{},
		Contacts:   &handler.ContactHandler{},
		Deals:      &handler.DealHandler{},
		Tasks:      &handler.TaskHandler{},
		Activities: &handler.ActivityHandler{},
		Analytics:  &handler.AnalyticsHandler{},
	})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	okRouter.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected /healthz 200, got %d", w.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/readyz", nil)
	w = httptest.NewRecorder()
	okRouter.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected /readyz 200, got %d", w.Code)
	}

	degradedRouter := httpdelivery.NewRouter(httpdelivery.RouterDeps{
		Env:    "test",
		Tokens: jwtMgr,
		Health: handler.NewHealthHandler(
			func(_ context.Context) error { return errors.New("db down") },
			func(_ context.Context) error { return nil },
		),
		Auth:       &handler.AuthHandler{},
		Companies:  &handler.CompanyHandler{},
		Contacts:   &handler.ContactHandler{},
		Deals:      &handler.DealHandler{},
		Tasks:      &handler.TaskHandler{},
		Activities: &handler.ActivityHandler{},
		Analytics:  &handler.AnalyticsHandler{},
	})

	req = httptest.NewRequest(http.MethodGet, "/readyz", nil)
	w = httptest.NewRecorder()
	degradedRouter.ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected degraded /readyz 503, got %d", w.Code)
	}
}

func TestSwaggerEndpoints(t *testing.T) {
	jwtMgr := security.NewJWTManager("test-access-secret-12345678901234", "test-refresh-secret-1234567890123", 15*time.Minute, time.Hour)

	enabledRouter := httpdelivery.NewRouter(httpdelivery.RouterDeps{
		Env:            "test",
		SwaggerEnabled: true,
		Tokens:         jwtMgr,
		Health:         handler.NewHealthHandler(nil, nil),
		Auth:           &handler.AuthHandler{},
		Companies:      &handler.CompanyHandler{},
		Contacts:       &handler.ContactHandler{},
		Deals:          &handler.DealHandler{},
		Tasks:          &handler.TaskHandler{},
		Activities:     &handler.ActivityHandler{},
		Analytics:      &handler.AnalyticsHandler{},
	})

	req := httptest.NewRequest(http.MethodGet, "/swagger/", nil)
	w := httptest.NewRecorder()
	enabledRouter.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected /swagger/ 200, got %d", w.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/swagger/openapi.yaml", nil)
	w = httptest.NewRecorder()
	enabledRouter.ServeHTTP(w, req)
	if w.Code != http.StatusOK || len(w.Body.Bytes()) == 0 {
		t.Fatalf("expected /swagger/openapi.yaml 200 with content, got %d", w.Code)
	}

	disabledRouter := httpdelivery.NewRouter(httpdelivery.RouterDeps{
		Env:            "test",
		SwaggerEnabled: false,
		Tokens:         jwtMgr,
		Health:         handler.NewHealthHandler(nil, nil),
		Auth:           &handler.AuthHandler{},
		Companies:      &handler.CompanyHandler{},
		Contacts:       &handler.ContactHandler{},
		Deals:          &handler.DealHandler{},
		Tasks:          &handler.TaskHandler{},
		Activities:     &handler.ActivityHandler{},
		Analytics:      &handler.AnalyticsHandler{},
	})

	req = httptest.NewRequest(http.MethodGet, "/swagger/", nil)
	w = httptest.NewRecorder()
	disabledRouter.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected disabled /swagger/ 404, got %d", w.Code)
	}
}
