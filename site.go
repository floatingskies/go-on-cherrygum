package main

// Load a Cherrygum site, render its routes and export `dist/`.
// The rules match Rust on Rush, Python on Trails and Lua on Moonstone: routes
// and controllers in TOML, entries in Markdown, templates in Jinja-like HTML.

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Config struct {
	BaseURL         string
	Title           string
	Description     string
	Lang            string
	URL             string
	Languages       []string
	DefaultLanguage string
	ContentLanguage string
}

type Route struct {
	Path, Controller, Title, Description string
	Nav                                  bool
}

type Controller struct {
	Template, Collection, Content string
	DynamicOnly                   bool
}

type Model struct {
	Name, Source, Route, SortBy, Order, Title, Tags string
	PerPage                                         int
	Feed                                            bool
}

type Item struct {
	Slug      string
	Data      map[string]any
	HTML      string
	Languages map[string]bool
}

type Collection struct {
	Name  string
	Model *Model
	Items []*Item
}

type Site struct {
	Root          string
	Config        Config
	Routes        []Route
	Controllers   map[string]*Controller
	Models        map[string]*Model
	controllerIDs []string
	modelIDs      []string
}

type Rendered struct {
	Path string
	HTML string
}

type Report struct {
	BaseURL  string
	Files    []string
	Warnings []string
	Pages    int
}

type listPage struct {
	Path      string
	Template  string
	Items     []*Item
	Page      int
	PageCount int
	PageURLs  []string
	PrevURL   string
	NextURL   string
	Tag       string
}

var languageNames = map[string]string{
	"en": "English", "pt": "Português", "es": "Español", "ja": "日本語",
	"zh": "中文", "de": "Deutsch", "fr": "Français", "it": "Italiano",
}

func itemText(item *Item, key string) string {
	value, ok := item.Data[key]
	if !ok || value == nil {
		return ""
	}
	switch v := value.(type) {
	case bool:
		if v {
			return "true"
		}
		return "false"
	default:
		return asString(v)
	}
}

func itemTags(item *Item) []string {
	value, ok := item.Data["tags"]
	if !ok || value == nil {
		return []string{}
	}
	out := []string{}
	add := func(text string) {
		text = strings.TrimSpace(text)
		if text != "" {
			out = append(out, text)
		}
	}
	if list, ok := value.([]any); ok {
		for _, part := range list {
			add(asString(part))
		}
		return out
	}
	for _, part := range strings.Split(asString(value), ",") {
		add(part)
	}
	return out
}

func summaryOf(item *Item) string {
	if explicit := strings.TrimSpace(itemText(item, "summary")); explicit != "" {
		return explicit
	}
	plain := markdownPlain(item.HTML)
	runes := []rune(plain)
	if len(runes) <= 160 {
		return plain
	}
	return strings.TrimSpace(string(runes[:160])) + "…"
}

