package main

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"strings"

	"dsds-docs/internal/docs"
)

//go:embed views/*.html
var viewFS embed.FS

//go:embed static
var staticFS embed.FS

type pageData struct {
	Title       string
	Source      string
	Systems     []docs.System
	System      docs.System
	Entry       map[string]any
	Sections    []sectionView
	Foundations []docs.SystemEntry
	Components  []docs.SystemEntry
	Themes      []string
	Theme       string
	Specimens   []specimen
	ColorGrid   bool
	Preview     preview
	TokenCSS    template.CSS
	FontLinks   []string
	Error       string
	Path        string
}

type specimen struct {
	Path   string
	Value  string
	Kind   string
	Sample string
	Style  template.CSS
	OnDark bool
}

type preview struct {
	Kind      string
	Primary   template.CSS
	Secondary template.CSS
	Ghost     template.CSS
	Field     template.CSS
	Card      template.CSS
	Badge     template.CSS
	Marks     []template.CSS
}

type sectionView struct {
	Title    string
	Kind     string
	Items    []itemView
	Freeform []freeformView
}

type itemView struct {
	Level       string
	Statement   string
	Term        string
	Definition  string
	Title       string
	Description string
	Checks      string
}

type freeformView struct {
	Title string
	Body  string
}

func main() {
	funcs := template.FuncMap{
		"href":      href,
		"themeHref": themeHref,
		"str":       str,
		"maps":      maps,
	}
	pages := map[string]*template.Template{}
	for _, name := range []string{"home.html", "system.html", "entry.html"} {
		files := []string{"views/layout.html", "views/" + name}
		if name != "home.html" {
			files = append(files, "views/sections.html")
		}
		pages[name] = template.Must(template.New("").Funcs(funcs).ParseFS(viewFS, files...))
	}

	static, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("/up", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, pages)
	})

	addr := listenAddr()
	fmt.Println("DSDS docs on http://" + addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		panic(err)
	}
}

func render(w http.ResponseWriter, r *http.Request, pages map[string]*template.Template) {
	source := r.URL.Query().Get("src")
	if source == "" {
		source = os.Getenv("DSDS_SOURCE")
	}
	data := pageData{Title: "DSDS docs", Source: source, Path: r.URL.Path}

	if source == "" && r.URL.Path == "/" {
		writeView(w, pages["home.html"], "home.html", data)
		return
	}

	repo, err := docs.ResolveSource(source)
	if err != nil {
		data.Error = err.Error()
		writeView(w, pages["home.html"], "home.html", data)
		return
	}
	systems, err := docs.Discover(repo)
	if err != nil {
		data.Error = err.Error()
		writeView(w, pages["home.html"], "home.html", data)
		return
	}
	data.Systems = systems

	if r.URL.Path == "/" {
		writeView(w, pages["home.html"], "home.html", data)
		return
	}

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 2 || parts[0] != "s" {
		http.NotFound(w, r)
		return
	}
	system, ok := findSystem(systems, parts[1])
	if !ok {
		http.NotFound(w, r)
		return
	}
	data.System = system
	data.Themes = docs.ListThemes(system.TokensDir)
	data.Theme = r.URL.Query().Get("theme")
	if data.Theme == "" || !contains(data.Themes, data.Theme) {
		data.Theme = system.DefaultTheme
		if data.Theme == "" && len(data.Themes) > 0 {
			data.Theme = data.Themes[0]
		}
	}
	tokens, err := docs.LoadTokens(system.TokensDir, data.Theme)
	if err != nil {
		data.Error = err.Error()
		writeView(w, pages["home.html"], "home.html", data)
		return
	}
	data.TokenCSS = template.CSS(docs.TokenCSS(tokens))
	data.FontLinks = docs.FontLinks(tokens)

	if len(parts) == 3 && parts[2] == "tokens.css" {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(docs.TokenCSS(tokens)))
		return
	}

	for _, entry := range system.Entries {
		switch str(entry["kind"]) {
		case "component":
			data.Components = append(data.Components, docs.SystemEntry{ID: str(entry["id"]), Name: str(entry["name"])})
		case "system":
		default:
			data.Foundations = append(data.Foundations, docs.SystemEntry{ID: str(entry["id"]), Name: str(entry["name"])})
		}
	}

	if len(parts) == 2 {
		data.Title = system.Name
		data.Entry = system.SystemEntry
		data.Sections = sectionsOf(system.SystemEntry)
		writeView(w, pages["system.html"], "system.html", data)
		return
	}

	entry, ok := findEntry(system.Entries, parts[2])
	if !ok {
		http.NotFound(w, r)
		return
	}
	data.Title = str(entry["name"]) + " · " + system.Name
	data.Entry = entry
	data.Sections = sectionsOf(entry)
	data.Specimens = foundationSpecimens(entry, tokens)
	data.ColorGrid = len(data.Specimens) > 0 && data.Specimens[0].Kind == "color"
	data.Preview = componentPreview(entry, tokens, system.ID)
	writeView(w, pages["entry.html"], "entry.html", data)
}

