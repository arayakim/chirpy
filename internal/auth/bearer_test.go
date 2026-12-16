package auth

import (
	"net/http"
	"testing"
)

func TestGetBearerToken(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer test-token")

	token, err := GetBearerToken(headers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if token != "test-token" {
		t.Errorf("expected test-token, got %s", token)
	}
}

func TestGetBearerTokenMissing(t *testing.T) {
	headers := http.Header{}

	_, err := GetBearerToken(headers)
	if err == nil {
		t.Fatal("expected an error for missing authorization header")
	}
}

func TestGetBearerTokenInvalid(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Basic test-token")

	_, err := GetBearerToken(headers)
	if err == nil {
		t.Fatal("expected an error for invalid authorization header")
	}
}
