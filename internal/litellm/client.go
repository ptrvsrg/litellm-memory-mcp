package litellm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/ptrvsrg/litellm-memory-mcp/internal/config"
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

type APIError struct {
	StatusCode int
	Status     string
	Message    string
}

const maxResponseBodySize = 4 << 20

func (e *APIError) Error() string {
	return fmt.Sprintf("LiteLLM API %s: %s", e.Status, e.Message)
}

func NewClient(cfg config.Config) *Client {
	return &Client{
		baseURL: cfg.LiteLLMBaseURL,
		apiKey:  cfg.LiteLLMAPIKey,
		httpClient: &http.Client{
			Timeout: cfg.HTTPTimeout,
		},
	}
}

func (c *Client) request(ctx context.Context, method, path string, body any, out any) error {
	reader, err := encodeRequestBody(body)
	if err != nil {
		return err
	}

	req, err := c.newRequest(ctx, method, path, reader)
	if err != nil {
		return err
	}

	setRequestHeaders(req, c.apiKey, body != nil)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("call LiteLLM: %w", err)
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	data, err := readResponseBody(resp)
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return newAPIError(resp, data)
	}

	if err := decodeResponse(data, out); err != nil {
		return err
	}

	return nil
}

func encodeRequestBody(body any) (io.Reader, error) {
	if body == nil {
		return nil, nil
	}

	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode LiteLLM request: %w", err)
	}

	return bytes.NewReader(data), nil
}

func (c *Client) newRequest(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, fmt.Errorf("create LiteLLM request: %w", err)
	}

	return req, nil
}

func setRequestHeaders(req *http.Request, apiKey string, hasBody bool) {
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("X-API-Key", apiKey)
	req.Header.Set("Accept", "application/json")

	if hasBody {
		req.Header.Set("Content-Type", "application/json")
	}
}

func readResponseBody(resp *http.Response) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodySize))
	if err != nil {
		return nil, fmt.Errorf("read LiteLLM response: %w", err)
	}

	return data, nil
}

func newAPIError(resp *http.Response, data []byte) error {
	message := strings.TrimSpace(string(data))

	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err == nil {
		message = apiErrorMessage(payload, message)
	}

	if message == "" {
		message = resp.Status
	}

	return &APIError{
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Message:    message,
	}
}

func apiErrorMessage(payload map[string]any, fallback string) string {
	for _, key := range []string{"detail", "message", "error"} {
		value, ok := payload[key]
		if ok {
			return fmt.Sprint(value)
		}
	}

	return fallback
}

func decodeResponse(data []byte, output any) error {
	if output == nil || len(data) == 0 {
		return nil
	}

	if err := json.Unmarshal(data, output); err != nil {
		return fmt.Errorf("decode LiteLLM response: %w", err)
	}

	return nil
}

func (c *Client) Upsert(ctx context.Context, key, content string, tags []string) (map[string]any, error) {
	var out map[string]any

	err := c.request(
		ctx,
		http.MethodPut,
		"/v1/memory/"+url.PathEscape(key),
		map[string]any{
			"value": content,
			"metadata": map[string]any{
				"tags": tags,
			},
		},
		&out,
	)
	if err != nil {
		return nil, err
	}

	return out, nil
}

func (c *Client) Get(ctx context.Context, key string) (map[string]any, error) {
	var out map[string]any

	err := c.request(ctx, http.MethodGet, "/v1/memory/"+url.PathEscape(key), nil, &out)
	if err != nil {
		return nil, err
	}

	return out, nil
}

func (c *Client) List(ctx context.Context, prefix string, limit, page int) (any, error) {
	query := url.Values{"limit": {fmt.Sprint(limit)}, "page": {fmt.Sprint(page)}}

	if prefix != "" {
		query.Set("key_prefix", prefix)
	}

	var out any

	err := c.request(ctx, http.MethodGet, "/v1/memory?"+query.Encode(), nil, &out)
	if err != nil {
		return nil, err
	}

	return out, nil
}

func (c *Client) Delete(ctx context.Context, key string) error {
	err := c.request(ctx, http.MethodDelete, "/v1/memory/"+url.PathEscape(key), nil, nil)
	if err != nil {
		return err
	}

	return nil
}