func writeView(w http.ResponseWriter, tmpl *template.Template, name string, data pageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := tmpl.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func findSystem(systems []docs.System, id string) (docs.System, bool) {
	for _, system := range systems {
		if system.ID == id {
			return system, true
		}
	}
	return docs.System{}, false
}

func findEntry(entries []map[string]any, id string) (map[string]any, bool) {
	for _, entry := range entries {
		if str(entry["id"]) == id {
			return entry, true
		}
	}
	return nil, false
}

func sectionsOf(entry map[string]any) []sectionView {
	var out []sectionView
	for _, section := range maps(entry["sections"]) {
		if str(section["for"]) == "agent" {
			continue
		}
		view := sectionView{Title: str(section["title"]), Kind: str(section["kind"])}
		for _, item := range maps(section["items"]) {
			view.Items = append(view.Items, itemView{
				Level:       str(item["level"]),
				Statement:   str(item["statement"]),
				Term:        str(item["term"]),
				Definition:  str(item["definition"]),
				Title:       str(item["title"]),
				Description: str(item["description"]),
				Checks:      checks(item["checks"]),
			})
		}
		for _, item := range maps(section["freeform"]) {
			view.Freeform = append(view.Freeform, freeformView{Title: str(item["title"]), Body: str(item["body"])})
		}
		out = append(out, view)
	}
	return out
}

func foundationSpecimens(entry map[string]any, tokens map[string]docs.Token) []specimen {
	id := str(entry["id"])
	var paths []string
	switch {
	case strings.Contains(id, "color"):
		paths = docs.SortedPaths(tokens, "color.")
	case strings.Contains(id, "spacing"):
		paths = append(docs.SortedPaths(tokens, "space."), docs.SortedPaths(tokens, "radius.")...)
		paths = append(paths, docs.SortedPaths(tokens, "shadow.")...)
	case strings.Contains(id, "typography"):
		paths = append(docs.SortedPaths(tokens, "typography."), docs.SortedPaths(tokens, "font.")...)
	default:
		if str(entry["kind"]) == "token" {
			paths = []string{id}
		}
	}
	var out []specimen
	for _, path := range paths {
		kind := docs.SpecimenKind(tokens, path)
		if kind == "" {
			continue
		}
		sample := "The quick brown fox jumps over the lazy dog 0123456789"
		if strings.Contains(path, "code") || strings.Contains(path, "Mono") || strings.Contains(path, "mono") || strings.Contains(path, "caption") {
			sample = "const ready = true // 0123456789"
		}
		out = append(out, specimen{
			Path:   path,
			Value:  docs.CSSValue(tokens, path),
			Kind:   kind,
			Sample: sample,
			Style:  template.CSS(docs.SpecimenStyle(tokens, path)),
			OnDark: strings.Contains(strings.ToLower(path), "dark"),
		})
	}
	return out
}

func componentPreview(entry map[string]any, tokens map[string]docs.Token, systemID string) preview {
	if str(entry["kind"]) != "component" {
		return preview{}
	}
	id := str(entry["id"])
	radius := docs.CSSValue(tokens, "radius.none")
	if radius == "" {
		radius = "0px"
	}
	label := docs.TypographyStyle(tokens, "typography.button")
	if label == "" {
		label = docs.TypographyStyle(tokens, docsBody(tokens))
	}
	if systemID == "cockpit" {
		label += ";text-transform:uppercase;letter-spacing:0.06em"
	}
	primary := fmt.Sprintf("background:%s;color:%s;border:1px solid %s;border-radius:%s;%s",
		docs.CSSValue(tokens, "color.primary"),
		docs.CSSValue(tokens, "color.onPrimary"),
		docs.CSSValue(tokens, "color.primary"),
		radius,
		label,
	)
	secondary := fmt.Sprintf("background:transparent;color:%s;border:1px solid %s;border-radius:%s;%s",
		docs.CSSValue(tokens, "color.ink"),
		docs.CSSValue(tokens, "color.border"),
		radius,
		label,
	)
	ghost := fmt.Sprintf("background:transparent;color:%s;border:1px solid transparent;border-radius:%s;%s",
		docs.CSSValue(tokens, "color.mute"),
		radius,
		label,
	)
	field := fmt.Sprintf("background:%s;color:%s;border:1px solid %s;border-radius:%s;%s",
		docs.CSSValue(tokens, "color.canvas"),
		docs.CSSValue(tokens, "color.ink"),
		docs.CSSValue(tokens, "color.border"),
		radius,
		docs.TypographyStyle(tokens, docsBody(tokens)),
	)
	card := fmt.Sprintf("background:%s;color:%s;border:1px solid %s;border-radius:%s;box-shadow:%s",
		docs.CSSValue(tokens, "color.canvas"),
		docs.CSSValue(tokens, "color.ink"),
		docs.CSSValue(tokens, "color.border"),
		radius,
		docs.CSSValue(tokens, "shadow.none"),
	)
	badge := fmt.Sprintf("background:%s;color:%s;border:1px solid %s;border-radius:%s;%s",
		docs.CSSValue(tokens, "color.canvas"),
		docs.CSSValue(tokens, "color.ink"),
		docs.CSSValue(tokens, "color.border"),
		radius,
		label,
	)
	out := preview{
		Kind:      id,
		Primary:   template.CSS(primary),
		Secondary: template.CSS(secondary),
		Ghost:     template.CSS(ghost),
		Field:     template.CSS(field),
		Card:      template.CSS(card),
		Badge:     template.CSS(badge),
	}
	if id == "chart" {
		for _, path := range docs.SortedPaths(tokens, "color.data.") {
			color := docs.CSSValue(tokens, path)
			height := "70%"
			style := fmt.Sprintf("height:%s;background:%s;border:1px solid %s", height, color, color)
			if systemID == "cockpit" {
				style = fmt.Sprintf("height:%s;background:color-mix(in srgb, %s 40%%, transparent);border:1px solid %s", height, color, color)
			}
			out.Marks = append(out.Marks, template.CSS(style))
		}
	}
	switch id {
	case "button", "input", "card", "badge", "chart", "margin-note":
		return out
	default:
		return preview{}
	}
}

func docsBody(tokens map[string]docs.Token) string {
	for _, path := range []string{"typography.bodyMd", "typography.body"} {
		if _, ok := tokens[path]; ok {
			return path
		}
	}
	return ""
}

func href(source, path string) string {
	if source == "" {
		return path
	}
	return path + "?src=" + url.QueryEscape(source)
}

func themeHref(source, path, theme string) string {
	link := href(source, path)
	sep := "?"
	if strings.Contains(link, "?") {
		sep = "&"
	}
	return link + sep + "theme=" + url.QueryEscape(theme)
}

func checks(value any) string {
	var notes []string
	for _, item := range maps(value) {
		if note := str(item["note"]); note != "" {
			notes = append(notes, note)
		} else if kind := str(item["kind"]); kind != "" {
			notes = append(notes, kind)
		}
	}
	return strings.Join(notes, " · ")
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

func contains(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func listenAddr() string {
	port := env("PORT", "4174")
	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
		if os.Getenv("PORT") != "" || os.Getenv("RAILWAY_ENVIRONMENT") != "" {
			host = "0.0.0.0"
		}
	}
	return host + ":" + port
}
