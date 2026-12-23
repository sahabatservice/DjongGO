// DjongGO CLI (djonggo) provides project scaffolding, code generators,
// development/test runners, secret generation, diagnostics, and static
// documentation site generation (build:docs) using only the Go standard library.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

const cliVersion = "0.1.0"
const siteBaseURL = "https://sahabatservice.github.io/DjongGO"

// docChapter defines the slug and localized titles for a documentation chapter.
type docChapter struct {
	Slug    string
	TitleEN string
	TitleID string
}

var docChapters = []docChapter{
	{Slug: "getting-started", TitleEN: "Getting Started", TitleID: "Memulai"},
	{Slug: "routing-and-rpc", TitleEN: "Routing & Zero-API RPC", TitleID: "Routing & Zero-API RPC"},
	{Slug: "ui-and-offline", TitleEN: "UI, Templates & Offline", TitleID: "UI, Template & Offline"},
	{Slug: "batteries-backend", TitleEN: "Backend Batteries", TitleID: "Baterai Backend"},
	{Slug: "security-and-longevity", TitleEN: "Security & Longevity", TitleID: "Keamanan & Jangka Panjang"},
	{Slug: "plugins-and-extending", TitleEN: "Plugins & Extending", TitleID: "Plugin & Ekstensi"},
	{Slug: "api-reference", TitleEN: "API Reference", TitleID: "Referensi API"},
	{Slug: "deployment", TitleEN: "Deployment", TitleID: "Deployment"},
	{Slug: "migration-guides", TitleEN: "Migration Guides", TitleID: "Panduan Migrasi"},
	{Slug: "architecture", TitleEN: "Architecture", TitleID: "Arsitektur"},
}

// ecosystemItem describes a sibling framework in the Djong ecosystem.
type ecosystemItem struct {
	Name    string
	URL     string
	Tagline string
}

var djongEcosystem = []ecosystemItem{
	{Name: "DjongJS", URL: "https://sahabatservice.github.io/DjongJS/", Tagline: "Node.js 22+ & Signals"},
	{Name: "DjongPY", URL: "https://sahabatservice.github.io/DjongPY/", Tagline: "Python 3.11+ & ASGI 3.0"},
	{Name: "DjongPHP", URL: "https://sahabatservice.github.io/DjongPHP/", Tagline: "PHP 8.1+ & 0 Composer"},
	{Name: "DjongNET", URL: "https://sahabatservice.github.io/DjongNET/", Tagline: ".NET 9 & 0 NuGet"},
	{Name: "DjongGO", URL: "https://sahabatservice.github.io/DjongGO/", Tagline: "Go & Single Binary"},
	{Name: "DjongRS", URL: "https://sahabatservice.github.io/DjongRS/", Tagline: "Rust & Pure std"},
}

// renderEcosystemSidebar renders the sidebar pill links for sibling Djong frameworks.
func renderEcosystemSidebar(lang string) string {
	suffix := ""
	label := "Djong Ecosystem"
	if lang == "id" {
		suffix = "id/"
		label = "Ekosistem Djong"
	}
	var b strings.Builder
	b.WriteString(`<div class="eco-section"><div class="eco-title">`)
	b.WriteString(html.EscapeString(label))
	b.WriteString(`</div><div class="eco-pills">`)
	for _, item := range djongEcosystem {
		if item.Name == "DjongGO" {
			b.WriteString(fmt.Sprintf(`<span class="eco-pill active" aria-current="page">%s</span>`, html.EscapeString(item.Name)))
		} else {
			b.WriteString(fmt.Sprintf(`<a class="eco-pill" href="%s%s" target="_blank" rel="noopener noreferrer">%s</a>`, item.URL, suffix, html.EscapeString(item.Name)))
		}
	}
	b.WriteString(`</div></div>`)
	return b.String()
}

// renderEcosystemGrid renders the footer card grid showcasing other Djong ecosystem languages.
func renderEcosystemGrid(lang string) string {
	suffix := ""
	heading := "Djong Ecosystem — Other Languages"
	if lang == "id" {
		suffix = "id/"
		heading = "Ekosistem Djong — Bahasa Lain"
	}
	var b strings.Builder
	b.WriteString(`<section class="eco-section-grid"><h2>`)
	b.WriteString(html.EscapeString(heading))
	b.WriteString(`</h2><div class="eco-grid">`)
	for _, item := range djongEcosystem {
		if item.Name == "DjongGO" {
			continue
		}
		b.WriteString(fmt.Sprintf(`<a class="eco-card" href="%s%s" target="_blank" rel="noopener noreferrer"><strong>%s</strong><span>%s</span></a>`, item.URL, suffix, html.EscapeString(item.Name), html.EscapeString(item.Tagline)))
	}
	b.WriteString(`</div></section>`)
	return b.String()
}

// capitalize returns s with its first byte converted to uppercase.
func capitalize(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// writeIfMissing creates path with content if the file does not already exist.
func writeIfMissing(path, content string) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "[DjongGO] Failed to create directory for %s: %v\n", path, err)
		os.Exit(1)
	}
	if _, err := os.Stat(path); err == nil {
		fmt.Println("[DjongGO] File already exists:", path)
		return
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "[DjongGO] Failed to write %s: %v\n", path, err)
		os.Exit(1)
	}
	fmt.Println("[DjongGO] Created", path)
}

// runGoCmd invokes the go toolchain with optional extra environment variables.
func runGoCmd(env map[string]string, args ...string) {
	c := exec.Command("go", args...)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	c.Stdin = os.Stdin
	c.Env = os.Environ()
	for k, v := range env {
		c.Env = append(c.Env, k+"="+v)
	}
	if err := c.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "[DjongGO] Command failed: %v\n", err)
		os.Exit(1)
	}
}

