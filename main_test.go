package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read %s: %v", path, err)
	}
	return string(data)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestURLHelpers(t *testing.T) {
	cases := [][3]string{
		{"/", "/assets/style.css", "/assets/style.css"},
		{"/repo/", "assets/x.css", "/repo/assets/x.css"},
		{"/repo", "https://example.com", "https://example.com"},
		{"/repo", "/", "/repo/"},
		{"/repo", "/a?b=1#c", "/repo/a?b=1#c"},
	}
	for _, c := range cases {
		if got := joinURL(c[0], c[1]); got != c[2] {
			t.Errorf("joinURL(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
	if normalizeBase("") != "/" || normalizeBase("/repo/") != "/repo" {
		t.Error("normalizeBase failed")
	}
}

func TestTOMLParser(t *testing.T) {
	parsed, err := parseTOML(`
base_url = "/x"
languages = ["pt", "en"]
[[routes]]
path = "/"
controller = "home"
nav = true
[[routes]]
path = "/about"
controller = "about"
[theme]
mode = 'dark'
`)
	if err != nil {
		t.Fatal(err)
	}
	if parsed["base_url"] != "/x" {
		t.Error("base_url")
	}
	codes, _ := parsed["languages"].([]any)
	if len(codes) != 2 || codes[0] != "pt" || codes[1] != "en" {
		t.Error("languages")
	}
	routes, _ := parsed["routes"].([]any)
	if len(routes) != 2 {
		t.Fatalf("routes count = %d", len(routes))
	}
	first := routes[0].(map[string]any)
	if first["nav"] != true || first["path"] != "/" {
		t.Error("route fields")
	}
	theme := parsed["theme"].(map[string]any)
	if theme["mode"] != "dark" {
		t.Error("table value")
	}
}

func TestFrontMatter(t *testing.T) {
	data, body, err := splitFrontMatter(`---
title: "Hello: world"
date: "2026-01-02"
tags: [one, two]
draft: true
---
Body text.
`)
	if err != nil {
		t.Fatal(err)
	}
	if data["title"] != "Hello: world" {
		t.Errorf("title = %v", data["title"])
	}
	tags, _ := data["tags"].([]any)
	if len(tags) != 2 || tags[1] != "two" {
		t.Error("tags")
	}
	if data["draft"] != true || !strings.Contains(body, "Body text") {
		t.Error("draft or body")
	}
	if _, _, err := splitFrontMatter("---\ntitle: x\n"); err == nil {
		t.Error("unterminated front matter should fail")
	}
}

func TestTemplateEngine(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "layouts/base.html"), `<title>{% block title %}base{% endblock %}</title>{% block content %}{% endblock %}`)
	writeFile(t, filepath.Join(root, "page.html"), `{% extends "layouts/base.html" %}{% block title %}{{ page.title }}{% endblock %}{% block content %}{% for item in items %}[{{ item.name }}]{% else %}none{% endfor %}{% if show %}!{% endif %}{% endblock %}`)
	e := newEngine(root, map[string]any{
		"url": Fn(func(args ...any) any { return "/base" + asString(args[0]) }),
	})
	html, err := e.Render("page.html", map[string]any{
		"page":  map[string]any{"title": "Hi & bye"},
		"items": []any{map[string]any{"name": "a"}, map[string]any{"name": "b"}},
		"show":  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(html, "<title>Hi &amp; bye</title>") {
		t.Errorf("extends/escape failed: %s", html)
	}
	if !strings.Contains(html, "[a][b]") || !strings.HasSuffix(html, "!") {
		t.Errorf("for/if failed: %s", html)
	}
	html, err = e.Render("page.html", map[string]any{
		"page": map[string]any{"title": "x"}, "items": []any{}, "show": false,
	})
	if err != nil || !strings.Contains(html, "none") {
		t.Errorf("empty for failed: %v %s", err, html)
	}
	safe, err := newEngine(root, map[string]any{"link": Fn(func(args ...any) any {
		return SafeHTML(`<a href="` + asString(args[1]) + `">` + escapeHTML(asString(args[0])) + `</a>`)
	})}).Render("page.html", map[string]any{"page": map[string]any{"title": "x"}, "items": []any{}, "show": false})
	_ = safe
	if err != nil {
		t.Fatal(err)
	}
}

func TestTagSlug(t *testing.T) {
	if got := tagSlug("Café & Pão"); got != "cafe-pao" {
		t.Errorf("tagSlug = %q", got)
	}
	if got := tagSlug("!!!"); got != "tag" {
		t.Errorf("empty tagSlug = %q", got)
	}
}

func TestInitBuildAndGenerators(t *testing.T) {
	temp := t.TempDir()
	created, err := initSite(temp, "demo-site", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(created) <= 10 {
		t.Fatalf("created files = %d", len(created))
	}
	root := filepath.Join(temp, "demo-site")
	if !strings.Contains(readFile(t, filepath.Join(root, "config/routes.toml")), `title = "Demo Site"`) {
		t.Error("site title not replaced")
	}
	if strings.Contains(readFile(t, filepath.Join(root, "app/views/pages/home.html")), "__SITE_") {
		t.Error("placeholder left in view")
	}
	site, err := loadSite(root)
	if err != nil {
		t.Fatal(err)
	}
	report, err := site.build("/demo-site")
	if err != nil {
		t.Fatal(err)
	}
	if report.Pages < 4 {
		t.Errorf("pages = %d", report.Pages)
	}
	for _, relative := range []string{"index.html", "posts/welcome/index.html", "404.html", ".nojekyll"} {
		if _, err := os.Stat(filepath.Join(root, "dist", relative)); err != nil {
			t.Errorf("missing dist/%s", relative)
		}
	}
	if !strings.Contains(readFile(t, filepath.Join(root, "dist/index.html")), "/demo-site/assets/style.css") {
		t.Error("base_url not applied")
	}
	if !strings.Contains(readFile(t, filepath.Join(root, "dist/posts/welcome/index.html")), "<h1>") {
		t.Error("markdown heading missing")
	}
	if len(report.Warnings) != 0 {
		t.Errorf("unexpected warnings: %v", report.Warnings)
	}

	// Draft, feed, pagination and tags.
	modelPath := filepath.Join(root, "app/models/posts.toml")
	model := readFile(t, modelPath)
	model = strings.Replace(model, `title = "Posts"`, "title = \"Posts\"\nper_page = 1\ntags = \"/tags\"\nfeed = true", 1)
	writeFile(t, modelPath, model)
	writeFile(t, filepath.Join(root, "config/routes.toml"), "url = \"https://example.com/demo\"\n"+readFile(t, filepath.Join(root, "config/routes.toml")))
	writeFile(t, filepath.Join(root, "content/posts/second.md"), "---\ntitle: \"Second\"\ndate: \"2026-02-02\"\ntags: [Notes]\ndraft: true\n---\n\nDraft body.\n")
	writeFile(t, filepath.Join(root, "app/views/pages/tags.html"), `{% extends "layouts/application.html" %}{% block content %}<h1>Tags</h1>{% for tag in tags %}<a href="{{ url(tag.url) }}">{{ tag.name }}</a>{% endfor %}{% endblock %}`)
	writeFile(t, filepath.Join(root, "app/views/pages/tag.html"), `{% extends "layouts/application.html" %}{% block content %}<h1>{{ tag }}</h1>{% for item in items %}{{ item.title }}{% endfor %}{% endblock %}`)
	site, err = loadSite(root)
	if err != nil {
		t.Fatal(err)
	}
	report, err = site.build("/demo-site")
	if err != nil {
		t.Fatal(err)
	}
	allWarnings := strings.Join(report.Warnings, " | ")
	if !strings.Contains(strings.ToLower(allWarnings), "draft") {
		t.Errorf("draft warning missing: %s", allWarnings)
	}
	if _, err := os.Stat(filepath.Join(root, "dist/posts/second/index.html")); err == nil {
		t.Error("draft was built")
	}
	for _, relative := range []string{"feed.xml", "sitemap.xml", "robots.txt"} {
		if _, err := os.Stat(filepath.Join(root, "dist", relative)); err != nil {
			t.Errorf("missing dist/%s", relative)
		}
	}
	if !strings.Contains(readFile(t, filepath.Join(root, "dist/feed.xml")), "<entry>") {
		t.Error("feed has no entry")
	}

	// Generators.
	if _, err := generatePage(root, "contact", false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "app/views/pages/contact.html")); err != nil {
		t.Error("generated page missing")
	}
	generated, err := generateCollection(root, "notes", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(generated) < 6 {
		t.Errorf("generated collection files = %d", len(generated))
	}
	if !strings.Contains(readFile(t, filepath.Join(root, "app/models/notes.toml")), `source = "content/notes"`) {
		t.Error("collection model content")
	}
	site, err = loadSite(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := site.build("/"); err != nil {
		t.Fatal(err)
	}
	for _, relative := range []string{"contact/index.html", "notes/first-notes/index.html"} {
		if _, err := os.Stat(filepath.Join(root, "dist", relative)); err != nil {
			t.Errorf("missing dist/%s", relative)
		}
	}
}

func TestOutputPathRejectsTraversal(t *testing.T) {
	if _, err := outputPath("/../etc"); err == nil {
		t.Error("expected traversal error")
	}
	if got, err := outputPath("/"); err != nil || got != "index.html" {
		t.Errorf("root output = %q, %v", got, err)
	}
}

func TestBuildSkipsSymlinks(t *testing.T) {
	temp := t.TempDir()
	if _, err := initSite(temp, "symlinks", false); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(temp, "symlinks")
	secret := filepath.Join(temp, "secret.txt")
	writeFile(t, secret, "private")
	link := filepath.Join(root, "public", "secret.txt")
	if err := os.Symlink(secret, link); err != nil {
		t.Skip("symlinks are not supported here")
	}
	site, err := loadSite(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := site.build(""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "dist", "secret.txt")); err == nil {
		t.Error("symlink target was copied into dist")
	}
}

func TestPreviewServerSecurity(t *testing.T) {
	temp := t.TempDir()
	if _, err := initSite(temp, "preview", false); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(temp, "preview")
	site, err := loadSite(root)
	if err != nil {
		t.Fatal(err)
	}
	h := &previewHandler{site: site, base: "/"}

	request := func(method, path, host string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		r.Host = host
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	response := request("GET", "/about", "127.0.0.1:4000")
	if response.Code != 200 {
		t.Fatalf("GET /about = %d", response.Code)
	}
	for _, header := range securityHeaders {
		if got := response.Header().Get(header.name); got != header.value {
			t.Errorf("header %s = %q", header.name, got)
		}
	}
	if !strings.Contains(response.Header().Get("Content-Security-Policy"), "default-src 'self'") {
		t.Error("CSP missing default-src")
	}

	style := request("GET", "/assets/style.css", "127.0.0.1:4000")
	if style.Code != 200 || !strings.Contains(style.Header().Get("Content-Type"), "text/css") {
		t.Errorf("asset = %d %s", style.Code, style.Header().Get("Content-Type"))
	}

	for _, method := range []string{"POST", "DELETE", "TRACE"} {
		w := request(method, "/about", "127.0.0.1:4000")
		if w.Code != 405 {
			t.Errorf("%s status = %d", method, w.Code)
		}
		if w.Header().Get("Allow") != "GET, HEAD" {
			t.Errorf("%s Allow = %q", method, w.Header().Get("Allow"))
		}
		for _, header := range securityHeaders {
			if w.Header().Get(header.name) != header.value {
				t.Errorf("%s missing %s", method, header.name)
			}
		}
	}

	if w := request("GET", "/about", "evil.example"); w.Code != 400 {
		t.Errorf("foreign Host status = %d", w.Code)
	}
	if w := request("GET", "/missing", "127.0.0.1:4000"); w.Code != 404 {
		t.Errorf("missing page status = %d", w.Code)
	}
	if !hostAllowed("localhost:4000") || !hostAllowed("[::1]:4000") || hostAllowed("example.com") {
		t.Error("hostAllowed")
	}
}
