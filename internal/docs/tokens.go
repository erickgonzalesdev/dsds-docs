package docs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Token struct {
	Type        string
	Value       any
	Description string
	Extensions  map[string]any
}

func ListThemes(tokensDir string) []string {
	entries, err := os.ReadDir(filepath.Join(tokensDir, "themes"))
	if err != nil {
		return nil
	}
	var themes []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasSuffix(name, ".tokens.json") {
			themes = append(themes, strings.TrimSuffix(name, ".tokens.json"))
		}
	}
	sort.Strings(themes)
	return themes
}

func LoadTokens(tokensDir, theme string) (map[string]Token, error) {
	files := []string{
		filepath.Join(tokensDir, "primitives.tokens.json"),
		filepath.Join(tokensDir, "semantic.tokens.json"),
	}
	if theme != "" {
		files = append(files, filepath.Join(tokensDir, "themes", theme+".tokens.json"))
	}
	out := map[string]Token{}
	loaded := false
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		flatten(doc, nil, out)
		loaded = true
	}
	if !loaded {
		return nil, fmt.Errorf("no DTCG tokens in %s", tokensDir)
	}
	return out, nil
}

func flatten(node map[string]any, prefix []string, out map[string]Token) {
	if _, ok := node["$value"]; ok {
		path := strings.Join(prefix, ".")
		token := Token{Type: str(node["$type"]), Value: node["$value"], Description: str(node["$description"])}
		if ext, ok := node["$extensions"].(map[string]any); ok {
			token.Extensions = ext
		}
		if prev, exists := out[path]; exists {
			if alias, ok := token.Value.(string); ok && alias == "{"+path+"}" {
				out[path] = prev
				return
			}
		}
		out[path] = token
		return
	}
	for key, child := range node {
		if strings.HasPrefix(key, "$") {
			continue
		}
		if nested, ok := child.(map[string]any); ok {
			flatten(nested, append(prefix, key), out)
		}
	}
}

func Resolve(tokens map[string]Token, path string, stack []string) (Token, error) {
	token, ok := tokens[path]
	if !ok {
		return Token{}, fmt.Errorf("missing token %s", path)
	}
	for _, seen := range stack {
		if seen == path {
			return Token{}, fmt.Errorf("circular token alias %s", path)
		}
	}
	if alias, ok := token.Value.(string); ok && strings.HasPrefix(alias, "{") && strings.HasSuffix(alias, "}") {
		resolved, err := Resolve(tokens, strings.TrimSuffix(strings.TrimPrefix(alias, "{"), "}"), append(stack, path))
		if err != nil {
			return Token{}, err
		}
		if token.Type == "" {
			token.Type = resolved.Type
		}
		token.Value = resolved.Value
		if token.Extensions == nil {
			token.Extensions = resolved.Extensions
		}
	}
	return token, nil
}

func CSSValue(tokens map[string]Token, path string) string {
	token, err := Resolve(tokens, path, nil)
	if err != nil {
		return ""
	}
	return formatValue(tokens, token)
}

func formatValue(tokens map[string]Token, token Token) string {
	switch token.Type {
	case "color":
		return cssColor(token.Value)
	case "dimension":
		return cssDimension(token.Value)
	case "fontFamily":
		return cssFont(token.Value)
	case "fontWeight", "number":
		return fmt.Sprint(token.Value)
	case "shadow":
		return cssShadow(token.Value)
	case "typography":
		value, _ := token.Value.(map[string]any)
		family := value["fontFamily"]
		if alias, ok := family.(string); ok && strings.HasPrefix(alias, "{") {
			if resolved, err := Resolve(tokens, strings.Trim(alias, "{}"), nil); err == nil {
				family = resolved.Value
			}
		}
		return cssFont(family)
	default:
		return fmt.Sprint(token.Value)
	}
}

