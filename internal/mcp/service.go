package mcpserver

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ptrvsrg/litellm-memory-mcp/internal/litellm"
)

type ToolService struct {
	client    *litellm.LiteLLMClient
	namespace string
}

func NewService(client *litellm.LiteLLMClient, namespace string) *ToolService {
	return &ToolService{
		client:    client,
		namespace: namespace,
	}
}

type upsertArgs struct {
	Scope       string   `json:"scope"`
	ProjectName string   `json:"project_name,omitempty"`
	Category    string   `json:"category,omitempty"`
	Topic       string   `json:"topic"`
	Content     string   `json:"content"`
	Tags        []string `json:"tags,omitempty"`
}

type getArgs struct {
	Key string `json:"key"`
}

type listArgs struct {
	Scope       string `json:"scope,omitempty"`
	ProjectName string `json:"project_name,omitempty"`
	Category    string `json:"category,omitempty"`
	Limit       int    `json:"limit,omitempty"`
	Page        int    `json:"page,omitempty"`
}

type searchArgs struct {
	Query       string `json:"query"`
	Scope       string `json:"scope,omitempty"`
	ProjectName string `json:"project_name,omitempty"`
}

type deleteArgs struct {
	Key string `json:"key"`
}

func (s *ToolService) Register(server *mcp.Server) {
	s.registerUpsert(server)

	s.registerGet(server)

	s.registerList(server)

	s.registerSearch(server)

	s.registerDelete(server)
}

func (s *ToolService) registerUpsert(server *mcp.Server) {
	server.AddTool(&mcp.Tool{
		Name:        "memory_upsert",
		Description: "Create or update a normalized LiteLLM memory entry.",
		InputSchema: objectSchema(map[string]any{
			"scope":        stringProperty("Memory scope.", "global", "project"),
			"project_name": stringProperty("Project or repository name. Required for project scope."),
			"category": map[string]any{
				"type":        "string",
				"description": "Entry category.",
				"enum":        []string{"rule", "fact", "architecture", "preference", "troubleshooting"},
				"default":     "fact",
			},
			"topic":   stringProperty("Short topic identifier."),
			"content": stringProperty("Self-contained memory text."),
			"tags": map[string]any{
				"type":        "array",
				"items":       map[string]any{"type": "string"},
				"description": "Optional search tags.",
			},
		}, "scope", "topic", "content"),
	}, s.handleUpsert)
}

func (s *ToolService) registerGet(server *mcp.Server) {
	server.AddTool(&mcp.Tool{
		Name:        "memory_get",
		Description: "Read one exact normalized LiteLLM memory entry.",
		InputSchema: objectSchema(map[string]any{
			"key": stringProperty("Full global or project memory key."),
		}, "key"),
	}, s.handleGet)
}

func (s *ToolService) registerList(server *mcp.Server) {
	server.AddTool(&mcp.Tool{
		Name:        "memory_list",
		Description: "List LiteLLM memories filtered by scope, project, and category.",
		InputSchema: objectSchema(map[string]any{
			"scope": map[string]any{
				"type":        "string",
				"description": "Memory scope filter.",
				"enum":        []string{"global", "project", "all"},
				"default":     "all",
			},
			"project_name": stringProperty("Project name for project scope."),
			"category":     stringProperty("Optional category filter."),
			"limit": map[string]any{
				"type":    "integer",
				"minimum": 1,
				"maximum": 200,
				"default": 50,
			},
			"page": map[string]any{
				"type":    "integer",
				"minimum": 1,
				"default": 1,
			},
		}),
	}, s.handleList)
}

func (s *ToolService) registerSearch(server *mcp.Server) {
	server.AddTool(&mcp.Tool{
		Name:        "memory_search",
		Description: "Search memory keys, content, and tags within an optional scope.",
		InputSchema: objectSchema(map[string]any{
			"query": stringProperty("Search phrase."),
			"scope": map[string]any{
				"type":        "string",
				"description": "Memory scope filter.",
				"enum":        []string{"global", "project", "all"},
				"default":     "all",
			},
			"project_name": stringProperty("Limit search to a project."),
		}, "query"),
	}, s.handleSearch)
}

func (s *ToolService) registerDelete(server *mcp.Server) {
	server.AddTool(&mcp.Tool{
		Name:        "memory_delete",
		Description: "Delete one exact normalized LiteLLM memory entry.",
		InputSchema: objectSchema(map[string]any{
			"key": stringProperty("Full global or project memory key."),
		}, "key"),
	}, s.handleDelete)
}

func objectSchema(properties map[string]any, required ...string) map[string]any {
	return map[string]any{
		"type":                 "object",
		"properties":           properties,
		"required":             required,
		"additionalProperties": false,
	}
}

func stringProperty(description string, enum ...string) map[string]any {
	property := map[string]any{
		"type":        "string",
		"description": description,
	}

	if len(enum) > 0 {
		property["enum"] = enum
	}

	return property
}
