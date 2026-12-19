package docs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Catalog struct {
	Systems []CatalogSystem `json:"systems"`
}

type CatalogSystem struct {
	ID           string `json:"id"`
	Document     string `json:"document"`
	Tokens       string `json:"tokens"`
	DefaultTheme string `json:"defaultTheme"`
}

type System struct {
	ID           string
	Name         string
	Document     string
	TokensDir    string
	DefaultTheme string
	Entries      []map[string]any
	SystemEntry  map[string]any
}

func Discover(root string) ([]System, error) {
	catalogPath := filepath.Join(root, "dsds", "catalog.json")
	if raw, err := os.ReadFile(catalogPath); err == nil {
		var catalog Catalog
		if err := json.Unmarshal(raw, &catalog); err != nil {
			return nil, err
		}
		var systems []System
		for _, item := range catalog.Systems {
			system, err := loadSystem(item.ID, filepath.Join(root, "dsds", item.Document), filepath.Join(root, "dsds", item.Tokens), item.DefaultTheme)
			if err != nil {
				return nil, err
			}
			systems = append(systems, system)
		}
		return systems, nil
	}

	dsdsRoot := filepath.Join(root, "dsds")
	if _, err := os.Stat(dsdsRoot); err != nil {
		dsdsRoot = root
	}
	var systems []System
	err := filepath.Walk(dsdsRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		if !strings.HasSuffix(path, ".dsds.yaml") && !strings.HasSuffix(path, ".dsds.yml") {
			return nil
		}
		doc, err := readYAML(path)
		if err != nil {
			return err
		}
		for _, entry := range entriesOf(doc) {
			if str(entry["kind"]) != "system" {
				continue
			}
			id := strings.TrimSuffix(str(entry["id"]), "-system")
			tokensDir := filepath.Join(root, "tokens", id)
			if _, err := os.Stat(tokensDir); err != nil {
				tokensDir = filepath.Join(root, "tokens")
			}
			system, err := loadSystem(id, path, tokensDir, "")
			if err != nil {
				return err
			}
			systems = append(systems, system)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(systems) == 0 {
		return nil, fmt.Errorf("no DSDS system entry found in %s", root)
	}
	return systems, nil
}

func loadSystem(id, document, tokensDir, theme string) (System, error) {
	entries, err := loadGraph(document)
	if err != nil {
		return System{}, err
	}
	system := System{ID: id, Document: document, TokensDir: tokensDir, DefaultTheme: theme, Entries: entries, Name: id}
	for _, entry := range entries {
		if str(entry["kind"]) == "system" {
			system.SystemEntry = entry
			if name := str(entry["name"]); name != "" {
				system.Name = name
			}
		}
	}
	return system, nil
}

func loadGraph(document string) ([]map[string]any, error) {
	seen := map[string]bool{}
	var entries []map[string]any
	var visit func(string) error
	visit = func(path string) error {
		abs, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		if seen[abs] {
			return nil
		}
		seen[abs] = true
		doc, err := readYAML(abs)
		if err != nil {
			return err
		}
		for _, entry := range entriesOf(doc) {
			entry["_file"] = abs
			entries = append(entries, entry)
		}
		for _, ref := range refsOf(doc) {
			if str(ref["rel"]) == "file" && str(ref["href"]) != "" {
				if err := visit(filepath.Join(filepath.Dir(abs), str(ref["href"]))); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := visit(document); err != nil {
		return nil, err
	}
	return entries, nil
}

func readYAML(path string) (map[string]any, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return doc, nil
}

func entriesOf(doc map[string]any) []map[string]any {
	return maps(doc["entries"])
}

func refsOf(doc map[string]any) []map[string]any {
	refs := maps(doc["refs"])
	for _, entry := range entriesOf(doc) {
		refs = append(refs, maps(entry["refs"])...)
	}
	return refs
}

func maps(value any) []map[string]any {
	list, ok := value.([]any)
	if !ok {
		return nil
	}
	var out []map[string]any
	for _, item := range list {
		if m, ok := item.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func str(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}