func foldASCII(text string) string {
	table := map[rune]string{
		'à': "a", 'á': "a", 'â': "a", 'ã': "a", 'ä': "a", 'å': "a",
		'ā': "a", 'ă': "a", 'ą': "a", 'æ': "ae", 'ç': "c", 'ć': "c",
		'č': "c", 'ď': "d", 'đ': "d", 'è': "e", 'é': "e", 'ê': "e",
		'ë': "e", 'ē': "e", 'ĕ': "e", 'ė': "e", 'ę': "e", 'ě': "e",
		'ğ': "g", 'ĝ': "g", 'ì': "i", 'í': "i", 'î': "i", 'ï': "i",
		'ī': "i", 'į': "i", 'ł': "l", 'ñ': "n", 'ń': "n", 'ň': "n",
		'ò': "o", 'ó': "o", 'ô': "o", 'õ': "o", 'ö': "o", 'ø': "o",
		'ō': "o", 'ő': "o", 'œ': "oe", 'ř': "r", 'ś': "s", 'š': "s",
		'ß': "ss", 'ť': "t", 'ù': "u", 'ú': "u", 'û': "u", 'ü': "u",
		'ū': "u", 'ů': "u", 'ű': "u", 'ý': "y", 'ÿ': "y", 'ź': "z",
		'ž': "z", 'ż': "z",
	}
	var out strings.Builder
	for _, r := range strings.ToLower(text) {
		if mapped, ok := table[r]; ok {
			out.WriteString(mapped)
		} else if r < 128 {
			out.WriteRune(r)
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

func tagSlug(name string) string {
	var out []rune
	for _, r := range foldASCII(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			out = append(out, r)
		} else if len(out) > 0 && out[len(out)-1] != '-' {
			out = append(out, '-')
		}
	}
	slug := strings.Trim(string(out), "-")
	if slug == "" {
		return "tag"
	}
	return slug
}

func splitEntryLanguage(slug string, languages []string) (string, string) {
	dot := strings.LastIndex(slug, ".")
	if dot <= 0 {
		return slug, ""
	}
	head, tail := slug[:dot], slug[dot+1:]
	for _, code := range languages {
		if code == tail {
			return head, tail
		}
	}
	return slug, ""
}

func routeParams(path string) []string {
	out := []string{}
	for _, segment := range strings.Split(path, "/") {
		if strings.HasPrefix(segment, ":") && len(segment) > 1 {
			out = append(out, segment[1:])
		}
	}
	return out
}

func itemField(item *Item, name string) string {
	if name == "slug" {
		return item.Slug
	}
	return itemText(item, name)
}

func bindPath(route string, item *Item) (string, string) {
	path := route
	for _, param := range routeParams(route) {
		value := itemField(item, param)
		if value == "" {
			return "", param
		}
		path = strings.ReplaceAll(path, ":"+param, value)
	}
	return path, ""
}

func outputPath(routePath string) (string, error) {
	path := routePath
	if cut := strings.IndexAny(path, "#?"); cut >= 0 {
		path = path[:cut]
	}
	path = strings.Trim(path, "/")
	if path == "" {
		return "index.html", nil
	}
	for _, part := range strings.Split(path, "/") {
		if part == "." || part == ".." {
			return "", fmt.Errorf("invalid route path `%s`", routePath)
		}
	}
	return path + "/index.html", nil
}

func normalizeRequest(path string) string {
	if cut := strings.IndexAny(path, "#?"); cut >= 0 {
		path = path[:cut]
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	for len(path) > 1 && strings.HasSuffix(path, "/") {
		path = path[:len(path)-1]
	}
	return path
}

func matchPattern(pattern, path string) [][2]string {
	patternParts := []string{}
	for _, segment := range strings.Split(strings.Trim(pattern, "/"), "/") {
		if segment != "" {
			patternParts = append(patternParts, segment)
		}
	}
	pathParts := []string{}
	for _, segment := range strings.Split(strings.Trim(path, "/"), "/") {
		if segment != "" {
			pathParts = append(pathParts, segment)
		}
	}
	if len(patternParts) != len(pathParts) {
		return nil
	}
	captures := [][2]string{}
	for i, segment := range patternParts {
		if strings.HasPrefix(segment, ":") {
			captures = append(captures, [2]string{segment[1:], pathParts[i]})
		} else if segment != pathParts[i] {
			return nil
		}
	}
	return captures
}

func feedTimestamp(date string) string {
	date = strings.TrimSpace(date)
	if date == "" {
		return "1970-01-01T00:00:00Z"
	}
	if len(date) == 10 {
		return date + "T00:00:00Z"
	}
	if strings.Contains(date, "T") {
		if !strings.HasSuffix(date, "Z") {
			return date + "Z"
		}
		return date
	}
	return "1970-01-01T00:00:00Z"
}

// ------------------------------------------------------------------ load

func loadSite(root string) (*Site, error) {
	site := &Site{
		Root:        root,
		Controllers: map[string]*Controller{},
		Models:      map[string]*Model{},
	}
	routesPath := filepath.Join(root, "config", "routes.toml")
	raw, err := parseTOMLFile(routesPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no `config/routes.toml` in %s: run `cherrygum init <name>` first", root)
		}
		return nil, fmt.Errorf("config/routes.toml: %v", err)
	}
	site.Config = Config{
		BaseURL:         "/",
		Title:           "My Site",
		Lang:            "en",
		DefaultLanguage: "en",
		ContentLanguage: "en",
	}
	if v, ok := raw["base_url"]; ok {
		site.Config.BaseURL = asString(v)
	}
	if v, ok := raw["title"]; ok {
		site.Config.Title = asString(v)
	}
	if v, ok := raw["description"]; ok {
		site.Config.Description = asString(v)
	}
	if v, ok := raw["lang"]; ok {
		site.Config.Lang = asString(v)
	}
	if v, ok := raw["url"]; ok {
		site.Config.URL = asString(v)
	}
	if v, ok := raw["default_language"]; ok && asString(v) != "" {
		site.Config.DefaultLanguage = asString(v)
	}
	if v, ok := raw["content_language"]; ok && asString(v) != "" {
		site.Config.ContentLanguage = asString(v)
	}
	if list, ok := raw["languages"].([]any); ok {
		for _, entry := range list {
			if code := asString(entry); code != "" {
				site.Config.Languages = append(site.Config.Languages, code)
			}
		}
	}
	if list, ok := raw["routes"].([]any); ok {
		for _, entry := range list {
			table, ok := entry.(map[string]any)
			if !ok {
				continue
			}
			route := Route{}
			if v, ok := table["path"]; ok {
				route.Path = asString(v)
			}
			if v, ok := table["controller"]; ok {
				route.Controller = asString(v)
			}
			if v, ok := table["title"]; ok {
				route.Title = asString(v)
			}
			if v, ok := table["description"]; ok {
				route.Description = asString(v)
			}
			if v, ok := table["nav"].(bool); ok {
				route.Nav = v
			}
			site.Routes = append(site.Routes, route)
		}
	}

	controllerDir := filepath.Join(root, "app", "controllers")
	entries, err := os.ReadDir(controllerDir)
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".toml") {
				continue
			}
			name := strings.TrimSuffix(entry.Name(), ".toml")
			data, err := parseTOMLFile(filepath.Join(controllerDir, entry.Name()))
			if err != nil {
				return nil, fmt.Errorf("app/controllers/%s: %v", entry.Name(), err)
			}
			template := asString(data["template"])
			if template == "" {
				return nil, fmt.Errorf("app/controllers/%s: missing `template`", entry.Name())
			}
			ctrl := &Controller{Template: template}
			if v, ok := data["collection"]; ok {
				ctrl.Collection = asString(v)
			}
			if v, ok := data["content"]; ok {
				ctrl.Content = asString(v)
			}
			if v, ok := data["dynamic_only"].(bool); ok {
				ctrl.DynamicOnly = v
			}
			site.Controllers[name] = ctrl
			site.controllerIDs = append(site.controllerIDs, name)
		}
	}

	modelDir := filepath.Join(root, "app", "models")
	entries, err = os.ReadDir(modelDir)
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".toml") {
				continue
			}
			name := strings.TrimSuffix(entry.Name(), ".toml")
			data, err := parseTOMLFile(filepath.Join(modelDir, entry.Name()))
			if err != nil {
				return nil, fmt.Errorf("app/models/%s: %v", entry.Name(), err)
			}
			model := &Model{
				Name: name, Source: "content/" + name, Route: "/" + name + "/:slug",
				SortBy: "date", Order: "desc",
			}
			if v, ok := data["source"]; ok && asString(v) != "" {
				model.Source = asString(v)
			}
			if v, ok := data["route"]; ok && asString(v) != "" {
				model.Route = asString(v)
			}
			if v, ok := data["sort_by"]; ok && asString(v) != "" {
				model.SortBy = asString(v)
			}
			if v, ok := data["order"]; ok && asString(v) != "" {
				model.Order = asString(v)
			}
			if v, ok := data["title"]; ok {
				model.Title = asString(v)
			}
			if v, ok := data["tags"]; ok {
				model.Tags = asString(v)
			}
			if v, ok := data["per_page"]; ok {
				if n, ok := asFloat(v); ok {
					model.PerPage = int(n)
				}
			}
			if v, ok := data["feed"].(bool); ok {
				model.Feed = v
			}
			site.Models[name] = model
			site.modelIDs = append(site.modelIDs, name)
		}
	}
	sort.Strings(site.controllerIDs)
	sort.Strings(site.modelIDs)
	return site, nil
}

