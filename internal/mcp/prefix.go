package mcpserver

import (
	"errors"
	"strings"

	"github.com/ptrvsrg/litellm-memory-mcp/internal/keynorm"
)

func (s *ToolService) memoryPrefix(scope, project, category string) (string, error) {
	scope = strings.ToLower(strings.TrimSpace(scope))
	if scope == "" {
		scope = "all"
	}

	if !isValidScope(scope) {
		return "", errors.New("scope must be global, project, or all")
	}

	switch scope {
	case "global":
		return s.globalPrefix(project, category)
	case "project":
		return s.projectPrefix(project, category)
	default:
		return s.allPrefix(project, category)
	}
}

func isValidScope(scope string) bool {
	return scope == "global" || scope == "project" || scope == "all"
}

func (s *ToolService) globalPrefix(project, category string) (string, error) {
	if project != "" {
		return "", errors.New("project_name is only valid with project scope")
	}

	if category == "" {
		return s.withNamespace("global:"), nil
	}

	categorySlug, err := keynorm.NormalizeSegment(category, "category", true)
	if err != nil {
		return "", err
	}

	return s.withNamespace("global:" + categorySlug + ":"), nil
}

func (s *ToolService) projectPrefix(project, category string) (string, error) {
	projectSlug, err := keynorm.NormalizeSegment(project, "project_name", true)
	if err != nil {
		return "", err
	}

	prefix := "project:" + projectSlug + ":"
	if category == "" {
		return s.withNamespace(prefix), nil
	}

	categorySlug, err := keynorm.NormalizeSegment(category, "category", true)
	if err != nil {
		return "", err
	}

	return s.withNamespace(prefix + categorySlug + ":"), nil
}

func (s *ToolService) allPrefix(project, category string) (string, error) {
	if project != "" {
		return "", errors.New("project_name requires project scope")
	}

	if category != "" {
		return "", errors.New("category requires global or project scope")
	}

	return s.withNamespace(""), nil
}

func (s *ToolService) withNamespace(prefix string) string {
	if s.namespace == "" {
		return prefix
	}

	if prefix == "" {
		return s.namespace + ":"
	}

	return s.namespace + ":" + prefix
}
