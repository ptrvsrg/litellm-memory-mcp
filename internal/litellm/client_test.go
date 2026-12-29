package litellm

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestUpsertUsesNormalizedKeyPathAndAuthHeaders(t *testing.T) {
	client := newTestClient(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodPut {
			t.Errorf("method = %s, want PUT", request.Method)
		}

		if request.URL.Path != "/v1/memory/project:billing:rule:postgres" {
			t.Errorf("path = %s", request.URL.Path)
		}

		if request.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("unexpected Authorization header")
		}

		if request.Header.Get("X-API-Key") != "test-key" {
			t.Errorf("unexpected X-API-Key header")
		}

		var payload struct {
			Value    string `json:"value"`
			Metadata struct {
				Tags []string `json:"tags"`
			} `json:"metadata"`
		}
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request body: %v", err)
		}

		if payload.Value != "Use migrations" {
			t.Errorf("value = %q, want %q", payload.Value, "Use migrations")
		}

		if len(payload.Metadata.Tags) != 1 || payload.Metadata.Tags[0] != "postgres" {
			t.Errorf("metadata.tags = %#v, want [postgres]", payload.Metadata.Tags)
		}

		return response(http.StatusOK, `{"ok":true}`), nil
	})

	response, err := client.Upsert(context.Background(), "project:billing:rule:postgres", "Use migrations", []string{"postgres"})
	if err != nil {
		t.Fatal(err)
	}

	if response["ok"] != true {
		t.Fatalf("unexpected response %v", response)
	}
}

func TestRequestTranslatesHTTPError(t *testing.T) {
	client := newTestClient(func(*http.Request) (*http.Response, error) {
		return response(http.StatusTooManyRequests, `{"detail":"rate limited"}`), nil
	})

	_, err := client.Get(context.Background(), "global:fact:topic")
	if err == nil {
		t.Fatal("expected API error")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error type = %T, want *APIError", err)
	}

	if apiErr.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status code = %d", apiErr.StatusCode)
	}

	if !strings.Contains(apiErr.Message, "rate limited") {
		t.Fatalf("message = %q", apiErr.Message)
	}
}

func newTestClient(roundTrip roundTripFunc) *Client {
	return &Client{
		baseURL: "http://litellm.test",
		apiKey:  "test-key",
		httpClient: &http.Client{
			Transport: roundTrip,
			Timeout:   time.Second,
		},
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func response(statusCode int, body string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Status:     http.StatusText(statusCode),
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}
