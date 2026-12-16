package main

// A small TOML reader for the subset a Cherrygum site uses: keys, quoted
// strings, numbers, booleans, arrays, [tables] and [[array of tables]].

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parseTOMLFile(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseTOML(string(data))
}

func parseTOML(text string) (map[string]any, error) {
	text = strings.TrimPrefix(strings.ReplaceAll(text, "\r\n", "\n"), "\ufeff")
	root := map[string]any{}
	current := root
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(stripTOMLComment(lines[i]))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[[") && strings.HasSuffix(line, "]]") {
			path := strings.TrimSpace(line[2 : len(line)-2])
			parts := strings.Split(path, ".")
			parent := ensureTable(root, parts[:len(parts)-1])
			key := strings.TrimSpace(parts[len(parts)-1])
			arr, _ := parent[key].([]any)
			table := map[string]any{}
			parent[key] = append(arr, table)
			current = table
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			path := strings.TrimSpace(line[1 : len(line)-1])
			current = ensureTable(root, strings.Split(path, "."))
			continue
		}
		eq := indexOutsideQuotes(line, '=')
		if eq < 0 {
			return nil, fmt.Errorf("toml: cannot read line %q", line)
		}
		key := strings.TrimSpace(line[:eq])
		value := strings.TrimSpace(line[eq+1:])
		for strings.HasPrefix(value, "[") && bracketDepth(value) > 0 && i+1 < len(lines) {
			i++
			value += " " + strings.TrimSpace(stripTOMLComment(lines[i]))
		}
		parsed, err := parseTOMLValue(value)
		if err != nil {
			return nil, fmt.Errorf("toml: %s: %w", key, err)
		}
		setDotted(current, key, parsed)
	}
	return root, nil
}

func lastKey(path string) string {
	parts := strings.Split(path, ".")
	return strings.TrimSpace(parts[len(parts)-1])
}

func ensureTable(root map[string]any, parts []string) map[string]any {
	node := root
	for _, raw := range parts {
		part := strings.TrimSpace(raw)
		if part == "" {
			continue
		}
		next, ok := node[part].(map[string]any)
		if !ok {
			next = map[string]any{}
			node[part] = next
		}
		node = next
	}
	return node
}

func setDotted(table map[string]any, key string, value any) {
	parts := strings.Split(key, ".")
	if len(parts) == 1 {
		table[strings.TrimSpace(key)] = value
		return
	}
	parent := ensureTable(table, parts[:len(parts)-1])
	parent[strings.TrimSpace(parts[len(parts)-1])] = value
}

func stripTOMLComment(line string) string {
	var quote rune
	for i, r := range line {
		if quote != 0 {
			if r == quote {
				quote = 0
			}
			continue
		}
		if r == '"' || r == '\'' {
			quote = r
			continue
		}
		if r == '#' {
			return line[:i]
		}
	}
	return line
}

func indexOutsideQuotes(text string, target rune) int {
	var quote rune
	for i, r := range text {
		if quote != 0 {
			if r == quote {
				quote = 0
			}
			continue
		}
		if r == '"' || r == '\'' {
			quote = r
			continue
		}
		if r == target {
			return i
		}
	}
	return -1
}

func bracketDepth(text string) int {
	depth := 0
	var quote rune
	for _, r := range text {
		if quote != 0 {
			if r == quote {
				quote = 0
			}
			continue
		}
		switch r {
		case '"', '\'':
			quote = r
		case '[':
			depth++
		case ']':
			depth--
		}
	}
	return depth
}

func parseTOMLValue(raw string) (any, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return "", nil
	}
	if text[0] == '"' {
		if len(text) < 2 || text[len(text)-1] != '"' {
			return nil, fmt.Errorf("unterminated string")
		}
		unquoted, err := strconv.Unquote(text)
		if err != nil {
			return nil, err
		}
		return unquoted, nil
	}
	if text[0] == '\'' {
		if len(text) < 2 || text[len(text)-1] != '\'' {
			return nil, fmt.Errorf("unterminated string")
		}
		return text[1 : len(text)-1], nil
	}
	if text[0] == '[' {
		if text[len(text)-1] != ']' {
			return nil, fmt.Errorf("unterminated array")
		}
		inner := strings.TrimSpace(text[1 : len(text)-1])
		if inner == "" {
			return []any{}, nil
		}
		items := []any{}
		for _, part := range splitOutsideQuotes(inner, ',') {
			item := strings.TrimSpace(part)
			if item == "" || strings.HasPrefix(item, "#") {
				continue
			}
			value, err := parseTOMLValue(item)
			if err != nil {
				return nil, err
			}
			items = append(items, value)
		}
		return items, nil
	}
	if text == "true" {
		return true, nil
	}
	if text == "false" {
		return false, nil
	}
	if number, err := strconv.ParseFloat(strings.ReplaceAll(text, "_", ""), 64); err == nil {
		return number, nil
	}
	// Dates and bare words are kept as text.
	return text, nil
}

func splitOutsideQuotes(text string, sep rune) []string {
	var out []string
	var quote rune
	depth := 0
	start := 0
	for i, r := range text {
		if quote != 0 {
			if r == quote {
				quote = 0
			}
			continue
		}
		switch r {
		case '"', '\'':
			quote = r
		case '[', '{':
			depth++
		case ']', '}':
			depth--
		default:
			if r == sep && depth == 0 {
				out = append(out, text[start:i])
				start = i + 1
			}
		}
	}
	out = append(out, text[start:])
	return out
}
