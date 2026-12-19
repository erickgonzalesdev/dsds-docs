package docs

import "testing"

func TestLoadDesignSystem(t *testing.T) {
	systems, err := Discover("/agent/repos/hci-design-system")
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