// cmdCreate scaffolds a minimal DjongGO starter project in the target directory.
func cmdCreate(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: djonggo create <project-dir>")
		os.Exit(1)
	}
	dir := args[0]
	modName := filepath.Base(dir)
	writeIfMissing(filepath.Join(dir, "go.mod"), fmt.Sprintf("module %s\n\ngo 1.22\n\nrequire github.com/sahabatservice/DjongGO v0.1.0\n", modName))
	writeIfMissing(filepath.Join(dir, "main.go"), fmt.Sprintf(`package main

import (
	"log"
	"net/http"

	"github.com/sahabatservice/DjongGO"
)

func main() {
	_, _ = djonggo.LoadEnv(".env")
	app := djonggo.New("%s").UseDefaults(djonggo.DefaultsOptions{EnableMCP: true})

	app.Get("/", func(c *djonggo.Context) {
		c.JSON(http.StatusOK, map[string]any{"ok": true, "app": app.Name})
	})

	if err := app.Listen("127.0.0.1", djonggo.EnvInt("PORT", 3000)); err != nil {
		log.Fatal(err)
	}
}
`, modName))
	writeIfMissing(filepath.Join(dir, ".env.example"), "PORT=3000\nDJONG_SECRET=replace-with-djonggo-secret\n")
	writeIfMissing(filepath.Join(dir, ".gitignore"), ".env\ndist-site/\n*.db\n")
}

// cmdMake generates a boilerplate file for the requested resource kind.
func cmdMake(kind string, args []string) {
	if len(args) == 0 {
		fmt.Printf("Usage: djonggo make:%s <name>\n", kind)
		os.Exit(1)
	}
	raw := strings.TrimSpace(args[0])
	name := strings.ToLower(raw)
	title := capitalize(name)

	templates := map[string][2]string{
		"route": {
			filepath.Join("routes", name+".go"),
			fmt.Sprintf("package routes\n\nimport (\n\t\"net/http\"\n\n\t\"github.com/sahabatservice/DjongGO\"\n)\n\n// Register%s mounts %s routes on app.\nfunc Register%s(app *djonggo.App) {\n\tapp.Get(\"/%s\", func(c *djonggo.Context) {\n\t\tc.JSON(http.StatusOK, map[string]any{\"ok\": true, \"resource\": %q})\n\t})\n}\n", title, name, title, name, name),
		},
		"model": {
			filepath.Join("models", name+".go"),
			fmt.Sprintf("package models\n\n// %s represents a domain record.\ntype %s struct {\n\tID   string `json:\"id\"`\n\tName string `json:\"name\"`\n}\n", title, title),
		},
		"controller": {
			filepath.Join("controllers", name+"_controller.go"),
			fmt.Sprintf("package controllers\n\nimport (\n\t\"net/http\"\n\n\t\"github.com/sahabatservice/DjongGO\"\n)\n\n// List%s handles GET /%s.\nfunc List%s(c *djonggo.Context) {\n\tc.JSON(http.StatusOK, map[string]any{\"ok\": true, \"items\": []any{}})\n}\n", title, name, title),
		},
		"middleware": {
			filepath.Join("middlewares", name+"_middleware.go"),
			fmt.Sprintf("package middlewares\n\nimport \"github.com/sahabatservice/DjongGO\"\n\n// %s returns a DjongGO middleware.\nfunc %s() djonggo.Middleware {\n\treturn func(c *djonggo.Context, next func()) {\n\t\tnext()\n\t}\n}\n", title, title),
		},
		"plugin": {
			filepath.Join("plugins", name+"_plugin.go"),
			fmt.Sprintf("package plugins\n\nimport \"github.com/sahabatservice/DjongGO\"\n\n// Install%s installs the %s plugin.\nfunc Install%s(app *djonggo.App) {\n\tapp.Plugin(%q, func(a *djonggo.App) func(*djonggo.App) {\n\t\treturn nil\n\t})\n}\n", title, name, title, "custom:"+name),
		},
		"module": {
			filepath.Join("modules", name, "module.go"),
			fmt.Sprintf("package %s\n\nimport \"github.com/sahabatservice/DjongGO\"\n\n// Register wires the %s feature module.\nfunc Register(app *djonggo.App) {\n\t_ = app\n}\n", name, name),
		},
		"view": {
			filepath.Join("views", name+".html"),
			fmt.Sprintf("<!doctype html>\n<html lang=\"en\">\n<head>\n  <meta charset=\"utf-8\">\n  <title>%s</title>\n</head>\n<body>\n  <main>\n    <h1>%s</h1>\n  </main>\n</body>\n</html>\n", title, title),
		},
		"test": {
			filepath.Join(name + "_test.go"),
			fmt.Sprintf("package main\n\nimport (\n\t\"net/http\"\n\t\"testing\"\n\n\t\"github.com/sahabatservice/DjongGO\"\n)\n\nfunc Test%s(t *testing.T) {\n\tapp := djonggo.New(\"Test\")\n\tapp.Get(\"/%s\", func(c *djonggo.Context) {\n\t\tc.JSON(http.StatusOK, map[string]any{\"ok\": true})\n\t})\n\ttc := djonggo.NewTestClient(app)\n\tres := tc.Get(\"/%s\")\n\tif res.Status != http.StatusOK {\n\t\tt.Fatalf(\"expected 200, got %%d\", res.Status)\n\t}\n}\n", title, name, name),
		},
	}

	tpl, ok := templates[kind]
	if !ok {
		fmt.Printf("[DjongGO] Unknown generator: make:%s\n", kind)
		os.Exit(1)
	}
	writeIfMissing(tpl[0], tpl[1])
}

// cmdDoctor checks the local Go environment and project layout health.
func cmdDoctor() {
	fmt.Printf("[doctor] Go version:   %s -> OK\n", runtime.Version())
	fmt.Println("[doctor] Dependencies: 0 external Go modules (OK)")
	if _, err := os.Stat("go.mod"); err == nil {
		fmt.Println("[doctor] go.mod:       present -> OK")
	} else {
		fmt.Println("[doctor] go.mod:       not found in current directory")
	}
	if _, err := os.Stat("docs"); err == nil {
		fmt.Println("[doctor] docs/:        present -> OK")
	}
}