func (s *Site) languageList() []string {
	out := []string{}
	seen := map[string]bool{}
	add := func(code string) {
		if code != "" && !seen[code] {
			seen[code] = true
			out = append(out, code)
		}
	}
	add(s.Config.DefaultLanguage)
	for _, code := range s.Config.Languages {
		add(code)
	}
	return out
}

func (s *Site) prefix(lang string) string {
	if lang == s.Config.DefaultLanguage {
		return ""
	}
	return "/" + lang
}

func (s *Site) collections(includeDrafts bool, lang string) (map[string]*Collection, []string, error) {
	if lang == "" {
		lang = s.Config.ContentLanguage
	}
	out := map[string]*Collection{}
	warnings := []string{}
	languages := s.languageList()
	for _, name := range s.modelIDs {
		model := s.Models[name]
		directory := filepath.Join(s.Root, filepath.FromSlash(model.Source))
		variants := map[string]map[string]*Item{}
		drafts := 0
		entries, err := os.ReadDir(directory)
		if err == nil {
			for _, entry := range entries {
				if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
					continue
				}
				raw, err := os.ReadFile(filepath.Join(directory, entry.Name()))
				if err != nil {
					return nil, nil, fmt.Errorf("cannot read %s: %v", entry.Name(), err)
				}
				data, body, err := splitFrontMatter(string(raw))
				if err != nil {
					return nil, nil, fmt.Errorf("%s: %v", filepath.Join(model.Source, entry.Name()), err)
				}
				slug := ""
				fileLang := s.Config.ContentLanguage
				if v, ok := data["slug"].(string); ok && strings.TrimSpace(v) != "" {
					slug = strings.TrimSpace(v)
				} else {
					relative := strings.TrimSuffix(entry.Name(), ".md")
					slug, fileLang = splitEntryLanguage(relative, languages)
					if fileLang == "" {
						fileLang = s.Config.ContentLanguage
					}
				}
				if variants[slug] == nil {
					variants[slug] = map[string]*Item{}
				}
				variants[slug][fileLang] = &Item{
					Slug: slug, Data: data, HTML: renderMarkdown(body), Languages: map[string]bool{},
				}
			}
			items := []*Item{}
			for slug, byLang := range variants {
				item := byLang[lang]
				if item == nil {
					item = byLang[s.Config.ContentLanguage]
				}
				if item == nil {
					for _, candidate := range byLang {
						item = candidate
						break
					}
				}
				_ = slug
				if item == nil {
					continue
				}
				if draft, _ := item.Data["draft"].(bool); draft && !includeDrafts {
					drafts++
					continue
				}
				item.Languages = map[string]bool{}
				for code := range byLang {
					item.Languages[code] = true
				}
				items = append(items, item)
			}
			sort.SliceStable(items, func(i, j int) bool {
				left := itemText(items[i], model.SortBy)
				right := itemText(items[j], model.SortBy)
				if left == right {
					return items[i].Slug < items[j].Slug
				}
				return left < right
			})
			if strings.ToLower(model.Order) != "asc" {
				for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
					items[i], items[j] = items[j], items[i]
				}
			}
			out[name] = &Collection{Name: name, Model: model, Items: items}
		} else {
			out[name] = &Collection{Name: name, Model: model, Items: []*Item{}}
			warnings = append(warnings, "collection `"+name+"`: content directory `"+model.Source+"` does not exist")
		}
		if drafts > 0 {
			word := "entries"
			if drafts == 1 {
				word = "entry"
			}
			warnings = append(warnings, fmt.Sprintf("collection `%s`: skipped %d draft %s (`draft: true`); `cherrygum serve` still shows them", name, drafts, word))
		}
	}
	return out, warnings, nil
}

