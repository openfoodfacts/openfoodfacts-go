package openfoodfacts

import (
	"net/http"
	"strings"
	"testing"
)

func TestNewClientRequiresAppName(t *testing.T) {
	if _, err := NewClient("world", "", "", " \t"); err == nil {
		t.Fatal("NewClient() error = nil, want an error for an empty app name")
	}
}

func TestClient_ProductSendsAppNameAsUserAgent(t *testing.T) {
	const appName = "CoolFoodApp"
	api, err := NewClient("world", "", "", appName)
	if err != nil {
		t.Fatal(err)
	}

	var gotUserAgent string
	api.client = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		gotUserAgent = request.Header.Get("User-Agent")
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       testReadCloser{strings.NewReader(`{"status":0}`)},
		}, nil
	})}

	if _, err := api.Product("5201051001076"); err != ErrNoProduct {
		t.Fatalf("Product() error = %v, want %v", err, ErrNoProduct)
	}
	if gotUserAgent != appName {
		t.Errorf("request User-Agent = %q, want %q", gotUserAgent, appName)
	}
}

func TestClient_UserAgentRejectsEmptyValue(t *testing.T) {
	const appName = "CoolFoodApp"
	api, err := NewClient("world", "", "", appName)
	if err != nil {
		t.Fatal(err)
	}

	if err := api.UserAgent(" \t"); err == nil {
		t.Fatal("UserAgent() error = nil, want an error for an empty value")
	}
	if got := api.newRequest("GET", "/api/v0/product/%s.json", "5201051001076").Header.Get("User-Agent"); got != appName {
		t.Errorf("request User-Agent = %q, want %q", got, appName)
	}
}

func TestClient_UserAgentCanBeCustomized(t *testing.T) {
	api, err := NewClient("world", "", "", "CoolFoodApp")
	if err != nil {
		t.Fatal(err)
	}

	const customUserAgent = "CoolFoodApp - Android - Version 1.0 - https://coolfoodapp.com"
	if err := api.UserAgent(customUserAgent); err != nil {
		t.Fatal(err)
	}
	if got := api.newRequest("GET", "/api/v0/product/%s.json", "5201051001076").Header.Get("User-Agent"); got != customUserAgent {
		t.Errorf("request User-Agent = %q, want %q", got, customUserAgent)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

type testReadCloser struct {
	*strings.Reader
}

func (testReadCloser) Close() error { return nil }
