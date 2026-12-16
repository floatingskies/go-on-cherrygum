package main

// Development server. It listens on loopback, renders pages with drafts,
// serves files from public/ and sends the same security headers on every
// response. Only GET and HEAD are accepted.

import (
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type headerPair struct{ name, value string }

var securityHeaders = []headerPair{
	{"X-Content-Type-Options", "nosniff"},
	{"Referrer-Policy", "no-referrer"},
	{"X-Frame-Options", "SAMEORIGIN"},
	{"Cache-Control", "no-store"},
	{"Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'; manifest-src 'self'; media-src 'self'; worker-src 'none'"},
	{"Cross-Origin-Opener-Policy", "same-origin"},
	{"Cross-Origin-Resource-Policy", "same-origin"},
	{"Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()"},
	{"X-Permitted-Cross-Domain-Policies", "none"},
}

// Accept only loopback host names, so another site cannot reach the preview
// server through DNS rebinding.
func hostAllowed(value string) bool {
	host := strings.ToLower(strings.TrimSpace(value))
	if host == "" {
		return false
	}
	var name string
	if strings.HasPrefix(host, "[") {
		if end := strings.Index(host, "]"); end != -1 {
			name = host[1:end]
		} else {
			name = host
		}
	} else if colon := strings.LastIndex(host, ":"); colon != -1 {
		name = host[:colon]
	} else {
		name = host
	}
	return name == "127.0.0.1" || name == "localhost" || name == "::1"
}

type previewHandler struct {
	site *Site
	base string
}

func (h *previewHandler) write(w http.ResponseWriter, r *http.Request, status int, contentType string, body []byte, head bool, extra ...headerPair) {
	for _, header := range securityHeaders {
		w.Header().Set(header.name, header.value)
	}
	w.Header().Set("Content-Type", contentType)
	for _, header := range extra {
		w.Header().Set(header.name, header.value)
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	if !head {
		_, _ = w.Write(body)
	}
	fmt.Printf("%s %s -> %d\n", r.Method, r.URL.Path, status)
}

func contentTypeFor(path string) string {
	if value := mime.TypeByExtension(strings.ToLower(filepath.Ext(path))); value != "" {
		return value
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".css":
		return "text/css; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".xml":
		return "application/xml"
	case ".txt":
		return "text/plain; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	}
	return "application/octet-stream"
}

func safePublicFile(public, requestPath string) (string, bool) {
	relative := strings.TrimPrefix(requestPath, "/")
	if relative == "" {
		return "", false
	}
	for _, part := range strings.Split(relative, "/") {
		if part == "" || part == "." || part == ".." || strings.HasPrefix(part, ".") {
			return "", false
		}
	}
	candidate := filepath.Join(public, filepath.FromSlash(relative))
	info, err := os.Lstat(candidate)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return "", false
	}
	resolved, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return "", false
	}
	rootReal, err := filepath.EvalSymlinks(public)
	if err != nil {
		return "", false
	}
	if resolved != rootReal && !strings.HasPrefix(resolved, rootReal+string(os.PathSeparator)) {
		return "", false
	}
	return resolved, true
}

func (h *previewHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	head := r.Method == http.MethodHead
	if !hostAllowed(r.Host) {
		h.write(w, r, http.StatusBadRequest, "text/plain; charset=utf-8", []byte("bad request\n"), head)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		h.write(w, r, http.StatusMethodNotAllowed, "text/plain; charset=utf-8", []byte("method not allowed\n"), false, headerPair{"Allow", "GET, HEAD"})
		return
	}
	rawPath := r.URL.Path
	if rawPath == "" {
		rawPath = "/"
	}
	if strings.ContainsRune(rawPath, '\x00') {
		h.write(w, r, http.StatusBadRequest, "text/plain; charset=utf-8", []byte("bad request\n"), head)
		return
	}
	for _, part := range strings.Split(rawPath, "/") {
		if part == ".." || part == "." {
			h.write(w, r, http.StatusNotFound, "text/plain; charset=utf-8", []byte("not found\n"), head)
			return
		}
	}
	path := rawPath
	if h.base != "/" {
		if path == h.base {
			path = "/"
		} else if strings.HasPrefix(path, h.base+"/") {
			path = strings.TrimPrefix(path, h.base)
		} else {
			h.write(w, r, http.StatusNotFound, "text/html; charset=utf-8", []byte(h.site.render404(h.base)), head)
			return
		}
	}

	public := filepath.Join(h.site.Root, "public")
	if file, ok := safePublicFile(public, path); ok {
		data, err := os.ReadFile(file)
		if err == nil {
			h.write(w, r, http.StatusOK, contentTypeFor(file), data, head)
			return
		}
	}

	pagePath := path
	if pagePath != "/" {
		pagePath = strings.TrimSuffix(pagePath, "/index.html")
		pagePath = strings.TrimSuffix(pagePath, "/")
		if pagePath == "" {
			pagePath = "/"
		}
	}
	rendered, err := h.site.renderPage(pagePath, h.base)
	if err != nil {
		message := "error: " + err.Error() + "\n"
		h.write(w, r, http.StatusInternalServerError, "text/plain; charset=utf-8", []byte(message), head)
		return
	}
	if rendered != nil {
		h.write(w, r, http.StatusOK, "text/html; charset=utf-8", []byte(rendered.HTML), head)
		return
	}
	h.write(w, r, http.StatusNotFound, "text/html; charset=utf-8", []byte(h.site.render404(h.base)), head)
}

func serveSite(root string, port int, baseOverride string) error {
	site, err := loadSite(root)
	if err != nil {
		return err
	}
	base := site.Config.BaseURL
	if baseOverride != "" {
		base = baseOverride
	}
	base = normalizeBase(base)
	if port <= 0 || port > 65535 {
		return fmt.Errorf("invalid port %d", port)
	}
	address := fmt.Sprintf("127.0.0.1:%d", port)
	preview := &previewHandler{site: site, base: base}
	fmt.Printf("Cherrygum preview for %s\n", site.Config.Title)
	fmt.Printf("  Local: http://%s%s/\n", address, strings.TrimRight(base, "/"))
	fmt.Printf("  Drafts are shown here and left out of `cherrygum build`.\n")
	fmt.Printf("Press Ctrl+C to stop.\n")
	server := &http.Server{Addr: address, Handler: preview}
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("cannot start preview on %s: %v", address, err)
	}
	return nil
}