func (s *Site) collectionItemPath(collection *Collection, item *Item) string {
	path, _ := bindPath(collection.Model.Route, item)
	if path == "" {
		return "/" + collection.Name + "/" + item.Slug
	}
	return path
}

func (s *Site) tagGroups(collection *Collection) []map[string]any {
	order := []string{}
	grouped := map[string][]*Item{}
	for _, item := range collection.Items {
		for _, tag := range itemTags(item) {
			if _, ok := grouped[tag]; !ok {
				order = append(order, tag)
			}
			grouped[tag] = append(grouped[tag], item)
		}
	}
	used := map[string]bool{}
	out := []map[string]any{}
	for _, tag := range order {
		slug := tagSlug(tag)
		candidate := slug
		number := 2
		for used[candidate] {
			candidate = fmt.Sprintf("%s-%d", slug, number)
			number++
		}
		used[candidate] = true
		out = append(out, map[string]any{"name": tag, "slug": candidate, "items": grouped[tag]})
	}
	return out
}

func flattenTable(prefix string, value any, out map[string]string) {
	if table, ok := value.(map[string]any); ok {
		for key, child := range table {
			name := key
			if prefix != "" {
				name = prefix + "." + key
			}
			flattenTable(name, child, out)
		}
		return
	}
	out[prefix] = asString(value)
}

func (s *Site) stringsFor(lang string) map[string]string {
	out := map[string]string{}
	readLocale := func(code string) {
		path := filepath.Join(s.Root, "config", "locales", code+".toml")
		raw, err := parseTOMLFile(path)
		if err != nil {
			return
		}
		flat := map[string]string{}
		flattenTable("", raw, flat)
		for key, value := range flat {
			out[key] = value
		}
	}
	if lang != s.Config.DefaultLanguage {
		readLocale(s.Config.DefaultLanguage)
	}
	readLocale(lang)
	return out
}

func (s *Site) siteJSON(base, lang string) map[string]any {
	return map[string]any{
		"title": s.Config.Title, "description": s.Config.Description, "lang": lang,
		"content_language": s.Config.ContentLanguage, "base_url": base,
		"url": strings.TrimRight(s.Config.URL, "/"),
	}
}

func (s *Site) languagesJSON(logicalPath, current string) []any {
	out := []any{}
	for _, code := range s.languageList() {
		path := s.prefix(code) + logicalPath
		label := languageNames[code]
		if label == "" {
			label = code
		}
		out = append(out, map[string]any{
			"code": code, "label": label, "url": path, "path": path,
			"active": code == current,
		})
	}
	return out
}

func (s *Site) navJSON(active, prefix string) []any {
	out := []any{}
	for _, route := range s.Routes {
		if !route.Nav {
			continue
		}
		title := route.Title
		if title == "" {
			title = titleize(route.Controller)
		}
		out = append(out, map[string]any{
			"title": title, "path": prefix + route.Path, "path_plain": route.Path,
			"url": prefix + route.Path, "active": route.Path == active,
		})
	}
	return out
}

func (s *Site) itemJSON(item *Item, path, lang string) map[string]any {
	data := map[string]any{}
	for key, value := range item.Data {
		data[key] = value
	}
	data["slug"] = item.Slug
	data["url"] = path
	if existing, ok := data["title"]; !ok || existing == nil {
		data["title"] = titleize(item.Slug)
	}
	data["summary"] = summaryOf(item)
	data["translated"] = item.Languages[lang]
	return data
}

