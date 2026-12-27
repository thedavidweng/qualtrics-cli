package cli

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTruncateIsRuneSafe(t *testing.T) {
	got := truncate(strings.Repeat("界", 50), 40)
	if !utf8.ValidString(got) {
		t.Fatalf("invalid UTF-8: %q", got)
	}
	if count := utf8.RuneCountInString(got); count != 40 {
		t.Fatalf("runes = %d, want 40", count)
	}
	if !strings.HasSuffix(got, "…") {
		t.Fatalf("missing ellipsis: %q", got)
	}

	unchanged := strings.Repeat("界", 40)
	if got := truncate(unchanged, 40); got != unchanged {
		t.Fatalf("unchanged string altered: %q", got)
	}
}
