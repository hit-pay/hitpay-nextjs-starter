// Package hitpay is a zero-dependency HitPay REST client (stdlib net/http only).
//
// Env: HITPAY_API_KEY, HITPAY_WEBHOOK_SALT, HITPAY_ENV ("sandbox" default | "live").
package hitpay

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	SandboxBaseURL = "https://api.sandbox.hit-pay.com"
	LiveBaseURL    = "https://api.hit-pay.com"
)

type Client struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

// NewFromEnv builds a client from HITPAY_API_KEY and HITPAY_ENV.
func NewFromEnv() (*Client, error) {
	key := os.Getenv("HITPAY_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("HITPAY_API_KEY is not set")
	}
	base := SandboxBaseURL
	if os.Getenv("HITPAY_ENV") == "live" {
		base = LiveBaseURL
	}
	return &Client{APIKey: key, BaseURL: base, HTTPClient: &http.Client{Timeout: 30 * time.Second}}, nil
}

type APIError struct {
	Status int
	Body   string
}

func (e *APIError) Error() string { return fmt.Sprintf("HitPay API error %d: %s", e.Status, e.Body) }

func (c *Client) do(ctx context.Context, method, path string, query, form url.Values, out any) error {
	u := c.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return err
	}
	req.Header.Set("X-BUSINESS-API-KEY", c.APIKey)
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Accept", "application/json")
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		return &APIError{Status: res.StatusCode, Body: string(raw)}
	}
	if out == nil || len(raw) == 0 {
		return nil
	}
	return json.Unmarshal(raw, out)
}

// --- Payment method discovery ------------------------------------------------

type PaymentMethod struct {
	Code             string  `json:"code"`
	Name             *string `json:"name"`
	Status           string  `json:"status"` // only "enabled" can take payments now
	Reason           *string `json:"reason"`
	ConfirmationTime *string `json:"confirmation_time"`
	Refundable       *bool   `json:"refundable"`
	MaxRefundDays    *int    `json:"max_refund_days"`
}

// ListPaymentMethods calls GET /v1/payment-methods?currency=<ccy>.
func (c *Client) ListPaymentMethods(ctx context.Context, currency string) ([]PaymentMethod, error) {
	var res struct {
		Data []PaymentMethod `json:"data"`
	}
	err := c.do(ctx, http.MethodGet, "/v1/payment-methods", url.Values{"currency": {strings.ToLower(currency)}}, nil, &res)
	return res.Data, err
}

// --- Payment requests --------------------------------------------------------

type CreatePaymentRequestInput struct {
	Amount          string
	Currency        string
	ReferenceNumber string
	RedirectURL     string
	PaymentMethods  []string // empty = every method enabled on the account
	Email           string
	Name            string
	Purpose         string
}

type PaymentRequest struct {
	ID              string   `json:"id"`
	Status          string   `json:"status"`
	URL             string   `json:"url"`
	Amount          string   `json:"amount"`
	Currency        string   `json:"currency"`
	ReferenceNumber *string  `json:"reference_number"`
	PaymentMethods  []string `json:"payment_methods"`
	Payments        []struct {
		ID       string `json:"id"`
		Status   string `json:"status"`
		Amount   string `json:"amount"`
		Currency string `json:"currency"`
	} `json:"payments"`
}

// CreatePaymentRequest calls POST /v1/payment-requests. Store the returned ID,
// then redirect the buyer to URL.
func (c *Client) CreatePaymentRequest(ctx context.Context, in CreatePaymentRequestInput) (*PaymentRequest, error) {
	form := url.Values{
		"amount":           {in.Amount},
		"currency":         {in.Currency},
		"reference_number": {in.ReferenceNumber},
		"redirect_url":     {in.RedirectURL},
	}
	for _, code := range in.PaymentMethods {
		form.Add("payment_methods[]", code)
	}
	for k, v := range map[string]string{"email": in.Email, "name": in.Name, "purpose": in.Purpose} {
		if v != "" {
			form.Set(k, v)
		}
	}
	var pr PaymentRequest
	if err := c.do(ctx, http.MethodPost, "/v1/payment-requests", nil, form, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

// CreateCountryPaymentRequest applies a country preset, filtered by discovery.
func (c *Client) CreateCountryPaymentRequest(ctx context.Context, country string, in CreatePaymentRequestInput) (*PaymentRequest, error) {
	preset, ok := CountryPresets[country]
	if !ok {
		return nil, fmt.Errorf("unknown country %q", country)
	}
	discovered, err := c.ListPaymentMethods(ctx, preset.Currency)
	if err != nil {
		return nil, err
	}
	in.Currency = preset.Currency
	in.PaymentMethods = ResolveMethods(country, discovered)
	return c.CreatePaymentRequest(ctx, in)
}

// --- Reconciliation ----------------------------------------------------------

func (c *Client) GetPaymentRequest(ctx context.Context, id string) (*PaymentRequest, error) {
	var pr PaymentRequest
	if err := c.do(ctx, http.MethodGet, "/v1/payment-requests/"+url.PathEscape(id), nil, nil, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

func (c *Client) GetCharge(ctx context.Context, id string) (map[string]any, error) {
	var charge map[string]any
	err := c.do(ctx, http.MethodGet, "/v1/charges/"+url.PathEscape(id), nil, nil, &charge)
	return charge, err
}

func (c *Client) ListPaymentAttempts(ctx context.Context, chargeID, status string) ([]map[string]any, error) {
	q := url.Values{}
	if status != "" {
		q.Set("status", status)
	}
	var res struct {
		Data []map[string]any `json:"data"`
	}
	err := c.do(ctx, http.MethodGet, "/v1/charges/"+url.PathEscape(chargeID)+"/payment-attempts", q, nil, &res)
	return res.Data, err
}

// ListPayoutCharges calls GET /v1/payouts/{payout_id}/charges, following the cursor.
func (c *Client) ListPayoutCharges(ctx context.Context, payoutID string) ([]map[string]any, error) {
	var all []map[string]any
	cursor := ""
	for {
		q := url.Values{"per_page": {"100"}}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		var page struct {
			Data []map[string]any `json:"data"`
			Meta struct {
				NextCursor *string `json:"next_cursor"`
			} `json:"meta"`
			NextCursor *string `json:"next_cursor"`
		}
		if err := c.do(ctx, http.MethodGet, "/v1/payouts/"+url.PathEscape(payoutID)+"/charges", q, nil, &page); err != nil {
			return nil, err
		}
		all = append(all, page.Data...)
		switch {
		case page.Meta.NextCursor != nil && *page.Meta.NextCursor != "":
			cursor = *page.Meta.NextCursor
		case page.NextCursor != nil && *page.NextCursor != "":
			cursor = *page.NextCursor
		default:
			return all, nil
		}
	}
}
