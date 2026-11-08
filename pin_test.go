package plex

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAuthService_CreatePIN_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST method, got %s", r.Method)
		}
		if r.URL.Query().Get("strong") != "true" {
			t.Errorf("expected strong=true query parameter, got %s", r.URL.Query().Get("strong"))
		}
		if r.Header.Get("Accept") != "application/json" {
			t.Errorf("expected Accept application/json, got %s", r.Header.Get("Accept"))
		}
		if r.Header.Get("X-Plex-Product") != "test-product" {
			t.Errorf("expected X-Plex-Product test-product, got %s", r.Header.Get("X-Plex-Product"))
		}
		if r.Header.Get("X-Plex-Client-Identifier") != "test-client-id" {
			t.Errorf("expected X-Plex-Client-Identifier test-client-id, got %s", r.Header.Get("X-Plex-Client-Identifier"))
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{
			"id": 98765432,
			"code": "k7x9",
			"product": "test-product",
			"trusted": false,
			"clientIdentifier": "test-client-id",
			"expiresIn": 900,
			"createdAt": "2026-11-08T18:00:00Z",
			"expiresAt": "2026-11-08T18:15:00Z",
			"authToken": null
		}`))
	}))
	defer ts.Close()

	client := NewClient("", "",
		WithPinsURL(ts.URL),
		WithProduct("test-product"),
		WithClientIdentifier("test-client-id"),
		WithHTTPClient(ts.Client()),
	)

	pin, err := client.Auth.CreatePIN(context.Background())
	if err != nil {
		t.Fatalf("unexpected error creating pin: %v", err)
	}

	if pin.ID != 98765432 {
		t.Errorf("expected pin ID 98765432, got %d", pin.ID)
	}
	if pin.Code != "k7x9" {
		t.Errorf("expected pin code k7x9, got %s", pin.Code)
	}
	if pin.IsClaimed() {
		t.Errorf("expected pin to not be claimed yet")
	}
	expectedAuthURL := "https://app.plex.tv/auth#?clientID=test-client-id&code=k7x9"
	if pin.AuthURL() != expectedAuthURL {
		t.Errorf("expected AuthURL %s, got %s", expectedAuthURL, pin.AuthURL())
	}
}

func TestAuthService_CreatePIN_Errors(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer ts.Close()

	client := NewClient("", "",
		WithPinsURL(ts.URL),
		WithHTTPClient(ts.Client()),
	)

	_, err := client.Auth.CreatePIN(context.Background())
	if err == nil {
		t.Fatal("expected error on 400 Bad Request, got nil")
	}
	if !errors.Is(err, ErrBadRequest) {
		t.Errorf("expected error wrapping ErrBadRequest, got %v", err)
	}
}

func TestAuthService_CheckPIN_Unclaimed(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/98765432" {
			t.Errorf("expected path /98765432, got %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"id": 98765432,
			"code": "k7x9",
			"product": "dango",
			"trusted": false,
			"clientIdentifier": "test-client-id",
			"expiresIn": 850,
			"createdAt": "2026-11-08T18:00:00Z",
			"expiresAt": "2026-11-08T18:15:00Z",
			"authToken": null
		}`))
	}))
	defer ts.Close()

	client := NewClient("", "",
		WithPinsURL(ts.URL),
		WithHTTPClient(ts.Client()),
	)

	pin, err := client.Auth.CheckPIN(context.Background(), 98765432)
	if err != nil {
		t.Fatalf("unexpected error checking pin: %v", err)
	}

	if pin.IsClaimed() {
		t.Errorf("expected pin to not be claimed")
	}
	if pin.AuthToken != "" {
		t.Errorf("expected empty authToken, got %s", pin.AuthToken)
	}
}

func TestAuthService_CheckPIN_Claimed(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"id": 98765432,
			"code": "k7x9",
			"product": "dango",
			"trusted": false,
			"clientIdentifier": "test-client-id",
			"expiresIn": 800,
			"createdAt": "2026-11-08T18:00:00Z",
			"expiresAt": "2026-11-08T18:15:00Z",
			"authToken": "valid-plex-user-token-xyz"
		}`))
	}))
	defer ts.Close()

	client := NewClient("", "",
		WithPinsURL(ts.URL),
		WithHTTPClient(ts.Client()),
	)

	pin, err := client.Auth.CheckPIN(context.Background(), 98765432)
	if err != nil {
		t.Fatalf("unexpected error checking pin: %v", err)
	}

	if !pin.IsClaimed() {
		t.Errorf("expected pin to be claimed")
	}
	if pin.AuthToken != "valid-plex-user-token-xyz" {
		t.Errorf("expected valid-plex-user-token-xyz, got %s", pin.AuthToken)
	}
}

func TestAuthService_CheckPIN_NotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	client := NewClient("", "",
		WithPinsURL(ts.URL),
		WithHTTPClient(ts.Client()),
	)

	_, err := client.Auth.CheckPIN(context.Background(), 99999999)
	if err == nil {
		t.Fatal("expected error for 404, got nil")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected error wrapping ErrNotFound, got %v", err)
	}
}

func TestAuthService_CheckPIN_InvalidID(t *testing.T) {
	client := NewClient("", "")
	_, err := client.Auth.CheckPIN(context.Background(), 0)
	if err == nil {
		t.Fatal("expected error for pinID <= 0, got nil")
	}
	if !errors.Is(err, ErrBadRequest) {
		t.Errorf("expected ErrBadRequest, got %v", err)
	}
}

func TestPIN_Helpers(t *testing.T) {
	p := &PIN{
		ID:               123,
		Code:             "code123",
		ClientIdentifier: "client-abc",
		AuthToken:        "",
		ExpiresAt:        time.Now().Add(-10 * time.Minute),
	}

	if p.IsClaimed() {
		t.Errorf("expected unclaimed")
	}
	if !p.IsExpired() {
		t.Errorf("expected expired")
	}

	p.AuthToken = "tok"
	if !p.IsClaimed() {
		t.Errorf("expected claimed")
	}

	expected := fmt.Sprintf("https://app.plex.tv/auth#?clientID=%s&code=%s", "client-abc", "code123")
	if p.AuthURL() != expected {
		t.Errorf("expected %s, got %s", expected, p.AuthURL())
	}
}
