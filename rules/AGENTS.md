# LiteLLM memory

When the `litellm_memory` MCP server is available, check memory at the start of a task with `memory_list` or `memory_search`.

When the user establishes a durable project rule, corrects a recurring mistake, or makes an architecture decision, save it with `memory_upsert`.

Use project scope for repository-specific information and global scope for reusable preferences. Keep secrets out of memory. Follow `skills/litellm-memory/SKILL.md` for the detailed procedure.