func cssColor(value any) string {
	color, ok := value.(map[string]any)
	if !ok {
		return fmt.Sprint(value)
	}
	hex, _ := color["hex"].(string)
	space, _ := color["colorSpace"].(string)
	alpha, hasAlpha := asFloat(color["alpha"])
	if hex != "" && space == "srgb" && (!hasAlpha || alpha == 1) {
		return hex
	}
	components, _ := color["components"].([]any)
	parts := make([]string, 0, len(components))
	for _, component := range components {
		parts = append(parts, trimFloat(component))
	}
	if space == "oklch" && len(parts) == 3 {
		if hasAlpha && alpha != 1 {
			return fmt.Sprintf("oklch(%s %s %s / %s)", parts[0], parts[1], parts[2], trimFloat(alpha))
		}
		return fmt.Sprintf("oklch(%s %s %s)", parts[0], parts[1], parts[2])
	}
	if hex != "" {
		return hex
	}
	return ""
}

func cssDimension(value any) string {
	dim, ok := value.(map[string]any)
	if !ok {
		return fmt.Sprint(value)
	}
	return trimFloat(dim["value"]) + str(dim["unit"])
}

func cssFont(value any) string {
	switch typed := value.(type) {
	case string:
		if strings.Contains(typed, " ") {
			return `"` + typed + `"`
		}
		return typed
	case []any:
		parts := make([]string, 0, len(typed))
		for _, item := range typed {
			parts = append(parts, cssFont(item))
		}
		return strings.Join(parts, ", ")
	default:
		return fmt.Sprint(value)
	}
}

func asFloat(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case int:
		return float64(typed), true
	default:
		return 0, false
	}
}

func trimFloat(value any) string {
	if n, ok := asFloat(value); ok {
		return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.4f", n), "0"), ".")
	}
	return fmt.Sprint(value)
}

func TokenCSS(tokens map[string]Token) string {
	var b strings.Builder
	b.WriteString(":root {\n")
	pick := func(path, fallback string) string {
		if value := CSSValue(tokens, path); value != "" {
			return value
		}
		return fallback
	}
	body := pick("font.sans", "system-ui, sans-serif")
	for _, path := range []string{"typography.body", "typography.bodyMd"} {
		if token, err := Resolve(tokens, path, nil); err == nil && token.Type == "typography" {
			if family := formatValue(tokens, token); family != "" {
				body = family
				break
			}
		}
	}
	fmt.Fprintf(&b, "  --bg: %s;\n", pick("color.canvas", "#ffffff"))
	fmt.Fprintf(&b, "  --fg: %s;\n", pick("color.ink", "#111111"))
	fmt.Fprintf(&b, "  --fg-muted: %s;\n", pick("color.mute", pick("color.body", "#666666")))
	fmt.Fprintf(&b, "  --border: %s;\n", pick("color.border", "#e5e5e5"))
	fmt.Fprintf(&b, "  --accent: %s;\n", pick("color.primary", "#111111"))
	fmt.Fprintf(&b, "  --accent-fg: %s;\n", pick("color.onPrimary", pick("color.canvas", "#ffffff")))
	fmt.Fprintf(&b, "  --font-sans: %s;\n", body)
	fmt.Fprintf(&b, "  --font-body: %s;\n", body)
	fmt.Fprintf(&b, "  --font-mono: %s;\n", pick("font.mono", body))
	fmt.Fprintf(&b, "  --radius: %s;\n", pick("radius.none", "0px"))
	if style := TypographyStyle(tokens, bodyTypePath(tokens)); style != "" {
		for _, decl := range strings.Split(style, ";") {
			decl = strings.TrimSpace(decl)
			if strings.HasPrefix(decl, "font-size:") {
				fmt.Fprintf(&b, "  --body-size: %s;\n", strings.TrimSpace(strings.TrimPrefix(decl, "font-size:")))
			}
			if strings.HasPrefix(decl, "line-height:") {
				fmt.Fprintf(&b, "  --body-leading: %s;\n", strings.TrimSpace(strings.TrimPrefix(decl, "line-height:")))
			}
		}
	}
	b.WriteString("}\n")
	return b.String()
}

func bodyTypePath(tokens map[string]Token) string {
	for _, path := range []string{"typography.bodyMd", "typography.body"} {
		if _, ok := tokens[path]; ok {
			return path
		}
	}
	return ""
}

