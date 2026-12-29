// Package memory contains the small set of memory-domain types shared by the
// MCP adapter and integrations.
package memory

const DefaultCategory = "fact"

var Categories = [...]string{"rule", "fact", "architecture", "preference", "troubleshooting"}

func ValidCategory(value string) bool {
	for _, category := range Categories {
		if value == category {
			return true
		}
	}
	return false
}

type Entry struct {
	Key      string   `json:"key"`
	Category string   `json:"category,omitempty"`
	Content  string   `json:"content,omitempty"`
	Tags     []string `json:"tags,omitempty"`
}
