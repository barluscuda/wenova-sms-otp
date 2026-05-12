package wenovasmsotp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendOTPWithToken(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/sms/package" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Fatalf("unexpected content-type: %s", got)
		}

		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request body: %v", err)
		}

		if body["token"] != "abc123" {
			t.Fatalf("unexpected token: %#v", body["token"])
		}
		if _, exists := body["scriptId"]; exists {
			t.Fatalf("scriptId should not be present when omitted")
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"id":      99,
		})
	}))
	defer server.Close()

	client, err := NewClient(" abc123 ", WithHTTPClient(server.Client()), WithBaseURL(server.URL+"/"))
	if err != nil {
		t.Fatalf("NewClient returned error: %v", err)
	}

	resp, err := client.SendOTP(context.Background(), SendOTPRequest{
		Header:      "WNV-OTP",
		PhoneNumber: "2012345678",
		Message:     "Your OTP is 123456",
		UsePackage:  true,
	})
	if err != nil {
		t.Fatalf("Client.SendOTP returned error: %v", err)
	}

	if resp["success"] != true {
		t.Fatalf("unexpected success value: %#v", resp["success"])
	}
}

func TestSendOTPWithScriptIDError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{
				"message": "invalid script",
			},
		})
	}))
	defer server.Close()

	client, err := NewClient("abc123", WithHTTPClient(server.Client()), WithBaseURL(server.URL))
	if err != nil {
		t.Fatalf("NewClient returned error: %v", err)
	}

	_, err = client.SendOTP(context.Background(), SendOTPRequest{
		Header:      "WNV-OTP",
		PhoneNumber: "2012345678",
		Message:     "Your OTP is 123456",
		ScriptID:    12,
		UsePackage:  true,
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %T", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("unexpected status code: %d", apiErr.StatusCode)
	}
	if !strings.Contains(err.Error(), "invalid script") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewClientRequiresAPIKey(t *testing.T) {
	t.Parallel()

	_, err := NewClient("   ")
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
	if !strings.Contains(err.Error(), "api key is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSendOTPValidatesPhoneNumber(t *testing.T) {
	t.Parallel()

	client, err := NewClient("abc123")
	if err != nil {
		t.Fatalf("NewClient returned error: %v", err)
	}

	_, err = client.SendOTP(context.Background(), SendOTPRequest{
		Header:      "WNV-OTP",
		PhoneNumber: "123",
		Message:     "hello",
		UsePackage:  true,
	})
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
	if !strings.Contains(err.Error(), "phoneNumber must be 10 digits starting with 20") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestWithBaseURLRejectsInvalidValue(t *testing.T) {
	t.Parallel()

	_, err := NewClient("abc123", WithBaseURL("://bad-url"))
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
	if !strings.Contains(err.Error(), "invalid base URL") {
		t.Fatalf("unexpected error: %v", err)
	}
}
