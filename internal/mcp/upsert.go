package mcpserver

import (
	"context"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ptrvsrg/litellm-memory-mcp/internal/keynorm"
	"github.com/ptrvsrg/litellm-memory-mcp/pkg/memory"
)

func (s *ToolService) handleUpsert(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args upsertArgs

	if err := decodeArguments(request, &args); err != nil {
		return errorResult(err)
	}

	if err := validateUpsertArgs(&args); err != nil {
		return errorResult(err)
	}

	key, err := keynorm.BuildKey(
		s.namespace,
		args.Scope,
		args.ProjectName,
		args.Category,
		args.Topic,
	)
	if err != nil {
		return errorResult(err)
	}

	response, err := s.client.Upsert(ctx, key, args.Content, args.Tags)
	if err != nil {
		return errorResult(err)
	}

	return jsonResult(map[string]any{
		"key":    key,
		"memory": response,
	})
}

func validateUpsertArgs(args *upsertArgs) error {
	args.Scope = strings.ToLower(strings.TrimSpace(args.Scope))
	if args.Scope == "" {
		return errors.New("scope is required")
	}

	if strings.TrimSpace(args.Topic) == "" {
		return errors.New("topic is required")
	}

	if strings.TrimSpace(args.Content) == "" {
		return errors.New("content is required")
	}

	if args.Category == "" {
		args.Category = memory.DefaultCategory
	}

	args.Category = strings.ToLower(strings.TrimSpace(args.Category))
	if !memory.ValidCategory(args.Category) {
		return errors.New("category must be rule, fact, architecture, preference, or troubleshooting")
	}

	if args.Scope == "global" && strings.TrimSpace(args.ProjectName) != "" {
		return errors.New("project_name must be omitted for global scope")
	}

	return nil
}