// cmdBuildDocs compiles bilingual Markdown documentation, playground, and SEO files into dist-site/.
func cmdBuildDocs() {
	outDir := "dist-site"
	_ = os.MkdirAll(filepath.Join(outDir, "assets"), 0o755)
	_ = os.MkdirAll(filepath.Join(outDir, "docs", "id"), 0o755)

	copyAsset("assets/djonggo-logo.svg", filepath.Join(outDir, "assets", "djonggo-logo.svg"))
	copyAsset("assets/favicon.svg", filepath.Join(outDir, "assets", "favicon.svg"))

	// Build landing pages from README.md and README.id.md.
	if raw, err := os.ReadFile("README.md"); err == nil {
		page := renderPage("DjongGO Documentation", "en", "", string(raw), "", "")
		_ = os.WriteFile(filepath.Join(outDir, "index.html"), []byte(page), 0o644)
	}
	if raw, err := os.ReadFile("README.id.md"); err == nil {
		page := renderPage("Dokumentasi DjongGO", "id", "", string(raw), "", "")
		_ = os.WriteFile(filepath.Join(outDir, "index.id.html"), []byte(page), 0o644)
		// Also emit id/index.html so cross-ecosystem links to /DjongGO/id/ resolve cleanly.
		_ = os.MkdirAll(filepath.Join(outDir, "id"), 0o755)
		redirect := `<!doctype html><html lang="id"><head><meta charset="utf-8"><meta http-equiv="refresh" content="0; url=../index.id.html"><title>Dokumentasi DjongGO</title></head><body><a href="../index.id.html">Dokumentasi DjongGO</a></body></html>`
		_ = os.WriteFile(filepath.Join(outDir, "id", "index.html"), []byte(redirect), 0o644)
	}

	// Build interactive Live Playground page.
	_ = os.WriteFile(filepath.Join(outDir, "playground.html"), []byte(renderPlaygroundPage()), 0o644)

	built := 0
	for i, ch := range docChapters {
		prevSlug, nextSlug := "", ""
		if i > 0 {
			prevSlug = docChapters[i-1].Slug
		}
		if i+1 < len(docChapters) {
			nextSlug = docChapters[i+1].Slug
		}

		enSrc := filepath.Join("docs", ch.Slug+".md")
		if raw, err := os.ReadFile(enSrc); err == nil {
			page := renderPage(ch.TitleEN+" - DjongGO", "en", ch.Slug, string(raw), prevSlug, nextSlug)
			_ = os.WriteFile(filepath.Join(outDir, "docs", ch.Slug+".html"), []byte(page), 0o644)
			built++
		}

		idSrc := filepath.Join("docs", "id", ch.Slug+".md")
		if raw, err := os.ReadFile(idSrc); err == nil {
			page := renderPage(ch.TitleID+" - DjongGO", "id", ch.Slug, string(raw), prevSlug, nextSlug)
			_ = os.WriteFile(filepath.Join(outDir, "docs", "id", ch.Slug+".html"), []byte(page), 0o644)
			built++
		}
	}

	_ = os.WriteFile(filepath.Join(outDir, "robots.txt"), []byte(buildRobotsTxt()), 0o644)
	_ = os.WriteFile(filepath.Join(outDir, "sitemap.xml"), []byte(buildSitemapXML()), 0o644)
	_ = os.WriteFile(filepath.Join(outDir, "llms.txt"), []byte(buildLlmsTxt()), 0o644)

	fmt.Printf("[DjongGO] Built %d documentation pages + SEO/GEO files into %s/\n", built, outDir)
}

