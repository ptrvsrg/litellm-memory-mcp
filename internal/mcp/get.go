package mcpserver

import (
	"context"
	"errors"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ptrvsrg/litellm-memory-mcp/internal/keynorm"
	"github.com/ptrvsrg/litellm-memory-mcp/internal/litellm"
)

func (s *ToolService) handleGet(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args getArgs

	if err := decodeArguments(request, &args); err != nil {
		return errorResult(err)
	}

	key, err := keynorm.NormalizeFullKey(args.Key, s.namespace)
	if err != nil {
		return errorResult(err)
	}

	response, err := s.client.Get(ctx, key)
	if err != nil {
		if isNotFoundError(err) {
			return textResult("Memory key not found", false)
		}

		return errorResult(err)
	}

	return jsonResult(map[string]any{
		"key":    key,
		"memory": response,
	})
}

func isNotFoundError(err error) bool {
	var apiErr *litellm.APIError
	if !errors.As(err, &apiErr) {
		return false
	}

	return apiErr.StatusCode == http.StatusNotFound
}