func FontLinks(tokens map[string]Token) []string {
	seen := map[string]bool{}
	for path := range tokens {
		if !strings.HasPrefix(path, "font.") && !strings.HasPrefix(path, "typeface.") {
			continue
		}
		seen[CSSValue(tokens, path)] = true
	}
	joined := ""
	for family := range seen {
		joined += family + " "
	}
	var links []string
	if strings.Contains(joined, "Geist") {
		links = append(links, "https://fonts.googleapis.com/css2?family=Geist:wght@400;500;600&family=Geist+Mono:wght@400;500&display=swap")
	}
	if strings.Contains(joined, "Source Serif 4") {
		links = append(links, "https://fonts.googleapis.com/css2?family=Source+Serif+4:opsz,wght@8..60,400;8..60,600&display=swap")
	}
	return links
}

func SpecimenKind(tokens map[string]Token, path string) string {
	token, err := Resolve(tokens, path, nil)
	if err != nil {
		return ""
	}
	switch token.Type {
	case "color":
		return "color"
	case "typography", "fontFamily":
		return "type"
	case "shadow":
		return "shadow"
	case "dimension":
		if strings.HasPrefix(path, "radius.") || strings.HasPrefix(path, "corner.") {
			return "radius"
		}
		if strings.HasPrefix(path, "space") {
			return "space"
		}
		return "dimension"
	default:
		return token.Type
	}
}

func SpecimenStyle(tokens map[string]Token, path string) string {
	token, err := Resolve(tokens, path, nil)
	if err != nil {
		return ""
	}
	switch token.Type {
	case "color":
		return "background:" + cssColor(token.Value)
	case "fontFamily":
		return "font-family:" + cssFont(token.Value)
	case "typography":
		return TypographyStyle(tokens, path)
	case "dimension":
		value := cssDimension(token.Value)
		switch SpecimenKind(tokens, path) {
		case "radius":
			return "border-radius:" + value
		case "space":
			return "width:" + value
		default:
			return "font-size:" + value
		}
	case "shadow":
		shadow := cssShadow(token.Value)
		if shadow == "" || shadow == "none" {
			return "box-shadow:none"
		}
		return "box-shadow:" + shadow
	default:
		return ""
	}
}

func TypographyStyle(tokens map[string]Token, path string) string {
	if path == "" {
		return ""
	}
	token, err := Resolve(tokens, path, nil)
	if err != nil || token.Type != "typography" {
		return ""
	}
	value, _ := token.Value.(map[string]any)
	var parts []string
	if family := resolveFont(tokens, value["fontFamily"]); family != "" {
		parts = append(parts, "font-family:"+family)
	}
	if size := cssDimension(value["fontSize"]); size != "" && value["fontSize"] != nil {
		parts = append(parts, "font-size:"+size)
	}
	if weight := value["fontWeight"]; weight != nil {
		parts = append(parts, "font-weight:"+fmt.Sprint(weight))
	}
	if leading := value["lineHeight"]; leading != nil {
		parts = append(parts, "line-height:"+fmt.Sprint(leading))
	}
	if tracking := letterSpacing(token, value["letterSpacing"]); tracking != "" {
		parts = append(parts, "letter-spacing:"+tracking)
	}
	return strings.Join(parts, ";")
}

func resolveFont(tokens map[string]Token, family any) string {
	if alias, ok := family.(string); ok && strings.HasPrefix(alias, "{") {
		if resolved, err := Resolve(tokens, strings.Trim(alias, "{}"), nil); err == nil {
			family = resolved.Value
		}
	}
	if family == nil {
		return ""
	}
	return cssFont(family)
}

func letterSpacing(token Token, value any) string {
	if hci, ok := token.Extensions["org.hci"].(map[string]any); ok {
		if css := str(hci["letterSpacingCss"]); css != "" {
			return css
		}
	}
	if value == nil {
		return ""
	}
	return cssDimension(value)
}

func cssShadow(value any) string {
	shadow, ok := value.(map[string]any)
	if !ok {
		return fmt.Sprint(value)
	}
	color := cssColor(shadow["color"])
	if color == "" {
		color = "transparent"
	}
	return strings.TrimSpace(fmt.Sprintf("%s %s %s %s %s",
		cssDimension(shadow["offsetX"]),
		cssDimension(shadow["offsetY"]),
		cssDimension(shadow["blur"]),
		cssDimension(shadow["spread"]),
		color,
	))
}

func SortedPaths(tokens map[string]Token, prefix string) []string {
	var paths []string
	for path := range tokens {
		if strings.HasPrefix(path, prefix) {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	return paths
}
