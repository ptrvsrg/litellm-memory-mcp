package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ptrvsrg/litellm-memory-mcp/internal/keynorm"
)

func (s *ToolService) handleDelete(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args deleteArgs

	if err := decodeArguments(request, &args); err != nil {
		return errorResult(err)
	}

	key, err := keynorm.NormalizeFullKey(args.Key, s.namespace)
	if err != nil {
		return errorResult(err)
	}

	if err := s.client.Delete(ctx, key); err != nil {
		return errorResult(err)
	}

	return jsonResult(map[string]any{
		"key":     key,
		"deleted": true,
	})
}
