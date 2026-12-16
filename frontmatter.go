package main

// YAML front matter for the subset a Cherrygum entry uses: `key: value`
// lines with strings, numbers, booleans and one-line arrays.

import (
	"fmt"
	"strconv"
	"strings"
)

func splitFrontMatter(raw string) (map[string]any, string, error) {
	text := strings.TrimPrefix(strings.ReplaceAll(raw, "\r\n", "\n"), "\ufeff")
	head := strings.TrimLeft(text, "\n")
	if !strings.HasPrefix(head, "---") {
		return map[string]any{}, text, nil
	}
	rest := head[3:]
	if !strings.HasPrefix(rest, "\n") {
		return map[string]any{}, text, nil
	}
	rest = rest[1:]
	offset := 0
	for offset <= len(rest) {
		lineEnd := strings.Index(rest[offset:], "\n")
		var line string
		if lineEnd < 0 {
			lineEnd = len(rest)
			line = rest[offset:]
		} else {
			line = rest[offset : offset+lineEnd]
			lineEnd += offset
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "---" || trimmed == "..." {
			block := rest[:offset]
			body := ""
			if lineEnd+1 <= len(rest) {
				body = rest[lineEnd+1:]
			}
			data := map[string]any{}
			for _, rawLine := range strings.Split(block, "\n") {
				clean := strings.TrimRight(rawLine, "\r")
				trimmedLine := strings.TrimSpace(clean)
				if trimmedLine == "" || strings.HasPrefix(trimmedLine, "#") {
					continue
				}
				colon := strings.Index(clean, ":")
				if colon < 0 {
					continue
				}
				key := strings.TrimSpace(clean[:colon])
				value := strings.TrimSpace(clean[colon+1:])
				if key == "" {
					continue
				}
				data[key] = frontMatterValue(value)
			}
			return data, body, nil
		}
		if lineEnd >= len(rest) {
			break
		}
		offset = lineEnd + 1
	}
	return nil, "", fmt.Errorf("unterminated front matter: add a closing `---` line")
}

func frontMatterValue(raw string) any {
	text := strings.TrimSpace(raw)
	if text == "" {
		return ""
	}
	if len(text) >= 2 && text[0] == '"' && text[len(text)-1] == '"' {
		body := text[1 : len(text)-1]
		body = strings.ReplaceAll(body, `\"`, `"`)
		body = strings.ReplaceAll(body, `\n`, "\n")
		body = strings.ReplaceAll(body, `\\`, `\`)
		return body
	}
	if len(text) >= 2 && text[0] == '\'' && text[len(text)-1] == '\'' {
		return text[1 : len(text)-1]
	}
	if text == "true" {
		return true
	}
	if text == "false" {
		return false
	}
	if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
		inner := text[1 : len(text)-1]
		items := []any{}
		for _, part := range strings.Split(inner, ",") {
			item := strings.TrimSpace(part)
			if item != "" {
				items = append(items, frontMatterValue(item))
			}
		}
		return items
	}
	if number, err := strconv.ParseFloat(text, 64); err == nil {
		return number
	}
	return text
}
