package mcpserver

import "testing"

func TestCompactEntries(t *testing.T) {
	response := map[string]any{
		"data": []any{
			map[string]any{
				"memory_key": "project:billing:rule:postgres",
				"value":      "Use migrations",
				"tags":       []any{"postgres"},
			},
		},
	}

	entries := compactEntries(response)
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(entries))
	}

	entry := entries[0]
	if entry["key"] != "project:billing:rule:postgres" {
		t.Fatalf("unexpected key %v", entry["key"])
	}

	if entry["content"] != "Use migrations" {
		t.Fatalf("unexpected content %v", entry["content"])
	}

	if entry["category"] != "rule" {
		t.Fatalf("unexpected category %v", entry["category"])
	}
}

func TestCompactEntriesReadsTagsFromMetadata(t *testing.T) {
	response := map[string]any{
		"data": []any{
			map[string]any{
				"memory_key": "team-core:project:billing:fact:postgres",
				"value":      "Use migrations",
				"metadata": map[string]any{
					"tags": []any{"namespace:team-core", "scope:project", "project:billing"},
				},
			},
		},
	}

	entries := compactEntries(response)
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(entries))
	}

	tags, ok := entries[0]["tags"].([]any)
	if !ok {
		t.Fatalf("tags = %#v, want []any", entries[0]["tags"])
	}

	if len(tags) != 3 || tags[2] != "project:billing" {
		t.Fatalf("unexpected tags %#v", tags)
	}
}

func TestSearchEntries(t *testing.T) {
	entries := []map[string]any{
		{"key": "global:rule:postgres", "content": "Use migrations"},
		{"key": "global:fact:go", "content": "Use table tests"},
	}

	matches := searchEntries(entries, "MIGRATIONS")
	if len(matches) != 1 {
		t.Fatalf("got %d matches, want 1", len(matches))
	}

	if matches[0]["key"] != "global:rule:postgres" {
		t.Fatalf("unexpected match %v", matches[0]["key"])
	}
}

func TestMemoryPrefix(t *testing.T) {
	service := NewService(nil, "team-core")

	prefix, err := service.memoryPrefix("project", "Billing Service", "Rules")
	if err != nil {
		t.Fatal(err)
	}

	if prefix != "team-core:project:billing-service:rules:" {
		t.Fatalf("unexpected prefix %q", prefix)
	}
}
