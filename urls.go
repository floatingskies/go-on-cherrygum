package main

import "strings"

func normalizeBase(base string) string {
	base = strings.TrimSpace(base)
	if base == "" || base == "/" {
		return "/"
	}
	if !strings.HasPrefix(base, "/") {
		base = "/" + base
	}
	base = strings.TrimRight(base, "/")
	if base == "" {
		return "/"
	}
	return base
}

func joinURL(base, target string) string {
	if target == "" {
		target = "/"
	}
	lower := strings.ToLower(target)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "//") || strings.HasPrefix(lower, "mailto:") ||
		strings.HasPrefix(lower, "#") {
		return target
	}
	base = normalizeBase(base)
	if base == "/" {
		if strings.HasPrefix(target, "/") {
			return target
		}
		return "/" + target
	}
	if target == "/" {
		return base + "/"
	}
	return base + "/" + strings.TrimLeft(target, "/")
}