func (s *Site) listPages(collection *Collection, route Route, ctrl *Controller, prefix string) []listPage {
	basePath := prefix + route.Path
	if collection == nil {
		return []listPage{{Path: basePath, Template: ctrl.Template, Items: []*Item{}, Page: 1, PageCount: 1, PageURLs: []string{}}}
	}
	model := collection.Model
	items := collection.Items
	perPage := 0
	if model.PerPage > 0 {
		perPage = model.PerPage
	}
	chunks := [][]*Item{}
	if perPage > 0 && len(items) > perPage {
		for i := 0; i < len(items); i += perPage {
			end := i + perPage
			if end > len(items) {
				end = len(items)
			}
			chunks = append(chunks, items[i:end])
		}
	} else {
		chunks = append(chunks, items)
	}
	urls := []string{}
	for number := range chunks {
		if number == 0 {
			urls = append(urls, basePath)
		} else {
			urls = append(urls, fmt.Sprintf("%s/page/%d", basePath, number+1))
		}
	}
	pages := []listPage{}
	for number, chunk := range chunks {
		info := listPage{
			Path: urls[number], Items: chunk, Template: ctrl.Template,
			Page: number + 1, PageCount: len(chunks), PageURLs: urls,
		}
		if number > 0 {
			info.PrevURL = urls[number-1]
		}
		if number+1 < len(chunks) {
			info.NextURL = urls[number+1]
		}
		pages = append(pages, info)
	}
	if model.Tags != "" {
		groups := s.tagGroups(collection)
		if len(groups) > 0 {
			tagPrefix := prefix + model.Tags
			pages = append(pages, listPage{Path: tagPrefix, Template: "pages/tags.html", Items: []*Item{}, Page: 1, PageCount: 1, PageURLs: []string{}})
			for _, group := range groups {
				pages = append(pages, listPage{
					Path: tagPrefix + "/" + asString(group["slug"]),
					Items: group["items"].([]*Item), Template: "pages/tag.html", Tag: asString(group["name"]),
					Page: 1, PageCount: 1, PageURLs: []string{},
				})
			}
		}
	}
	return pages
}

func (s *Site) renderer(base, lang string) *engine {
	stringsCache := s.stringsFor(lang)
	globals := map[string]any{
		"url": Fn(func(args ...any) any {
			target := "/"
			if len(args) > 0 {
				target = asString(args[0])
			}
			return joinURL(base, target)
		}),
		"link_to": Fn(func(args ...any) any {
			label, target := "", "/"
			if len(args) > 0 {
				label = asString(args[0])
			}
			if len(args) > 1 {
				target = asString(args[1])
			}
			return SafeHTML(`<a href="` + escapeHTML(joinURL(base, target)) + `">` + escapeHTML(label) + `</a>`)
		}),
		"t": Fn(func(args ...any) any {
			key := ""
			if len(args) > 0 {
				key = asString(args[0])
			}
			if value, ok := stringsCache[key]; ok {
				return value
			}
			return key
		}),
	}
	return newEngine(filepath.Join(s.Root, "app", "views"), globals)
}

func (s *Site) context(base string, route Route, ctrl *Controller, collection *Collection, item *Item, renderedPath, logicalPath, lang string, info *listPage) (map[string]any, error) {
	title := s.Config.Title
	if item != nil && itemText(item, "title") != "" {
		title = itemText(item, "title")
	} else if route.Title != "" {
		title = route.Title
	}
	description := route.Description
	if description == "" && item != nil {
		description = itemText(item, "summary")
	}
	if description == "" {
		description = s.Config.Description
	}
	selected := []*Item{}
	if info != nil {
		selected = info.Items
	} else if collection != nil {
		selected = collection.Items
	}
	prefix := s.prefix(lang)
	items := []any{}
	if collection != nil {
		for _, entry := range selected {
			items = append(items, s.itemJSON(entry, prefix+s.collectionItemPath(collection, entry), lang))
		}
	}
	tags := []any{}
	if collection != nil && collection.Model.Tags != "" {
		for _, group := range s.tagGroups(collection) {
			list := group["items"].([]*Item)
			tags = append(tags, map[string]any{
				"name": group["name"], "slug": group["slug"],
				"url":   prefix + collection.Model.Tags + "/" + asString(group["slug"]),
				"count": len(list),
			})
		}
	}
	var pagination any
	if info != nil {
		var prev, next any
		if info.PrevURL != "" {
			prev = info.PrevURL
		}
		if info.NextURL != "" {
			next = info.NextURL
		}
		pagination = map[string]any{
			"page": float64(info.Page), "count": float64(info.PageCount),
			"paths": info.PageURLs, "prev": prev, "next": next,
		}
	}
	feed := s.feedCollection()
	contentHTML := ""
	if ctrl.Content != "" {
		path := filepath.Join(s.Root, filepath.FromSlash(ctrl.Content))
		if data, err := os.ReadFile(path); err == nil {
			contentHTML = renderMarkdown(string(data))
		}
	} else if item != nil {
		contentHTML = item.HTML
	}
	var collectionJSON any
	if collection != nil {
		collectionTitle := collection.Model.Title
		if collectionTitle == "" {
			collectionTitle = titleize(collection.Name)
		}
		collectionJSON = map[string]any{
			"name": collection.Name, "title": collectionTitle, "count": len(collection.Items),
		}
	}
	var itemJSON any
	if item != nil {
		itemJSON = s.itemJSON(item, renderedPath, lang)
	}
	feedURL := ""
	if feed != nil {
		feedURL = prefix + "/feed.xml"
	}
	var tag any
	if info != nil && info.Tag != "" {
		tag = info.Tag
	}
	return map[string]any{
		"lang": lang, "content_lang": s.Config.ContentLanguage,
		"translated": lang == s.Config.ContentLanguage || (item != nil && item.Languages[lang]),
		"languages":  s.languagesJSON(logicalPath, lang),
		"site":       s.siteJSON(base, lang),
		"page": map[string]any{
			"title": title, "description": description, "path": renderedPath,
			"path_plain": logicalPath, "url": renderedPath,
		},
		"nav": s.navJSON(route.Path, prefix),
		"items": items, "item": itemJSON,
		"collection": collectionJSON, "content_html": contentHTML,
		"pagination": pagination, "tags": tags,
		"tag": tag, "feed_url": feedURL,
	}, nil
}

