package docs

import (
	"os"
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
}
