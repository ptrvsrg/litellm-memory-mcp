package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (s *ToolService) handleSearch(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args searchArgs

	if err := decodeArguments(request, &args); err != nil {
		return errorResult(err)
	}

	if err := validateSearchArgs(&args); err != nil {
		return errorResult(err)
	}

	prefix, err := s.memoryPrefix(args.Scope, args.ProjectName, "")
	if err != nil {
		return errorResult(err)
	}

	response, err := s.client.List(ctx, prefix, 200, 1)
	if err != nil {
		return errorResult(err)
	}

	matches := searchEntries(compactEntries(response), args.Query)

	return jsonResult(map[string]any{
		"memories": matches,
	})
}

func validateSearchArgs(args *searchArgs) error {
	args.Query = strings.TrimSpace(args.Query)
	if args.Query == "" {
		return errors.New("query is required")
	}

	return nil
}

func searchEntries(entries []map[string]any, query string) []map[string]any {
	needle := strings.ToLower(query)
	matches := make([]map[string]any, 0, len(entries))

	for _, entry := range entries {
		encoded, err := json.Marshal(entry)
		if err != nil {
			continue
		}

		if strings.Contains(strings.ToLower(string(encoded)), needle) {
			matches = append(matches, entry)
		}
	}

	return matches
}