func (s *Site) renderRoute(e *engine, base string, route Route, ctrl *Controller, collection *Collection, item *Item, renderedPath, logicalPath, lang string, info *listPage) (string, error) {
	name := ctrl.Template
	if info != nil {
		name = info.Template
	}
	context, err := s.context(base, route, ctrl, collection, item, renderedPath, logicalPath, lang, info)
	if err != nil {
		return "", err
	}
	return e.Render(name, context)
}

func (s *Site) renderAll(base string) ([]Rendered, []string, error) {
	warnings := []string{}
	pages := []Rendered{}
	seen := map[string]bool{}
	for _, lang := range s.languageList() {
		collections, collectionWarnings, err := s.collections(false, lang)
		if err != nil {
			return nil, nil, err
		}
		if lang == s.Config.DefaultLanguage {
			warnings = append(warnings, collectionWarnings...)
		}
		e := s.renderer(base, lang)
		prefix := s.prefix(lang)
		isDefault := lang == s.Config.DefaultLanguage
		for _, route := range s.Routes {
			ctrl := s.Controllers[route.Controller]
			var collection *Collection
			if ctrl != nil && ctrl.Collection != "" {
				collection = collections[ctrl.Collection]
			}
			if ctrl == nil {
				if isDefault {
					warnings = append(warnings, "route `"+route.Path+"` points to the missing controller `app/controllers/"+route.Controller+".toml`; skipped")
				}
				continue
			}
			if ctrl.DynamicOnly {
				if isDefault {
					warnings = append(warnings, "route `"+route.Path+"` is marked `dynamic_only = true`: it is NOT exported to dist/. A static host answers with 404.html for it; `cherrygum serve` still renders it.")
				}
				continue
			}
			if len(routeParams(route.Path)) == 0 {
				for _, info := range s.listPages(collection, route, ctrl, prefix) {
					info := info
					if info.Template != ctrl.Template {
						ok, err := e.hasTemplate(info.Template)
						if err != nil {
							return nil, nil, err
						}
						if !ok {
							if isDefault {
								warnings = append(warnings, "no `app/views/"+info.Template+"` for the tag pages of `"+route.Path+"`; skipped")
							}
							continue
						}
					}
					logical := info.Path
					if prefix != "" {
						logical = strings.TrimPrefix(info.Path, prefix)
					}
					html, err := s.renderRoute(e, base, route, ctrl, collection, nil, info.Path, logical, lang, &info)
					if err != nil {
						return nil, nil, err
					}
					if seen[info.Path] {
						if isDefault {
							warnings = append(warnings, "duplicate output path `"+info.Path+"` ignored")
						}
					} else {
						seen[info.Path] = true
						pages = append(pages, Rendered{Path: info.Path, HTML: html})
					}
				}
			} else if collection == nil {
				if isDefault {
					warnings = append(warnings, "route `"+route.Path+"` has parameters but controller `"+route.Controller+"` has no `collection`, so it cannot be exported statically.")
				}
			} else {
				for _, item := range collection.Items {
					path, missing := bindPath(route.Path, item)
					if path == "" {
						if isDefault {
							warnings = append(warnings, "skipped `"+route.Path+"`: entry `"+item.Slug+"` has no `"+missing+"` value in its front matter")
						}
						continue
					}
					out := prefix + path
					html, err := s.renderRoute(e, base, route, ctrl, collection, item, out, path, lang, nil)
					if err != nil {
						return nil, nil, err
					}
					if seen[out] {
						if isDefault {
							warnings = append(warnings, "duplicate output path `"+out+"` ignored")
						}
					} else {
						seen[out] = true
						pages = append(pages, Rendered{Path: out, HTML: html})
					}
				}
			}
		}
	}
	return pages, warnings, nil
}

