package yookassa

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/google/uuid"
)

// Client talks to the official YooKassa REST API v3.
type Client struct {
	baseURL    string
	shopID     string
	secretKey  string
	httpClient *http.Client
}

func NewClient(baseURL, shopID, secretKey string) *Client {
	return NewClientWithHTTP(baseURL, shopID, secretKey, &http.Client{
		Timeout: 10 * time.Second,
	})
}

func NewClientWithHTTP(baseURL, shopID, secretKey string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		shopID:     shopID,
		secretKey:  secretKey,
		httpClient: httpClient,
	}
}

func (c *Client) IsMock() bool { return false }

type createPaymentPayload struct {
	Amount       amountPayload       `json:"amount"`
	Capture      bool                `json:"capture"`
	Confirmation confirmationPayload `json:"confirmation"`
	Description  string              `json:"description,omitempty"`
	Metadata     map[string]string   `json:"metadata,omitempty"`
}

type amountPayload struct {
	Value    string `json:"value"`
	Currency string `json:"currency"`
}

type confirmationPayload struct {
	Type      string `json:"type"`
	ReturnURL string `json:"return_url"`
}

type paymentAPIResponse struct {
	ID           string `json:"id"`
	Status       string `json:"status"`
	Paid         bool   `json:"paid"`
	Confirmation struct {
		ConfirmationURL string `json:"confirmation_url"`
	} `json:"confirmation"`
}

func (c *Client) CreatePayment(ctx context.Context, req domain.GatewayCreatePaymentRequest) (*domain.GatewayPaymentResult, error) {
	body := createPaymentPayload{
		Amount: amountPayload{
			Value:    fmt.Sprintf("%.2f", req.Amount),
			Currency: req.Currency,
		},
		Capture: true,
		Confirmation: confirmationPayload{
			Type:      "redirect",
			ReturnURL: req.ReturnURL,
		},
		Description: req.Description,
		Metadata:    req.Metadata,
	}

	rawBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal yookassa request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/payments", bytes.NewReader(rawBody))
	if err != nil {
		return nil, err
	}
	httpReq.SetBasicAuth(c.shopID, c.secretKey)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Idempotence-Key", req.IdempotenceKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("yookassa api call: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("yookassa api error (status %d): %s", resp.StatusCode, string(respBytes))
	}

	var parsed paymentAPIResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("parse yookassa response: %w", err)
	}

	return &domain.GatewayPaymentResult{
		ExternalID:      parsed.ID,
		Status:          domain.PaymentStatus(parsed.Status),
		ConfirmationURL: parsed.Confirmation.ConfirmationURL,
		Paid:            parsed.Paid,
	}, nil
}

func (c *Client) GetPayment(ctx context.Context, externalID string) (*domain.GatewayPaymentResult, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/payments/"+externalID, nil)
	if err != nil {
		return nil, err
	}
	httpReq.SetBasicAuth(c.shopID, c.secretKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("yookassa get payment: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("yookassa get payment error (status %d): %s", resp.StatusCode, string(respBytes))
	}

	var parsed paymentAPIResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("parse yookassa payment: %w", err)
	}

	return &domain.GatewayPaymentResult{
		ExternalID:      parsed.ID,
		Status:          domain.PaymentStatus(parsed.Status),
		ConfirmationURL: parsed.Confirmation.ConfirmationURL,
		Paid:            parsed.Paid,
	}, nil
}

// MockClient simulates YooKassa locally when YOOKASSA_MODE=mock or credentials are unset.
type MockClient struct {
	mu       sync.RWMutex
	payments map[string]*domain.GatewayPaymentResult
}

func NewMockClient() *MockClient {
	return &MockClient{
		payments: make(map[string]*domain.GatewayPaymentResult),
	}
}

func (m *MockClient) IsMock() bool { return true }

func (m *MockClient) CreatePayment(_ context.Context, _ domain.GatewayCreatePaymentRequest) (*domain.GatewayPaymentResult, error) {
	extID := "yk_mock_" + uuid.NewString()[:12]
	res := &domain.GatewayPaymentResult{
		ExternalID:      extID,
		Status:          domain.PaymentStatusPending,
		ConfirmationURL: fmt.Sprintf("https://yoomoney.ru/checkout/payments/v2/contract?orderId=%s", extID),
		Paid:            false,
	}
	m.mu.Lock()
	m.payments[extID] = res
	m.mu.Unlock()
	return res, nil
}

func (m *MockClient) GetPayment(_ context.Context, externalID string) (*domain.GatewayPaymentResult, error) {
	m.mu.RLock()
	p, ok := m.payments[externalID]
	m.mu.RUnlock()
	if !ok {
		return &domain.GatewayPaymentResult{
			ExternalID: externalID,
			Status:     domain.PaymentStatusSucceeded,
			Paid:       true,
		}, nil
	}
	cp := *p
	return &cp, nil
}
