package docs

import (
	"os"
	"strings"
	"testing"
)

func TestLoadDesignSystem(t *testing.T) {
	root := os.Getenv("DSDS_SOURCE")
	if root == "" {
		root = "/agent/repos/hci-design-system"
	}
	if _, err := os.Stat(root); err != nil {
		t.Skip("design-system fixture not present")
	}
	systems, err := Discover(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(systems) != 3 {
		t.Fatalf("systems = %d", len(systems))
	}
	tokens, err := LoadTokens(systems[0].TokensDir, systems[0].DefaultTheme)
	if err != nil {
		t.Fatal(err)
	}
	if got := CSSValue(tokens, "color.canvas"); got != "#000000" {
		t.Fatalf("canvas = %s", got)
	}
	if got := CSSValue(tokens, "color.primary"); got != "#ffffff" {
		t.Fatalf("primary = %s", got)
	}
	style := TypographyStyle(tokens, "typography.bodyMd")
	if !strings.Contains(style, "Terminus") || !strings.Contains(style, "font-size:14px") {
		t.Fatalf("cockpit body style = %s", style)
	}
	css := TokenCSS(tokens)
	if !strings.Contains(css, "Terminus") {
		t.Fatalf("cockpit css missing Terminus: %s", css)
	}
	normie, err := LoadTokens(systems[2].TokensDir, systems[2].DefaultTheme)
	if err != nil {
		t.Fatal(err)
	}
	if got := CSSValue(normie, "color.canvas"); got != "oklch(1 0 0)" {
		t.Fatalf("normie canvas = %s", got)
	}
	if got := SpecimenStyle(normie, "color.link"); !strings.Contains(got, "#0070f3") {
		t.Fatalf("normie link = %s", got)
	}
}
