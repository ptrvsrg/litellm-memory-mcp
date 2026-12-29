package mcpserver

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (s *ToolService) handleList(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args listArgs

	if err := decodeArguments(request, &args); err != nil {
		return errorResult(err)
	}

	applyListDefaults(&args)

	if err := validateListArgs(&args); err != nil {
		return errorResult(err)
	}

	prefix, err := s.memoryPrefix(args.Scope, args.ProjectName, args.Category)
	if err != nil {
		return errorResult(err)
	}

	response, err := s.client.List(ctx, prefix, args.Limit, args.Page)
	if err != nil {
		return errorResult(err)
	}

	return jsonResult(map[string]any{
		"memories": compactEntries(response),
	})
}

func applyListDefaults(args *listArgs) {
	if args.Limit == 0 {
		args.Limit = 50
	}

	if args.Page == 0 {
		args.Page = 1
	}
}

func validateListArgs(args *listArgs) error {
	if args.Limit < 1 || args.Limit > 200 {
		return errors.New("limit must be between 1 and 200")
	}

	if args.Page < 1 {
		return errors.New("page must be at least 1")
	}

	return nil
}
