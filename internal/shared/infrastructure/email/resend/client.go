package resend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
)

const defaultBaseURL = "https://api.resend.com"

// Message is a generic outgoing email.
type Message struct {
	From           string            `json:"from"`
	To             []string          `json:"to"`
	Cc             []string          `json:"cc,omitempty"`
	Bcc            []string          `json:"bcc,omitempty"`
	ReplyTo        []string          `json:"reply_to,omitempty"`
	Subject        string            `json:"subject"`
	Text           string            `json:"text,omitempty"`
	HTML           string            `json:"html,omitempty"`
	Headers        map[string]string `json:"headers,omitempty"`
	Tags           []Tag             `json:"tags,omitempty"`
	IdempotencyKey string            `json:"-"` // sent as a header, not in the body
}

// Tag is a Resend metadata tag.
type Tag struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// APIError is returned when Resend responds with a non-2xx status.
type APIError struct {
	StatusCode int
	Name       string `json:"name"`
	Message    string `json:"message"`
	Body       string `json:"-"`
}

func (e *APIError) Error() string {
	if e.Name != "" {
		return fmt.Sprintf("resend: API error %d (%s): %s", e.StatusCode, e.Name, e.Message)
	}
	return fmt.Sprintf("resend: API returned %d: %s", e.StatusCode, e.Body)
}

// Client is a thin, reusable Resend API client.
type Client struct {
	apiKey  string
	from    string
	baseURL string
	http    *http.Client
}

// New builds a Client. It returns an error instead of panicking on bad config.
func New(cfg *config.ResendConfig, httpClient *http.Client) (*Client, error) {
	if cfg == nil {
		return nil, errors.New("resend: config is required")
	}
	if cfg.APIKey == "" {
		return nil, errors.New("resend: api key is required")
	}

	baseURL := strings.TrimRight(cfg.BaseURL, "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	if httpClient == nil {
		timeout := cfg.Timeout
		if timeout == 0 {
			timeout = 10 * time.Second
		}
		httpClient = &http.Client{Timeout: timeout}
	}

	return &Client{
		apiKey:  cfg.APIKey,
		from:    cfg.From,
		baseURL: baseURL,
		http:    httpClient,
	}, nil
}

// Send sends an email and returns the Resend email ID.
func (c *Client) Send(ctx context.Context, msg Message) (string, error) {
	if msg.From == "" {
		msg.From = c.from
	}
	if msg.From == "" {
		return "", errors.New("resend: from address is required")
	}
	if len(msg.To) == 0 {
		return "", errors.New("resend: at least one recipient is required")
	}
	if msg.Text == "" && msg.HTML == "" {
		return "", errors.New("resend: text or html body is required")
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return "", fmt.Errorf("resend: marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/emails", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("resend: create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	if msg.IdempotencyKey != "" {
		req.Header.Set("Idempotency-Key", msg.IdempotencyKey)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("resend: send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("resend: read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		apiErr := &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
		_ = json.Unmarshal(respBody, apiErr) // best effort; Body is the fallback
		return "", apiErr
	}

	var ok struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(respBody, &ok); err != nil {
		return "", fmt.Errorf("resend: unmarshal response: %w (body: %s)", err, string(respBody))
	}
	return ok.ID, nil
}