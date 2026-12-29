package keynorm

import (
	"fmt"
	"strings"
	"unicode"
)

const maxSegmentLength = 64
const maxKeyLength = 255

var transliteration = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e", 'ж': "zh", 'з': "z", 'и': "i", 'й': "j", 'к': "k", 'л': "l", 'м': "m", 'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u", 'ф': "f", 'х': "h", 'ц': "c", 'ч': "ch", 'ш': "sh", 'щ': "shh", 'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
}

func Slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))

	var b strings.Builder

	for _, r := range value {
		if replacement, ok := transliteration[r]; ok {
			b.WriteString(replacement)

			continue
		}

		if unicode.IsSpace(r) || r == '_' || r == '/' || r == '.' {
			b.WriteByte('-')

			continue
		}

		if isSlugCharacter(r) {
			b.WriteRune(r)
		}
	}

	result := strings.Trim(b.String(), "-")
	result = collapseSeparators(result)
	result = truncateSegment(result)

	return result
}

func isSlugCharacter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-'
}

func collapseSeparators(value string) string {
	for strings.Contains(value, "--") {
		value = strings.ReplaceAll(value, "--", "-")
	}

	return value
}

func truncateSegment(value string) string {
	if len(value) <= maxSegmentLength {
		return value
	}

	return strings.Trim(value[:maxSegmentLength], "-")
}

func NormalizeSegment(value, name string, required bool) (string, error) {
	if hasUnsafeCharacters(value) {
		return "", fmt.Errorf("%s contains path traversal or control characters", name)
	}

	result := Slugify(value)
	if required && result == "" {
		return "", fmt.Errorf("%s must contain letters or numbers after normalization", name)
	}

	if !required && strings.TrimSpace(value) != "" && result == "" {
		return "", fmt.Errorf("%s must contain letters or numbers after normalization", name)
	}

	return result, nil
}

func hasUnsafeCharacters(value string) bool {
	return strings.Contains(value, "..") || strings.IndexFunc(value, unicode.IsControl) >= 0
}

func BuildKey(namespace, scope, project, category, topic string) (string, error) {
	if scope != "global" && scope != "project" {
		return "", fmt.Errorf("scope must be global or project")
	}

	categorySlug, err := NormalizeSegment(category, "category", true)
	if err != nil {
		return "", err
	}

	topicSlug, err := NormalizeSegment(topic, "topic", true)
	if err != nil {
		return "", err
	}

	parts := []string{scope}
	if scope == "project" {
		projectSlug, projectErr := NormalizeSegment(project, "project_name", true)
		if projectErr != nil {
			return "", projectErr
		}

		parts = append(parts, projectSlug)
	}

	parts = append(parts, categorySlug, topicSlug)
	if namespace != "" {
		parts = append([]string{namespace}, parts...)
	}

	key := strings.Join(parts, ":")
	if len(key) > maxKeyLength {
		return "", fmt.Errorf("normalized key exceeds %d characters", maxKeyLength)
	}

	return key, nil
}

func NormalizeFullKey(raw, namespace string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || hasUnsafeCharacters(raw) {
		return "", fmt.Errorf("key must be a non-empty normalized memory key")
	}

	parts := strings.Split(raw, ":")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}

	if namespace != "" {
		if len(parts) < 1 || Slugify(parts[0]) != namespace {
			parts = append([]string{namespace}, parts...)
		} else {
			parts[0] = namespace
		}
	}

	start := 0
	if namespace != "" {
		start = 1
	}

	parts[start] = strings.ToLower(parts[start])
	if len(parts)-start < 3 || (parts[start] != "global" && parts[start] != "project") {
		return "", fmt.Errorf("key must match global:<category>:<topic> or project:<project_name>:<category>:<topic>")
	}

	scope := parts[start]
	segmentCount := len(parts) - start
	if (scope == "global" && segmentCount != 3) || (scope == "project" && segmentCount != 4) {
		return "", fmt.Errorf("key has an invalid number of segments for %s scope", scope)
	}

	for i := start + 1; i < len(parts); i++ {
		if parts[i] == "" {
			return "", fmt.Errorf("key contains an empty segment")
		}
	}

	category := parts[len(parts)-2]
	topic := parts[len(parts)-1]
	project := ""
	if scope == "project" {
		project = parts[start+1]
	}

	return BuildKey(namespace, scope, project, category, topic)
}