func (s *Site) feedCollection() *Collection {
	collections, _, err := s.collections(false, "")
	if err != nil {
		return nil
	}
	for _, name := range s.modelIDs {
		if col := collections[name]; col != nil && col.Model.Feed && len(col.Items) > 0 {
			return col
		}
	}
	return nil
}

func (s *Site) renderFeed(absolute string, collection *Collection) string {
	lines := []string{
		`<?xml version="1.0" encoding="utf-8"?>`,
		`<feed xmlns="http://www.w3.org/2005/Atom">`,
		"  <title>" + escapeHTML(s.Config.Title) + "</title>",
		`  <link href="` + escapeHTML(absolute+"/") + `"/>`,
		`  <link rel="self" href="` + escapeHTML(absolute+"/feed.xml") + `"/>`,
		"  <id>" + escapeHTML(absolute+"/") + "</id>",
		"  <subtitle>" + escapeHTML(s.Config.Description) + "</subtitle>",
	}
	limit := 20
	if len(collection.Items) < limit {
		limit = len(collection.Items)
	}
	updated := "1970-01-01T00:00:00Z"
	if limit > 0 {
		updated = feedTimestamp(itemText(collection.Items[0], "date"))
	}
	lines = append(lines, "  <updated>"+updated+"</updated>")
	for _, item := range collection.Items[:limit] {
		link := absolute + s.collectionItemPath(collection, item)
		title := itemText(item, "title")
		if title == "" {
			title = titleize(item.Slug)
		}
		lines = append(lines,
			"  <entry>",
			"    <title>"+escapeHTML(title)+"</title>",
			`    <link href="`+escapeHTML(link)+`"/>`,
			"    <id>"+escapeHTML(link)+"</id>",
			"    <updated>"+feedTimestamp(itemText(item, "date"))+"</updated>",
			"    <summary>"+escapeHTML(summaryOf(item))+"</summary>",
			"  </entry>",
		)
	}
	lines = append(lines, "</feed>")
	return strings.Join(lines, "\n") + "\n"
}

func (s *Site) renderSitemap(absolute string, pages []Rendered) string {
	lines := []string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`,
	}
	sorted := make([]Rendered, len(pages))
	copy(sorted, pages)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Path < sorted[j].Path })
	for _, page := range sorted {
		lines = append(lines, "  <url><loc>"+escapeHTML(absolute+page.Path)+"</loc></url>")
	}
	lines = append(lines, "</urlset>")
	return strings.Join(lines, "\n") + "\n"
}

func (s *Site) render404(base string) string {
	base = normalizeBase(base)
	lang := s.Config.DefaultLanguage
	e := s.renderer(base, lang)
	context := map[string]any{
		"lang": lang, "content_lang": s.Config.ContentLanguage,
		"translated": lang == s.Config.ContentLanguage,
		"languages":  s.languagesJSON("/404", lang), "site": s.siteJSON(base, lang),
		"page": map[string]any{
			"title": "Page not found", "description": "", "path": "/404",
			"path_plain": "/404", "url": "/404",
		},
		"nav": s.navJSON("", ""), "items": []any{}, "item": nil,
		"collection": nil, "content_html": "", "pagination": nil,
		"tags": []any{}, "tag": nil, "feed_url": "",
	}
	if html, err := e.Render("pages/404.html", context); err == nil {
		return html
	}
	return `<!doctype html><html lang="` + escapeHTML(s.Config.Lang) + `"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width, initial-scale=1">` +
		"<title>Page not found · " + escapeHTML(s.Config.Title) + "</title>" +
		`<link rel="stylesheet" href="` + escapeHTML(joinURL(base, "/assets/style.css")) + `"></head>` +
		`<body><main><h1>Page not found</h1><p>The page you asked for does not exist.</p>` +
		`<p><a href="` + escapeHTML(joinURL(base, "/")) + `">Go home</a></p></main></body></html>`
}

