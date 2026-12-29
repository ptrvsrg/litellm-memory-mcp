package mcpserver

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ptrvsrg/litellm-memory-mcp/internal/litellm"
)

func decodeArguments[T any](request *mcp.CallToolRequest, output *T) error {
	if request == nil || request.Params == nil {
		return errors.New("missing tool arguments")
	}

	arguments := request.Params.Arguments
	if len(arguments) == 0 {
		arguments = []byte("{}")
	}

	if err := json.Unmarshal(arguments, output); err != nil {
		return fmt.Errorf("invalid tool arguments: %w", err)
	}

	return nil
}

func textResult(value string, isError bool) (*mcp.CallToolResult, error) {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: value}},
		IsError: isError,
	}, nil
}

func jsonResult(value any) (*mcp.CallToolResult, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return textResult(fmt.Sprintf("encode result: %v", err), true)
	}

	return textResult(string(encoded), false)
}

func errorResult(err error) (*mcp.CallToolResult, error) {
	statusCode := 0
	message := err.Error()

	var apiErr *litellm.APIError
	if errors.As(err, &apiErr) {
		statusCode = apiErr.StatusCode
		message = apiErr.Message
	}

	return jsonErrorResult(map[string]any{
		"error":       message,
		"status_code": statusCode,
	})
}

func jsonErrorResult(value any) (*mcp.CallToolResult, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return textResult(err.Error(), true)
	}

	return textResult(string(encoded), true)
}
