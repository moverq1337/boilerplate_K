package yookassa_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/crm-boilerplate/backend/internal/infrastructure/yookassa"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func jsonResponse(status int, payload any) *http.Response {
	raw, _ := json.Marshal(payload)
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(raw)),
	}
}

func TestYooKassaClient_CreateAndGetPayment(t *testing.T) {
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			user, pass, ok := r.BasicAuth()
			if !ok || user != "shop123" || pass != "secret_abc" {
				return jsonResponse(http.StatusUnauthorized, map[string]string{"error": "unauthorized"}), nil
			}

			if r.Method == http.MethodPost && r.URL.Path == "/v3/payments" {
				if r.Header.Get("Idempotence-Key") == "" {
					t.Errorf("missing Idempotence-Key header")
				}
				return jsonResponse(http.StatusOK, map[string]any{
					"id":     "2d9a0000-000f-5000-9000-1234567890ab",
					"status": "pending",
					"paid":   false,
					"confirmation": map[string]string{
						"confirmation_url": "https://yoomoney.ru/checkout/test",
					},
				}), nil
			}

			if r.Method == http.MethodGet && r.URL.Path == "/v3/payments/2d9a0000-000f-5000-9000-1234567890ab" {
				return jsonResponse(http.StatusOK, map[string]any{
					"id":     "2d9a0000-000f-5000-9000-1234567890ab",
					"status": "succeeded",
					"paid":   true,
				}), nil
			}

			return jsonResponse(http.StatusNotFound, map[string]string{"error": "not found"}), nil
		}),
	}

	client := yookassa.NewClientWithHTTP("https://api.yookassa.ru/v3", "shop123", "secret_abc", httpClient)
	created, err := client.CreatePayment(context.Background(), domain.GatewayCreatePaymentRequest{
		IdempotenceKey: "idem-key-1",
		Amount:         9900,
		Currency:       "RUB",
		Description:    "Invoice #1",
		ReturnURL:      "http://localhost/payments",
	})
	if err != nil {
		t.Fatalf("CreatePayment failed: %v", err)
	}
	if created.ExternalID != "2d9a0000-000f-5000-9000-1234567890ab" || created.ConfirmationURL == "" {
		t.Fatalf("unexpected create response: %+v", created)
	}

	fetched, err := client.GetPayment(context.Background(), created.ExternalID)
	if err != nil {
		t.Fatalf("GetPayment failed: %v", err)
	}
	if fetched.Status != domain.PaymentStatusSucceeded || !fetched.Paid {
		t.Fatalf("expected succeeded payment, got %+v", fetched)
	}
}