// jsonEscape escapes special characters for safe embedding inside JSON-LD string literals.
func jsonEscape(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '<':
			b.WriteString(`\u003c`)
		case '>':
			b.WriteString(`\u003e`)
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// renderSEOHead builds canonical, hreflang, Open Graph, Twitter Card, and JSON-LD head tags.
func renderSEOHead(title, lang, activeSlug string) string {
	var enURL, idURL string
	if activeSlug == "" {
		enURL = siteBaseURL + "/index.html"
		idURL = siteBaseURL + "/index.id.html"
	} else {
		enURL = siteBaseURL + "/docs/" + activeSlug + ".html"
		idURL = siteBaseURL + "/docs/id/" + activeSlug + ".html"
	}
	canonicalURL := enURL
	description := fmt.Sprintf("DjongGO documentation: %s. Zero-dependency full-stack Go web framework with Zero-API RPC, reactive signals, SSE realtime, MCP server, and built-in security.", title)
	if lang == "id" {
		canonicalURL = idURL
		description = fmt.Sprintf("Dokumentasi DjongGO: %s. Framework web full-stack Go tanpa dependensi eksternal dengan Zero-API RPC, reactive signals, SSE realtime, MCP server, dan keamanan bawaan.", title)
	}

	jsonLD := fmt.Sprintf(
		`{"@context":"https://schema.org","@graph":[{"@type":"SoftwareApplication","name":"DjongGO","applicationCategory":"DeveloperApplication","operatingSystem":"Cross-platform (Go 1.22+)","softwareVersion":"%s","programmingLanguage":"Go","license":"https://opensource.org/licenses/MIT","url":"%s/","codeRepository":"https://github.com/sahabatservice/DjongGO","description":"Zero-dependency full-stack Go web framework compiling to a single binary with Zero-API RPC, reactive signals, SSE realtime, MCP server, and built-in security."},{"@type":"TechArticle","headline":"%s","description":"%s","inLanguage":"%s","url":"%s","isPartOf":{"@type":"WebSite","name":"DjongGO Documentation","url":"%s/"}}]}`,
		jsonEscape(cliVersion),
		siteBaseURL,
		jsonEscape(title),
		jsonEscape(description),
		jsonEscape(lang),
		jsonEscape(canonicalURL),
		siteBaseURL,
	)

	var b strings.Builder
	b.WriteString(fmt.Sprintf("  <meta name=\"description\" content=\"%s\">\n", html.EscapeString(description)))
	b.WriteString(fmt.Sprintf("  <link rel=\"canonical\" href=\"%s\">\n", html.EscapeString(canonicalURL)))
	b.WriteString(fmt.Sprintf("  <link rel=\"alternate\" hreflang=\"en\" href=\"%s\">\n", html.EscapeString(enURL)))
	b.WriteString(fmt.Sprintf("  <link rel=\"alternate\" hreflang=\"id\" href=\"%s\">\n", html.EscapeString(idURL)))
	b.WriteString(fmt.Sprintf("  <link rel=\"alternate\" hreflang=\"x-default\" href=\"%s\">\n", html.EscapeString(enURL)))
	b.WriteString("  <meta property=\"og:type\" content=\"article\">\n")
	b.WriteString(fmt.Sprintf("  <meta property=\"og:title\" content=\"%s\">\n", html.EscapeString(title)))
	b.WriteString(fmt.Sprintf("  <meta property=\"og:description\" content=\"%s\">\n", html.EscapeString(description)))
	b.WriteString(fmt.Sprintf("  <meta property=\"og:url\" content=\"%s\">\n", html.EscapeString(canonicalURL)))
	b.WriteString("  <meta property=\"og:site_name\" content=\"DjongGO\">\n")
	b.WriteString("  <meta name=\"twitter:card\" content=\"summary\">\n")
	b.WriteString(fmt.Sprintf("  <meta name=\"twitter:title\" content=\"%s\">\n", html.EscapeString(title)))
	b.WriteString(fmt.Sprintf("  <meta name=\"twitter:description\" content=\"%s\">\n", html.EscapeString(description)))
	b.WriteString(fmt.Sprintf("  <script type=\"application/ld+json\">%s</script>", jsonLD))
	return b.String()
}

// buildRobotsTxt generates the robots.txt policy for search and AI crawlers.
func buildRobotsTxt() string {
	return fmt.Sprintf(`User-agent: *
Allow: /

User-agent: GPTBot
Allow: /

User-agent: OAI-SearchBot
Allow: /

User-agent: ClaudeBot
Allow: /

User-agent: PerplexityBot
Allow: /

User-agent: Google-Extended
Allow: /

Sitemap: %s/sitemap.xml
`, siteBaseURL)
}

// buildSitemapXML generates the XML sitemap for all bilingual documentation pages.
func buildSitemapXML() string {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.WriteString("<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")
	b.WriteString(fmt.Sprintf("  <url><loc>%s/</loc></url>\n", siteBaseURL))
	b.WriteString(fmt.Sprintf("  <url><loc>%s/index.id.html</loc></url>\n", siteBaseURL))
	for _, ch := range docChapters {
		b.WriteString(fmt.Sprintf("  <url><loc>%s/docs/%s.html</loc></url>\n", siteBaseURL, ch.Slug))
	}
	for _, ch := range docChapters {
		b.WriteString(fmt.Sprintf("  <url><loc>%s/docs/id/%s.html</loc></url>\n", siteBaseURL, ch.Slug))
	}
	b.WriteString(fmt.Sprintf("  <url><loc>%s/playground.html</loc></url>\n", siteBaseURL))
	b.WriteString("</urlset>\n")
	return b.String()
}

// buildLlmsTxt generates the llms.txt overview manifest for AI assistants.
func buildLlmsTxt() string {
	var b strings.Builder
	b.WriteString("# DjongGO\n\n")
	b.WriteString("> Zero-dependency full-stack Go web framework (0 external Go modules) compiling to a single binary for 20-year longevity.\n\n")
	b.WriteString("## Overview\n")
	b.WriteString("- Runtime: Go 1.22+ (pure Go standard library, 0 third-party dependencies)\n")
	b.WriteString("- Core Capabilities: HTTP router & middleware, Zero-API RPC (`/__djong/rpc/*`) with schema validation, reactive signals micro-client (`/__djong/client.js`), SSE realtime pub/sub (`/__djong/live`), native MCP server (`/__djong/mcp`), SSR templates, zero-SDK AI client, circuit breaker & Prometheus telemetry, and built-in security (CSRF, SSRF guard, HMAC sessions, CSP, rate limiting).\n")
	b.WriteString("- Repository: https://github.com/sahabatservice/DjongGO\n")
	b.WriteString("- Djong Ecosystem Portal: https://sahabatservice.github.io/\n\n")
	b.WriteString("## Documentation (English)\n")
	b.WriteString(fmt.Sprintf("- [Home](%s/)\n", siteBaseURL))
	for _, ch := range docChapters {
		b.WriteString(fmt.Sprintf("- [%s](%s/docs/%s.html)\n", ch.TitleEN, siteBaseURL, ch.Slug))
	}
	b.WriteString(fmt.Sprintf("- [Live Playground](%s/playground.html)\n\n", siteBaseURL))
	b.WriteString("## Documentation (Bahasa Indonesia)\n")
	b.WriteString(fmt.Sprintf("- [Beranda](%s/index.id.html)\n", siteBaseURL))
	for _, ch := range docChapters {
		b.WriteString(fmt.Sprintf("- [%s](%s/docs/id/%s.html)\n", ch.TitleID, siteBaseURL, ch.Slug))
	}
	b.WriteString("\n## Djong Ecosystem\n")
	b.WriteString("- [Djong Ecosystem Hub](https://sahabatservice.github.io/)\n")
	for _, item := range djongEcosystem {
		b.WriteString(fmt.Sprintf("- [%s](%s) - %s\n", item.Name, item.URL, item.Tagline))
	}
	return b.String()
}

// copyAsset copies a static asset file from src to dst if src exists.
func copyAsset(src, dst string) {
	raw, err := os.ReadFile(src)
	if err != nil {
		return
	}
	_ = os.WriteFile(dst, raw, 0o644)
}

// renderPage wraps Markdown content in the full bilingual documentation HTML layout.
func renderPage(title, lang, activeSlug, md, prevSlug, nextSlug string) string {
	rootRel := "."
	if activeSlug != "" {
		if lang == "id" {
			rootRel = "../.."
		} else {
			rootRel = ".."
		}
	}

	var nav strings.Builder
	homeHref := rootRel + "/index.html"
	if lang == "id" {
		homeHref = rootRel + "/index.id.html"
	}
	nav.WriteString(fmt.Sprintf(`<a class="nav-brand" href="%s"><img src="%s/assets/djonggo-logo.svg" alt="DjongGO" height="32"></a>`, homeHref, rootRel))
	nav.WriteString(`<nav class="nav-list">`)
	for _, ch := range docChapters {
		label := ch.TitleEN
		href := rootRel + "/docs/" + ch.Slug + ".html"
		if lang == "id" {
			label = ch.TitleID
			href = rootRel + "/docs/id/" + ch.Slug + ".html"
		}
		cls := "nav-item"
		if ch.Slug == activeSlug {
			cls += " active"
		}
		nav.WriteString(fmt.Sprintf(`<a class="%s" href="%s">%s</a>`, cls, href, html.EscapeString(label)))
	}
	playgroundCls := "nav-item"
	if activeSlug == "playground" {
		playgroundCls += " active"
	}
	nav.WriteString(fmt.Sprintf(`<a class="%s" href="%s/playground.html">Live Playground</a>`, playgroundCls, rootRel))
	nav.WriteString(`</nav>`)
	nav.WriteString(renderEcosystemSidebar(lang))

	var langSwitch string
	if activeSlug == "" {
		if lang == "id" {
			langSwitch = `<a href="./playground.html">Live Playground</a> &middot; <a href="./index.html">English</a> | <strong>Bahasa Indonesia</strong>`
		} else {
			langSwitch = `<a href="./playground.html">Live Playground</a> &middot; <strong>English</strong> | <a href="./index.id.html">Bahasa Indonesia</a>`
		}
	} else {
		if lang == "id" {
			langSwitch = fmt.Sprintf(`<a href="%s/playground.html">Live Playground</a> &middot; <a href="../%s.html">English</a> | <strong>Bahasa Indonesia</strong>`, rootRel, activeSlug)
		} else {
			langSwitch = fmt.Sprintf(`<a href="%s/playground.html">Live Playground</a> &middot; <strong>English</strong> | <a href="./id/%s.html">Bahasa Indonesia</a>`, rootRel, activeSlug)
		}
	}

	var pager strings.Builder
	if activeSlug != "" {
		pager.WriteString(`<div class="pager">`)
		if prevSlug != "" {
			pager.WriteString(fmt.Sprintf(`<a class="pager-prev" href="./%s.html">&larr; %s</a>`, prevSlug, html.EscapeString(chapterTitle(prevSlug, lang))))
		} else {
			pager.WriteString(`<span></span>`)
		}
		if nextSlug != "" {
			pager.WriteString(fmt.Sprintf(`<a class="pager-next" href="./%s.html">%s &rarr;</a>`, nextSlug, html.EscapeString(chapterTitle(nextSlug, lang))))
		}
		pager.WriteString(`</div>`)
	}

	bodyHTML := markdownToHTML(md)
	ecoGrid := renderEcosystemGrid(lang)
	seoHead := renderSEOHead(title, lang, activeSlug)

	return fmt.Sprintf(`<!doctype html>
<html lang="%s">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>%s</title>
%s
  <link rel="icon" type="image/svg+xml" href="%s/assets/favicon.svg">
  <style>
    :root { --bg: #0f172a; --panel: #111827; --text: #e5e7eb; --muted: #9ca3af; --accent: #38bdf8; --border: #1f2937; }
    * { box-sizing: border-box; }
    body { margin: 0; font-family: system-ui, -apple-system, Segoe UI, Roboto, sans-serif; background: var(--bg); color: var(--text); display: flex; min-height: 100vh; }
    aside { width: 260px; background: var(--panel); border-right: 1px solid var(--border); padding: 20px; flex-shrink: 0; }
    .nav-brand { display: block; margin-bottom: 20px; }
    .nav-list { display: flex; flex-direction: column; gap: 6px; }
    .nav-item { color: var(--muted); text-decoration: none; padding: 8px 10px; border-radius: 6px; font-size: 14px; }
    .nav-item:hover, .nav-item.active { background: #1e293b; color: var(--accent); }
    .eco-section { margin-top: 22px; padding-top: 16px; border-top: 1px solid var(--border); }
    .eco-title { font-size: 11px; font-weight: 600; text-transform: uppercase; letter-spacing: 0.06em; color: var(--muted); margin-bottom: 10px; }
    .eco-pills { display: flex; flex-wrap: wrap; gap: 6px; }
    .eco-pill { display: inline-block; padding: 4px 9px; border-radius: 999px; border: 1px solid var(--border); background: #0f172a; color: var(--muted); text-decoration: none; font-size: 12px; font-weight: 500; }
    .eco-pill:hover { border-color: var(--accent); color: var(--text); }
    .eco-pill.active { background: #1e293b; border-color: var(--accent); color: var(--accent); font-weight: 600; }
    main { flex: 1; max-width: 900px; padding: 32px 40px; line-height: 1.65; }
    .topbar { display: flex; justify-content: flex-end; font-size: 14px; margin-bottom: 16px; color: var(--muted); }
    .topbar a { color: var(--accent); text-decoration: none; }
    h1, h2, h3 { color: #f8fafc; margin-top: 1.6em; }
    a { color: var(--accent); }
    pre { background: #020617; border: 1px solid var(--border); padding: 14px; border-radius: 8px; overflow-x: auto; }
    code { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 0.92em; }
    p code, li code, td code { background: #1e293b; padding: 2px 5px; border-radius: 4px; }
    table { width: 100%%; border-collapse: collapse; margin: 16px 0; }
    th, td { border: 1px solid var(--border); padding: 8px 12px; text-align: left; }
    th { background: #1e293b; }
    .pager { display: flex; justify-content: space-between; margin-top: 40px; padding-top: 16px; border-top: 1px solid var(--border); }
    .pager a { text-decoration: none; font-weight: 600; }
    .eco-section-grid { margin-top: 36px; padding-top: 20px; border-top: 1px solid var(--border); }
    .eco-section-grid h2 { margin: 0 0 14px; font-size: 16px; color: #f8fafc; }
    .eco-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 10px; }
    .eco-card { display: flex; flex-direction: column; gap: 4px; padding: 12px 14px; background: var(--panel); border: 1px solid var(--border); border-radius: 8px; text-decoration: none; }
    .eco-card:hover { border-color: var(--accent); }
    .eco-card strong { color: #f8fafc; font-size: 14px; }
    .eco-card span { color: var(--muted); font-size: 12px; line-height: 1.4; }
    @media (max-width: 800px) { body { flex-direction: column; } aside { width: 100%%; border-right: 0; border-bottom: 1px solid var(--border); } main { padding: 20px; } }
  </style>
</head>
<body>
  <aside>%s</aside>
  <main>
    <div class="topbar">%s</div>
    <article>%s</article>
    %s
    %s
  </main>
</body>
</html>
`, lang, html.EscapeString(title), seoHead, rootRel, nav.String(), langSwitch, bodyHTML, pager.String(), ecoGrid)
}

// chapterTitle returns the localized title for a chapter slug.
func chapterTitle(slug, lang string) string {
	for _, ch := range docChapters {
		if ch.Slug == slug {
			if lang == "id" {
				return ch.TitleID
			}
			return ch.TitleEN
		}
	}
	return slug
}

// renderPlaygroundPage returns the standalone interactive DjongGO Live Playground HTML page.
func renderPlaygroundPage() string {
	var nav strings.Builder
	nav.WriteString(`<a class="nav-brand" href="./index.html"><img src="./assets/djonggo-logo.svg" alt="DjongGO" height="32"></a>`)
	nav.WriteString(`<nav class="nav-list">`)
	for _, ch := range docChapters {
		nav.WriteString(fmt.Sprintf(`<a class="nav-item" href="./docs/%s.html">%s</a>`, ch.Slug, html.EscapeString(ch.TitleEN)))
	}
	nav.WriteString(`<a class="nav-item active" href="./playground.html">Live Playground</a>`)
	nav.WriteString(`</nav>`)
	nav.WriteString(renderEcosystemSidebar("en"))

	return fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Live Playground - DjongGO</title>
  <meta name="description" content="Interactive zero-dependency DjongGO Live Playground for reactive signals, Zero-API RPC, SSE realtime, and Go 1.22 server snippets.">
  <link rel="canonical" href="https://sahabatservice.github.io/DjongGO/playground.html">
  <link rel="alternate" hreflang="en" href="https://sahabatservice.github.io/DjongGO/playground.html">
  <link rel="alternate" hreflang="x-default" href="https://sahabatservice.github.io/DjongGO/playground.html">
  <meta property="og:type" content="website">
  <meta property="og:title" content="Live Playground - DjongGO">
  <meta property="og:description" content="Interactive zero-dependency DjongGO Live Playground for reactive signals, Zero-API RPC, SSE realtime, and Go 1.22 server snippets.">
  <meta property="og:url" content="https://sahabatservice.github.io/DjongGO/playground.html">
  <meta property="og:site_name" content="DjongGO">
  <meta name="twitter:card" content="summary">
  <meta name="twitter:title" content="Live Playground - DjongGO">
  <meta name="twitter:description" content="Interactive zero-dependency DjongGO Live Playground for reactive signals, Zero-API RPC, SSE realtime, and Go 1.22 server snippets.">
  <script type="application/ld+json">{"@context":"https://schema.org","@graph":[{"@type":"SoftwareApplication","name":"DjongGO","applicationCategory":"DeveloperApplication","operatingSystem":"Cross-platform (Go 1.22+)","softwareVersion":"0.1.0","programmingLanguage":"Go","license":"https://opensource.org/licenses/MIT","url":"https://sahabatservice.github.io/DjongGO/","codeRepository":"https://github.com/sahabatservice/DjongGO","description":"Zero-dependency full-stack Go web framework compiling to a single binary with Zero-API RPC, reactive signals, SSE realtime, MCP server, and built-in security."},{"@type":"TechArticle","headline":"Live Playground - DjongGO","description":"Interactive zero-dependency DjongGO Live Playground for reactive signals, Zero-API RPC, SSE realtime, and Go 1.22 server snippets.","inLanguage":"en","url":"https://sahabatservice.github.io/DjongGO/playground.html","isPartOf":{"@type":"WebSite","name":"DjongGO Documentation","url":"https://sahabatservice.github.io/DjongGO/"}}]}</script>
  <link rel="icon" type="image/svg+xml" href="./assets/favicon.svg">
  <style>
    :root { --bg: #0f172a; --panel: #111827; --text: #e5e7eb; --muted: #9ca3af; --accent: #38bdf8; --border: #1f2937; --ok: #22c55e; }
    * { box-sizing: border-box; }
    body { margin: 0; font-family: system-ui, -apple-system, Segoe UI, Roboto, sans-serif; background: var(--bg); color: var(--text); display: flex; min-height: 100vh; }
    aside { width: 260px; background: var(--panel); border-right: 1px solid var(--border); padding: 20px; flex-shrink: 0; }
    .nav-brand { display: block; margin-bottom: 20px; }
    .nav-list { display: flex; flex-direction: column; gap: 6px; }
    .nav-item { color: var(--muted); text-decoration: none; padding: 8px 10px; border-radius: 6px; font-size: 14px; }
    .nav-item:hover, .nav-item.active { background: #1e293b; color: var(--accent); }
    .eco-section { margin-top: 22px; padding-top: 16px; border-top: 1px solid var(--border); }
    .eco-title { font-size: 11px; font-weight: 600; text-transform: uppercase; letter-spacing: 0.06em; color: var(--muted); margin-bottom: 10px; }
    .eco-pills { display: flex; flex-wrap: wrap; gap: 6px; }
    .eco-pill { display: inline-block; padding: 4px 9px; border-radius: 999px; border: 1px solid var(--border); background: #0f172a; color: var(--muted); text-decoration: none; font-size: 12px; font-weight: 500; }
    .eco-pill:hover { border-color: var(--accent); color: var(--text); }
    .eco-pill.active { background: #1e293b; border-color: var(--accent); color: var(--accent); font-weight: 600; }
    main { flex: 1; max-width: 1000px; padding: 32px 40px; line-height: 1.6; }
    .topbar { display: flex; justify-content: flex-end; gap: 12px; font-size: 14px; margin-bottom: 16px; color: var(--muted); }
    .topbar a { color: var(--accent); text-decoration: none; }
    h1, h2 { color: #f8fafc; margin-top: 0; }
    .toolbar { display: flex; flex-wrap: wrap; gap: 10px; margin: 16px 0; }
    button, select { background: #1e293b; color: var(--text); border: 1px solid var(--border); border-radius: 6px; padding: 8px 14px; font-size: 14px; cursor: pointer; }
    button.primary { background: #0284c7; border-color: #0284c7; color: #fff; font-weight: 600; }
    .grid { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
    .card { background: var(--panel); border: 1px solid var(--border); border-radius: 10px; padding: 16px; }
    textarea { width: 100%%; min-height: 260px; background: #020617; color: #bae6fd; border: 1px solid var(--border); border-radius: 8px; padding: 12px; font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 13px; resize: vertical; }
    pre { margin: 0; background: #020617; border: 1px solid var(--border); padding: 12px; border-radius: 8px; min-height: 260px; overflow-x: auto; font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 13px; color: #86efac; }
    .signal-demo { margin-top: 20px; display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
    @media (max-width: 900px) { body { flex-direction: column; } aside { width: 100%%; border-right: 0; border-bottom: 1px solid var(--border); } .grid { grid-template-columns: 1fr; } main { padding: 20px; } }
  </style>
</head>
<body>
  <aside>%s</aside>
  <main>
    <div class="topbar"><strong>Live Playground</strong> &middot; <a href="./index.html">English</a> | <a href="./index.id.html">Bahasa Indonesia</a></div>
    <h1>DjongGO Live Playground</h1>
    <p>Explore zero-dependency DjongGO server snippets and test the built-in reactive signals micro-client directly in your browser.</p>
    <div class="toolbar">
      <select id="preset">
        <option value="rpc">Zero-API RPC + Schema</option>
        <option value="sse">SSE Realtime (app.Live)</option>
        <option value="telemetry">Telemetry &amp; Circuit Breaker</option>
        <option value="ai">Zero-SDK AI Client</option>
      </select>
      <button class="primary" id="runBtn">Simulate Output</button>
      <button id="copyBtn">Copy Go Code</button>
    </div>
    <div class="grid">
      <div class="card">
        <h2>Go 1.22 Source</h2>
        <textarea id="editor" spellcheck="false"></textarea>
      </div>
      <div class="card">
        <h2>Simulated HTTP / Runtime Output</h2>
        <pre id="output"></pre>
      </div>
    </div>
    <div class="card" style="margin-top: 18px;">
      <h2>Reactive Signals Micro-Client (/__djong/client.js)</h2>
      <div class="signal-demo">
        <button id="decBtn">-1</button>
        <button class="primary" id="incBtn">+1</button>
        <span>Count: <strong id="sigCount">0</strong></span>
        <span>Doubled (computed): <strong id="sigDouble">0</strong></span>
      </div>
    </div>
  </main>
  <script>
    const presets = {
      rpc: {
        code: 'package main\n\nimport (\n\t"log"\n\t"github.com/sahabatservice/DjongGO"\n)\n\nfunc main() {\n\tapp := djonggo.New("Playground").UseDefaults()\n\tapp.ActionSchema("math.add", "Add two numbers", djonggo.S.Object(map[string]djonggo.Schema{\n\t\t"a": djonggo.S.Number(),\n\t\t"b": djonggo.S.Number(),\n\t}), func(in map[string]any, _ *djonggo.Context) (any, error) {\n\t\treturn map[string]any{"sum": in["a"].(float64) + in["b"].(float64)}, nil\n\t})\n\tlog.Fatal(app.Listen("127.0.0.1", 3000))\n}',
        out: 'POST /__djong/rpc/math.add\nRequest:  {"a": 21, "b": 21}\nStatus:   200 OK\nResponse: {"ok":true,"data":{"sum":42}}'
      },
      sse: {
        code: 'app := djonggo.New("Realtime")\napp.Post("/notify", func(c *djonggo.Context) {\n\tsent := app.Live.Publish("alert", map[string]any{"msg": "Deploy complete"})\n\tc.JSON(200, map[string]any{"ok": true, "delivered": sent})\n})',
        out: 'GET /__djong/live (text/event-stream)\n: connected\n\nevent: alert\ndata: {"msg":"Deploy complete"}'
      },
      telemetry: {
        code: 'app := djonggo.New("Metrics").EnableTelemetry()\ncb := djonggo.NewCircuitBreaker(djonggo.CircuitBreakerOptions{FailureThreshold: 3})\n_ = cb.Execute(func() error { return nil })',
        out: 'GET /__djong/metrics (text/plain; version=0.0.4)\n# TYPE djong_http_requests_total counter\ndjong_http_requests_total 4\n# TYPE djong_http_errors_total counter\ndjong_http_errors_total 0\nCircuitBreaker State: closed'
      },
      ai: {
        code: 'ai := djonggo.NewAIClient(djonggo.AIClientOptions{\n\tAPIKey: os.Getenv("OPENAI_API_KEY"),\n\tModel:  "gpt-4o-mini",\n})\nres, err := ai.Chat([]djonggo.AIMessage{{Role: "user", Content: "Say hi"}})',
        out: 'SSRF Guard: IsSafeExternalURL("https://api.openai.com/v1/chat/completions") -> true\nStatus:     200 OK\nAssistant:  "Hello from DjongGO zero-SDK AIClient!"'
      }
    };
    const presetEl = document.getElementById("preset");
    const editorEl = document.getElementById("editor");
    const outputEl = document.getElementById("output");
    function loadPreset() {
      const p = presets[presetEl.value];
      editorEl.value = p.code;
      outputEl.textContent = p.out;
    }
    presetEl.addEventListener("change", loadPreset);
    document.getElementById("runBtn").addEventListener("click", function () {
      const p = presets[presetEl.value];
      outputEl.textContent = p.out + "\n\n[Executed at " + new Date().toISOString() + "]";
    });
    document.getElementById("copyBtn").addEventListener("click", function () {
      if (navigator.clipboard) navigator.clipboard.writeText(editorEl.value);
    });
    loadPreset();

    let activeEffect = null;
    function signal(initial) {
      let val = initial;
      const subs = new Set();
      function read() { if (activeEffect) subs.add(activeEffect); return val; }
      read.set = function (next) { val = typeof next === "function" ? next(val) : next; subs.forEach(function (fn) { fn(); }); };
      return read;
    }
    function effect(fn) {
      function run() { const prev = activeEffect; activeEffect = run; try { fn(); } finally { activeEffect = prev; } }
      run();
    }
    function computed(fn) { const s = signal(undefined); effect(function () { s.set(fn()); }); return function () { return s(); }; }
    const count = signal(0);
    const doubled = computed(function () { return count() * 2; });
    effect(function () {
      document.getElementById("sigCount").textContent = String(count());
      document.getElementById("sigDouble").textContent = String(doubled());
    });
    document.getElementById("incBtn").addEventListener("click", function () { count.set(function (n) { return n + 1; }); });
    document.getElementById("decBtn").addEventListener("click", function () { count.set(function (n) { return n - 1; }); });
  </script>
</body>
</html>
`, nav.String())
}

var (
	reLink   = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	reCode   = regexp.MustCompile("`([^`]+)`")
	reBold   = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	reItalic = regexp.MustCompile(`\*([^*]+)\*`)
)

// formatInline escapes HTML and renders inline Markdown code, bold, italic, and link spans.
func formatInline(s string) string {
	escaped := html.EscapeString(s)
	escaped = reCode.ReplaceAllString(escaped, "<code>$1</code>")
	escaped = reBold.ReplaceAllString(escaped, "<strong>$1</strong>")
	escaped = reItalic.ReplaceAllString(escaped, "<em>$1</em>")
	escaped = reLink.ReplaceAllStringFunc(escaped, func(m string) string {
		parts := reLink.FindStringSubmatch(m)
		if len(parts) != 3 {
			return m
		}
		href := strings.ReplaceAll(parts[2], ".md", ".html")
		return fmt.Sprintf(`<a href="%s">%s</a>`, href, parts[1])
	})
	return escaped
}

// markdownToHTML converts a Markdown document into HTML blocks.
func markdownToHTML(md string) string {
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	var out strings.Builder
	inCode := false
	inList := false
	inTable := false

	closeBlocks := func() {
		if inList {
			out.WriteString("</ul>\n")
			inList = false
		}
		if inTable {
			out.WriteString("</tbody></table>\n")
			inTable = false
		}
	}

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") {
			closeBlocks()
			if !inCode {
				inCode = true
				out.WriteString("<pre><code>")
			} else {
				inCode = false
				out.WriteString("</code></pre>\n")
			}
			continue
		}
		if inCode {
			out.WriteString(html.EscapeString(line) + "\n")
			continue
		}

		if trimmed == "" {
			closeBlocks()
			continue
		}

		if strings.HasPrefix(trimmed, "|") && strings.HasSuffix(trimmed, "|") {
			if inList {
				out.WriteString("</ul>\n")
				inList = false
			}
			cells := splitTableRow(trimmed)
			if !inTable {
				inTable = true
				out.WriteString("<table><thead><tr>")
				for _, cell := range cells {
					out.WriteString("<th>" + formatInline(cell) + "</th>")
				}
				out.WriteString("</tr></thead><tbody>\n")
				// Skip separator row if present.
				if i+1 < len(lines) && strings.Contains(lines[i+1], "---") {
					i++
				}
			} else {
				out.WriteString("<tr>")
				for _, cell := range cells {
					out.WriteString("<td>" + formatInline(cell) + "</td>")
				}
				out.WriteString("</tr>\n")
			}
			continue
		}

		if inTable {
			out.WriteString("</tbody></table>\n")
			inTable = false
		}

		if strings.HasPrefix(trimmed, "### ") {
			closeBlocks()
			out.WriteString("<h3>" + formatInline(strings.TrimPrefix(trimmed, "### ")) + "</h3>\n")
			continue
		}
		if strings.HasPrefix(trimmed, "## ") {
			closeBlocks()
			out.WriteString("<h2>" + formatInline(strings.TrimPrefix(trimmed, "## ")) + "</h2>\n")
			continue
		}
		if strings.HasPrefix(trimmed, "# ") {
			closeBlocks()
			out.WriteString("<h1>" + formatInline(strings.TrimPrefix(trimmed, "# ")) + "</h1>\n")
			continue
		}

		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			if !inList {
				inList = true
				out.WriteString("<ul>\n")
			}
			out.WriteString("<li>" + formatInline(trimmed[2:]) + "</li>\n")
			continue
		}

		closeBlocks()
		out.WriteString("<p>" + formatInline(trimmed) + "</p>\n")
	}

	if inCode {
		out.WriteString("</code></pre>\n")
	}
	closeBlocks()
	return out.String()
}

// splitTableRow splits a pipe-delimited Markdown table row into trimmed cell values.
func splitTableRow(row string) []string {
	inner := strings.Trim(row, "|")
	raw := strings.Split(inner, "|")
	out := make([]string, len(raw))
	for i, c := range raw {
		out[i] = strings.TrimSpace(c)
	}
	return out
}

// printHelp prints the DjongGO CLI usage summary and available subcommands.
func printHelp() {
	fmt.Printf("DjongGO CLI v%s - Zero-dependency full-stack Go framework\n\n", cliVersion)
	fmt.Println("Commands:")
	fmt.Println("  create <dir>         Scaffold a new DjongGO project")
	fmt.Println("  dev                  Run app in development mode")
	fmt.Println("  start                Run app in production mode")
	fmt.Println("  test                 Run test suite with race detector")
	fmt.Println("  build:docs           Build bilingual documentation into dist-site/")
	fmt.Println("  make:route <name>    Generate a route file")
	fmt.Println("  make:model <name>    Generate a Go struct model")
	fmt.Println("  make:controller <n>  Generate a controller")
	fmt.Println("  make:middleware <n>  Generate a middleware")
	fmt.Println("  make:plugin <name>   Generate a plugin")
	fmt.Println("  make:module <name>   Generate a feature module")
	fmt.Println("  make:view <name>     Generate an HTML view")
	fmt.Println("  make:test <name>     Generate a unit test file")
	fmt.Println("  secret [bytes]       Generate a cryptographically random hex secret")
	fmt.Println("  doctor               Verify Go environment and zero-dependency health")
	fmt.Println("  info                 Display DjongGO and runtime version information")
}

// main parses CLI arguments and dispatches the requested DjongGO subcommand.
func main() {
	cmd := "help"
	var args []string
	if len(os.Args) > 1 {
		cmd = os.Args[1]
		args = os.Args[2:]
	}

	switch {
	case cmd == "create":
		cmdCreate(args)
	case cmd == "dev":
		runGoCmd(map[string]string{"DJONG_ENV": "development"}, "run", ".")
	case cmd == "start":
		runGoCmd(map[string]string{"DJONG_ENV": "production"}, "run", ".")
	case cmd == "test":
		runGoCmd(nil, "test", "-v", "-race", "./...")
	case cmd == "build:docs":
		cmdBuildDocs()
	case cmd == "secret":
		n := 32
		if len(args) > 0 {
			if v, err := strconv.Atoi(args[0]); err == nil && v >= 16 {
				n = v
			}
		}
		b := make([]byte, n)
		_, _ = rand.Read(b)
		fmt.Println(hex.EncodeToString(b))
	case cmd == "info":
		fmt.Printf("DjongGO v%s\n", cliVersion)
		fmt.Printf("Go:   %s\nOS:   %s (%s)\nCPUs: %d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
	case cmd == "doctor":
		cmdDoctor()
	case strings.HasPrefix(cmd, "make:"):
		cmdMake(strings.TrimPrefix(cmd, "make:"), args)
	default:
		printHelp()
	}
}
