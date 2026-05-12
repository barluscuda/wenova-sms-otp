package wenovasmsotp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	DefaultBaseURL   = "https://apimicroservices.wenova.fun"
	defaultTimeout   = 30 * time.Second
	maxResponseBytes = 1 << 20
)

var phoneNumberPattern = regexp.MustCompile(`^20\d{8}$`)

type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// Option customizes a Client created by NewClient.
type Option func(*Client) error

// APIError is returned when the Wenova API responds with a non-2xx status code.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message == "" {
		return fmt.Sprintf("wenova API returned status %d", e.StatusCode)
	}
	return e.Message
}

// NewClient creates a client with the given API key.
func NewClient(key string, opts ...Option) (*Client, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, errors.New("api key is required")
	}

	client := &Client{
		apiKey:  key,
		baseURL: DefaultBaseURL,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}

	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(client); err != nil {
			return nil, err
		}
	}

	if strings.TrimSpace(client.baseURL) == "" {
		return nil, errors.New("base URL is required")
	}
	if client.httpClient == nil {
		client.httpClient = &http.Client{Timeout: defaultTimeout}
	}

	return client, nil
}

// WithBaseURL overrides the default Wenova API base URL.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) error {
		baseURL = strings.TrimSpace(baseURL)
		if baseURL == "" {
			return errors.New("base URL is required")
		}
		parsed, err := url.Parse(baseURL)
		if err != nil {
			return fmt.Errorf("invalid base URL: %w", err)
		}
		if parsed.Scheme == "" || parsed.Host == "" {
			return errors.New("invalid base URL")
		}
		c.baseURL = strings.TrimRight(baseURL, "/")
		return nil
	}
}

// WithHTTPClient uses a custom HTTP client.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) error {
		if httpClient == nil {
			return errors.New("http client is required")
		}
		c.httpClient = httpClient
		return nil
	}
}

// SendOTPRequest contains the payload sent to `/sms/package`.
type SendOTPRequest struct {
	Header      string `json:"header"`
	PhoneNumber string `json:"phoneNumber"`
	Message     string `json:"message"`
	ScriptID    int64  `json:"scriptId,omitempty"`
	UsePackage  bool   `json:"usePackage"`
}

// SendOTP sends one SMS/OTP message through Wenova.
func (c *Client) SendOTP(ctx context.Context, req SendOTPRequest) (map[string]any, error) {
	if c == nil {
		return nil, errors.New("client is required")
	}
	if err := validateSendOTPRequest(req); err != nil {
		return nil, err
	}

	body := map[string]any{
		"header":      strings.TrimSpace(req.Header),
		"phoneNumber": req.PhoneNumber,
		"message":     req.Message,
		"usePackage":  req.UsePackage,
		"token":       c.apiKey,
	}
	if req.ScriptID > 0 {
		body["scriptId"] = req.ScriptID
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/sms/package",
		bytes.NewReader(payload),
	)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	decoded, decodeErr := decodeResponse(respBody)
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			Message:    extractAPIError(decoded, respBody, "failed to send OTP"),
		}
	}
	if decodeErr != nil {
		return nil, decodeErr
	}

	return decoded, nil
}

func validateSendOTPRequest(req SendOTPRequest) error {
	req.Header = strings.TrimSpace(req.Header)
	req.PhoneNumber = strings.TrimSpace(req.PhoneNumber)
	req.Message = strings.TrimSpace(req.Message)

	switch {
	case req.Header == "":
		return errors.New("header is required")
	case req.PhoneNumber == "":
		return errors.New("phoneNumber is required")
	case !phoneNumberPattern.MatchString(req.PhoneNumber):
		return errors.New("phoneNumber must be 10 digits starting with 20")
	case req.Message == "":
		return errors.New("message is required")
	case req.ScriptID < 0:
		return errors.New("scriptId must be greater than or equal to 0")
	default:
		return nil
	}
}

func decodeResponse(body []byte) (map[string]any, error) {
	if len(bytes.TrimSpace(body)) == 0 {
		return map[string]any{}, nil
	}

	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return decoded, nil
}

func extractAPIError(data map[string]any, raw []byte, fallback string) string {
	if msg := firstString(data["message"], data["error"]); msg != "" {
		return msg
	}

	for _, key := range []string{"message", "error"} {
		if nested, ok := data[key].(map[string]any); ok {
			if msg := firstString(nested["message"], nested["error"]); msg != "" {
				return msg
			}
			if encoded, err := json.Marshal(nested); err == nil {
				return string(encoded)
			}
		}
	}

	raw = bytes.TrimSpace(raw)
	if len(raw) > 0 {
		return string(raw)
	}

	return fallback
}

func firstString(values ...any) string {
	for _, value := range values {
		if s, ok := value.(string); ok && strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}
