package keynorm

import (
	"strings"
	"testing"
)

func TestSlugify(t *testing.T) {
	tests := []struct{ name, input, want string }{
		{"spaces punctuation", "My_Billing API v2", "my-billing-api-v2"},
		{"cyrillic", "ГОСТ / ISO-9", "gost-iso-9"},
		{"special characters", "No Float For Money!", "no-float-for-money"},
		{"collapse and trim", "---A...__B---", "a-b"},
		{"empty after filtering", "!!!", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Slugify(tt.input); got != tt.want {
				t.Fatalf("Slugify(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestBuildKey(t *testing.T) {
	got, err := BuildKey("", "project", "My Billing API v2", "Rules", "No Float For Money!")
	if err != nil {
		t.Fatal(err)
	}
	if got != "project:my-billing-api-v2:rules:no-float-for-money" {
		t.Fatalf("unexpected key %q", got)
	}
	got, err = BuildKey("team-core", "project", "Billing", "Rules", "Postgres Migrations")
	if err != nil {
		t.Fatal(err)
	}
	if got != "team-core:project:billing:rules:postgres-migrations" {
		t.Fatalf("unexpected namespaced key %q", got)
	}
}

func TestBuildKeyRequiresProjectAndTopic(t *testing.T) {
	if _, err := BuildKey("", "project", "!!!", "rule", "topic"); err == nil {
		t.Fatal("expected empty project error")
	}
	if _, err := BuildKey("", "global", "", "rule", "!!!"); err == nil {
		t.Fatal("expected empty topic error")
	}
}

func TestNormalizeFullKey(t *testing.T) {
	got, err := NormalizeFullKey(" Project:My_Project:Rules:Some.Topic ", "")
	if err != nil {
		t.Fatal(err)
	}
	if got != "project:my-project:rules:some-topic" {
		t.Fatalf("unexpected key %q", got)
	}
	if _, err := NormalizeFullKey("project::rules:topic", ""); err == nil {
		t.Fatal("expected empty segment error")
	}
	if _, err := NormalizeFullKey("project:a:rules:topic:extra", ""); err == nil {
		t.Fatal("expected segment count error")
	}
}

func TestSlugifyLimitsSegment(t *testing.T) {
	got := Slugify(strings.Repeat("a", 100))
	if len(got) != maxSegmentLength {
		t.Fatalf("length = %d, want %d", len(got), maxSegmentLength)
	}
}

func TestBuildKeyLimitsTotalLength(t *testing.T) {
	long := strings.Repeat("x", maxSegmentLength)
	if _, err := BuildKey(strings.Repeat("n", maxSegmentLength), "project", long, long, long); err == nil {
		t.Fatal("expected total key length error")
	}
}
