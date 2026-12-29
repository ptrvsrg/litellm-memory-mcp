package mcpserver

import "strings"

func compactEntries(response any) []map[string]any {
	rawEntries := rawEntries(response)
	entries := make([]map[string]any, 0, len(rawEntries))

	for _, rawEntry := range rawEntries {
		item, ok := rawEntry.(map[string]any)
		if !ok {
			continue
		}

		entries = append(entries, compactEntry(item))
	}

	return entries
}

func rawEntries(response any) []any {
	switch value := response.(type) {
	case []any:
		return value
	case map[string]any:
		return nestedEntries(value)
	default:
		return nil
	}
}

func nestedEntries(response map[string]any) []any {
	for _, key := range []string{"data", "memories", "items", "results"} {
		entries, ok := response[key].([]any)
		if ok {
			return entries
		}
	}

	return []any{response}
}

func compactEntry(item map[string]any) map[string]any {
	entry := make(map[string]any)

	copyField(item, entry, "key")
	copyField(item, entry, "content")
	copyField(item, entry, "tags")
	copyMetadataTags(item, entry)

	if _, ok := entry["key"]; !ok {
		copyField(item, entry, "memory_key", "key")
	}

	if key, ok := entry["key"].(string); ok {
		entry["category"] = categoryFromKey(key)
	}

	if _, ok := entry["content"]; !ok {
		copyField(item, entry, "value", "content")
	}

	return entry
}

func copyMetadataTags(source, destination map[string]any) {
	if _, ok := destination["tags"]; ok {
		return
	}

	metadata, ok := source["metadata"].(map[string]any)
	if !ok {
		return
	}

	copyField(metadata, destination, "tags")
}

func copyField(source, destination map[string]any, sourceKey string, destinationKey ...string) {
	value, ok := source[sourceKey]
	if !ok {
		return
	}

	key := sourceKey
	if len(destinationKey) > 0 {
		key = destinationKey[0]
	}

	destination[key] = value
}

func categoryFromKey(key string) string {
	parts := strings.Split(key, ":")
	if len(parts) < 3 {
		return ""
	}

	return parts[len(parts)-2]
}
