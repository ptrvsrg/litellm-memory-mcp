package mcpserver

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ptrvsrg/litellm-memory-mcp/internal/config"
	"github.com/ptrvsrg/litellm-memory-mcp/internal/litellm"
)

func TestMemoryUpsertUsesCurrentLiteLLMAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPut {
			t.Errorf("method = %s, want PUT", request.Method)
		}

		if request.URL.Path != "/v1/memory/team-core:project:billing-service:fact:test-entry" {
			t.Errorf("path = %s", request.URL.Path)
		}

		var payload struct {
			Value    string `json:"value"`
			Metadata struct {
				Tags []string `json:"tags"`
			} `json:"metadata"`
		}
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Errorf("decode request body: %v", err)
			writer.WriteHeader(http.StatusBadRequest)
			return
		}

		if payload.Value != "Тестовая запись" {
			t.Errorf("value = %q, want %q", payload.Value, "Тестовая запись")
		}

		wantTags := []string{
			"test",
			"namespace:team-core",
			"scope:project",
			"project:billing-service",
		}
		if len(payload.Metadata.Tags) != len(wantTags) {
			t.Errorf("metadata.tags = %#v, want %#v", payload.Metadata.Tags, wantTags)
			writer.WriteHeader(http.StatusBadRequest)
			return
		}
		for index, want := range wantTags {
			if payload.Metadata.Tags[index] != want {
				t.Errorf("metadata.tags[%d] = %q, want %q", index, payload.Metadata.Tags[index], want)
			}
		}

		writer.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(writer, `{"value":"Тестовая запись","metadata":{"tags":["test","namespace:team-core","scope:project","project:billing-service"]}}`)
	}))
	defer server.Close()

	client := litellm.NewClient(config.Config{
		LiteLLMBaseURL: server.URL,
		LiteLLMAPIKey:  "test-key",
		HTTPTimeout:    time.Second,
	})
	service := NewService(client, "team-core")

	result, err := service.handleUpsert(context.Background(), &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{
			Arguments: json.RawMessage(`{
                "scope": "project",
                "project_name": "Billing Service",
                "category": "fact",
                "topic": "test-entry",
                "content": "Тестовая запись",
                "tags": ["test"]
            }`),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.IsError {
		t.Fatalf("tool error: %v", result.Content)
	}

	var output struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal([]byte(result.Content[0].(*mcp.TextContent).Text), &output); err != nil {
		t.Fatalf("decode tool result: %v", err)
	}

	if output.Key != "team-core:project:billing-service:fact:test-entry" {
		t.Fatalf("key = %q, want %q", output.Key, "team-core:project:billing-service:fact:test-entry")
	}
}