func safeEmit(dist, relative string, data []byte) error {
	if relative == "" || strings.HasPrefix(relative, "/") || strings.HasPrefix(relative, `\`) {
		return fmt.Errorf("refusing to write outside dist/: `%s`", relative)
	}
	for _, part := range strings.Split(filepath.ToSlash(relative), "/") {
		if part == "." || part == ".." {
			return fmt.Errorf("refusing to write outside dist/: `%s`", relative)
		}
	}
	target := filepath.Join(dist, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, data, 0o644)
}

func (s *Site) build(baseArg string) (*Report, error) {
	if baseArg == "" {
		baseArg = s.Config.BaseURL
	}
	base := normalizeBase(baseArg)
	pages, warnings, err := s.renderAll(base)
	if err != nil {
		return nil, err
	}
	dist := filepath.Join(s.Root, "dist")
	if err := os.RemoveAll(dist); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dist, 0o755); err != nil {
		return nil, err
	}
	files := []string{}
	emit := func(relative string, data []byte) error {
		if err := safeEmit(dist, relative, data); err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(relative))
		return nil
	}

	public := filepath.Join(s.Root, "public")
	if info, err := os.Stat(public); err == nil && info.IsDir() {
		err := filepath.WalkDir(public, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if path == public {
				return nil
			}
			// Symlinks are skipped so a link cannot copy a private file.
			if entry.Type()&os.ModeSymlink != 0 {
				if entry.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if entry.IsDir() {
				return nil
			}
			relative, err := filepath.Rel(public, path)
			if err != nil {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			return emit(relative, data)
		})
		if err != nil {
			return nil, err
		}
	}

	for _, page := range pages {
		relative, err := outputPath(page.Path)
		if err != nil {
			return nil, err
		}
		if err := emit(relative, []byte(page.HTML)); err != nil {
			return nil, err
		}
	}
	if err := emit("404.html", []byte(s.render404(base))); err != nil {
		return nil, err
	}
	if err := emit(".nojekyll", []byte{}); err != nil {
		return nil, err
	}
	absolute := strings.TrimRight(s.Config.URL, "/")
	if absolute != "" {
		if err := emit("sitemap.xml", []byte(s.renderSitemap(absolute, pages))); err != nil {
			return nil, err
		}
		robots := "User-agent: *\nAllow: /\n\nSitemap: " + absolute + "/sitemap.xml\n"
		if err := emit("robots.txt", []byte(robots)); err != nil {
			return nil, err
		}
		if feed := s.feedCollection(); feed != nil {
			if err := emit("feed.xml", []byte(s.renderFeed(absolute, feed))); err != nil {
				return nil, err
			}
		}
	}
	rendered := map[string]bool{}
	for _, page := range pages {
		rendered[page.Path] = true
	}
	for _, route := range s.Routes {
		if route.Nav && !rendered[route.Path] {
			warnings = append(warnings, "navigation route `"+route.Path+"` was not rendered; its link will 404")
		}
	}
	sort.Strings(files)
	count := 0
	for _, name := range files {
		if strings.HasSuffix(name, ".html") {
			count++
		}
	}
	return &Report{BaseURL: base, Files: files, Warnings: warnings, Pages: count}, nil
}

func (s *Site) splitLanguage(path string) (string, string) {
	path = normalizeRequest(path)
	trimmed := strings.TrimPrefix(path, "/")
	if slash := strings.Index(trimmed, "/"); slash >= 0 {
		first := trimmed[:slash]
		rest := trimmed[slash:]
		if first != s.Config.DefaultLanguage {
			for _, code := range s.languageList() {
				if code == first {
					return code, rest
				}
			}
		}
	}
	return s.Config.DefaultLanguage, path
}

func (s *Site) renderPage(requestPath, baseURL string) (*Rendered, error) {
	base := normalizeBase(baseURL)
	lang, requested := s.splitLanguage(requestPath)
	e := s.renderer(base, lang)
	collections, _, err := s.collections(true, lang)
	if err != nil {
		return nil, err
	}
	path := normalizeRequest(requested)
	for _, route := range s.Routes {
		ctrl := s.Controllers[route.Controller]
		if ctrl == nil {
			continue
		}
		var collection *Collection
		if ctrl.Collection != "" {
			collection = collections[ctrl.Collection]
		}
		if len(routeParams(route.Path)) == 0 {
			prefix := s.prefix(lang)
			for _, info := range s.listPages(collection, route, ctrl, prefix) {
				info := info
				if normalizeRequest(info.Path) == path {
					logical := info.Path
					if prefix != "" {
						logical = strings.TrimPrefix(info.Path, prefix)
					}
					html, err := s.renderRoute(e, base, route, ctrl, collection, nil, normalizeRequest(requestPath), logical, lang, &info)
					if err != nil {
						return nil, err
					}
					return &Rendered{Path: normalizeRequest(requestPath), HTML: html}, nil
				}
			}
		} else if collection != nil {
			captures := matchPattern(route.Path, path)
			if captures != nil {
				for _, item := range collection.Items {
					matches := true
					for _, capture := range captures {
						if itemField(item, capture[0]) != capture[1] {
							matches = false
							break
						}
					}
					if matches {
						html, err := s.renderRoute(e, base, route, ctrl, collection, item, normalizeRequest(requestPath), path, lang, nil)
						if err != nil {
							return nil, err
						}
						return &Rendered{Path: normalizeRequest(requestPath), HTML: html}, nil
					}
				}
			}
		}
	}
	return nil, nil
}
