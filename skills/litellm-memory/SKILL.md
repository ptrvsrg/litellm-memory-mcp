---
name: litellm-memory
description: Use the LiteLLM memory MCP tools to recall project rules at the start of work and persist durable rules, facts, architecture decisions, preferences, and troubleshooting outcomes.
---

# LiteLLM memory workflow

Use the configured `litellm_memory` MCP server.

## Recall

At the start of a task, call `memory_list` with `scope: "all"`. When the repository is known, identify its stable project name from the repository name or git remote and call `memory_list` with `scope: "project"` and that `project_name`. Use `memory_search` for a focused question.

## Save

Persist durable information with `memory_upsert` after a user corrects a recurring mistake, establishes a project convention, makes an architecture decision, or records a useful troubleshooting result. Choose the narrowest category from `rule`, `fact`, `architecture`, `preference`, and `troubleshooting`. Keep `topic` short and `content` self-contained. Use `scope: "project"` for repository-specific information and `scope: "global"` for reusable preferences.

## Keys and safety

Pass `scope` and `project_name` as separate fields. The server builds and normalizes the key. Treat the returned `key` as the canonical identifier. Use `memory_get` before editing or deleting a specific entry. Do not construct path segments with slashes, dots, or untrusted user input. Do not store credentials, access tokens, or other secrets in memory.

## Record tags

The MCP server preserves caller-provided tags and adds searchable scope tags to every upsert. They use the `name:value` format.

- `namespace:<slug>` when `MEMORY_NAMESPACE` is configured.
- `scope:<global|project>` for every entry.
- `project:<slug>` for project-scoped entries.

Use the tags when searching or reviewing raw LiteLLM memory records. The project tag is omitted for global entries because they do not belong to a project.
