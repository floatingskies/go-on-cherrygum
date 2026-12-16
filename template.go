package main

// A small Jinja-style template engine: {{ value }}, {% if %}, {% for %},
// {% block %}, {% extends %} and {% include %}. It supports the filters the
// scaffold uses (`safe`, `default`, `upper`, `lower`, `trim`) and the globals
// `url`, `link_to` and `t`. Unknown syntax is reported with the template name.

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
)

type SafeHTML string

type Fn func(args ...any) any

type template struct {
	name    string
	nodes   []tnode
	extends string
	blocks  map[string][]tnode
}

type tnode any

type textNode struct{ text string }
type varNode struct{ code string }
type blockNode struct {
	name string
	body []tnode
}
type includeNode struct{ name string }
type forNode struct {
	names    []string
	expr     string
	body     []tnode
	elseBody []tnode
}
type ifBranch struct {
	cond string
	body []tnode
}
type ifNode struct {
	branches []ifBranch
	elseBody []tnode
}
type setNode struct{ name, expr string }

type ttoken struct {
	typ  string // text, var, tag
	code string
}

func escapeHTML(text string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;",
	)
	return replacer.Replace(text)
}

func trimSpace(text string) string { return strings.TrimSpace(text) }

// ------------------------------------------------------------------ lexer

func lexTemplate(source string) []ttoken {
	tokens := []ttoken{}
	position := 0
	length := len(source)
	for position < length {
		rest := source[position:]
		varAt := strings.Index(rest, "{{")
		tagAt := strings.Index(rest, "{%")
		kind := ""
		start := -1
		if varAt >= 0 && (tagAt < 0 || varAt <= tagAt) {
			kind, start = "var", position+varAt
		} else if tagAt >= 0 {
			kind, start = "tag", position+tagAt
		} else {
			tokens = append(tokens, ttoken{"text", source[position:]})
			break
		}
		if start > position {
			tokens = append(tokens, ttoken{"text", source[position:start]})
		}
		closeMark := "}}"
		if kind == "tag" {
			closeMark = "%}"
		}
		finishRel := strings.Index(source[start+2:], closeMark)
		if finishRel < 0 {
			tokens = append(tokens, ttoken{"text", source[start:]})
			break
		}
		finish := start + 2 + finishRel
		code := source[start+2 : finish]
		leftTrim, rightTrim := false, false
		if strings.HasPrefix(code, "-") {
			leftTrim = true
			code = code[1:]
		}
		if strings.HasSuffix(code, "-") {
			rightTrim = true
			code = code[:len(code)-1]
		}
		if leftTrim && len(tokens) > 0 && tokens[len(tokens)-1].typ == "text" {
			tokens[len(tokens)-1].code = strings.TrimRight(tokens[len(tokens)-1].code, " \t\r\n")
		}
		trimmed := trimSpace(code)
		next := finish + 2
		if kind == "tag" && trimmed == "raw" {
			// Everything up to {% endraw %} is plain text.
			endMarker := "{% endraw %}"
			restAfter := source[next:]
			endAt := strings.Index(restAfter, endMarker)
			if endAt < 0 {
				tokens = append(tokens, ttoken{"text", restAfter})
				position = length
				continue
			}
			tokens = append(tokens, ttoken{"text", restAfter[:endAt]})
			position = next + endAt + len(endMarker)
			continue
		}
		tokens = append(tokens, ttoken{kind, trimmed})
		if rightTrim {
			for next < length && (source[next] == ' ' || source[next] == '\t' || source[next] == '\r' || source[next] == '\n') {
				next++
			}
		}
		position = next
	}
	return tokens
}

// ------------------------------------------------------------------ parser

type tparser struct {
	tokens  []ttoken
	pos     int
	extends string
	blocks  map[string][]tnode
}

func parseTemplate(source string) (tpl *template, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			tpl = nil
			if e, ok := recovered.(error); ok {
				err = e
			} else {
				err = fmt.Errorf("%v", recovered)
			}
		}
	}()
	p := &tparser{tokens: lexTemplate(source), blocks: map[string][]tnode{}}
	nodes, stop, _ := p.parseNodes(nil)
	if stop != "" {
		return nil, fmt.Errorf("unexpected `%s`", stop)
	}
	return &template{nodes: nodes, extends: p.extends, blocks: p.blocks}, nil
}

func quoteArg(rest string) string {
	for _, quote := range []string{`"`, `'`} {
		first := strings.Index(rest, quote)
		if first < 0 {
			continue
		}
		second := strings.Index(rest[first+1:], quote)
		if second >= 0 {
			return rest[first+1 : first+1+second]
		}
	}
	return trimSpace(rest)
}

func (p *tparser) parseNodes(stops map[string]bool) ([]tnode, string, string) {
	nodes := []tnode{}
	for p.pos < len(p.tokens) {
		token := p.tokens[p.pos]
		if token.typ == "text" {
			nodes = append(nodes, textNode{token.code})
			p.pos++
			continue
		}
		if token.typ == "var" {
			nodes = append(nodes, varNode{token.code})
			p.pos++
			continue
		}
		fields := strings.SplitN(token.code, " ", 2)
		name := fields[0]
		rest := ""
		if len(fields) > 1 {
			rest = trimSpace(strings.TrimPrefix(token.code, name))
		}
		if stops != nil && stops[name] {
			p.pos++
			return nodes, name, rest
		}
		p.pos++
		switch name {
		case "extends":
			p.extends = quoteArg(rest)
		case "block":
			blockName := strings.Fields(rest)[0]
			body, stop, _ := p.parseNodes(map[string]bool{"endblock": true})
			if stop != "endblock" {
				panic(fmt.Errorf("block `%s` has no end", blockName))
			}
			nodes = append(nodes, blockNode{blockName, body})
			p.blocks[blockName] = body
		case "include":
			nodes = append(nodes, includeNode{quoteArg(rest)})
		case "for":
			parts := strings.SplitN(rest, " in ", 2)
			if len(parts) != 2 {
				panic(fmt.Errorf("for needs `for x in list`"))
			}
			names := []string{}
			for _, name := range strings.FieldsFunc(parts[0], func(r rune) bool {
				return r == ',' || r == ' ' || r == '\t'
			}) {
				names = append(names, name)
			}
			body, stop, stopRest := p.parseNodes(map[string]bool{"else": true, "endfor": true})
			var elseBody []tnode
			if stop == "else" {
				elseBody, stop, _ = p.parseNodes(map[string]bool{"endfor": true})
			}
			if stop != "endfor" {
				panic(fmt.Errorf("for has no endfor"))
			}
			_ = stopRest
			nodes = append(nodes, forNode{names, trimSpace(parts[1]), body, elseBody})
		case "if":
			branches := []ifBranch{}
			condition := rest
			body, stop, stopRest := p.parseNodes(map[string]bool{"elif": true, "else": true, "endif": true})
			branches = append(branches, ifBranch{condition, body})
			for stop == "elif" {
				condition = stopRest
				body, stop, stopRest = p.parseNodes(map[string]bool{"elif": true, "else": true, "endif": true})
				branches = append(branches, ifBranch{condition, body})
			}
			var elseBody []tnode
			if stop == "else" {
				elseBody, stop, _ = p.parseNodes(map[string]bool{"endif": true})
			}
			if stop != "endif" {
				panic(fmt.Errorf("if has no endif"))
			}
			nodes = append(nodes, ifNode{branches, elseBody})
		case "set":
			eq := strings.Index(rest, "=")
			if eq > 0 {
				nodes = append(nodes, setNode{trimSpace(rest[:eq]), trimSpace(rest[eq+1:])})
			}
		default:
			panic(fmt.Errorf("unknown tag `%s`", name))
		}
	}
	return nodes, "", ""
}

// ------------------------------------------------------------------ expressions

type etok struct {
	typ string // string, number, name, op
	val string
}

func tokenizeExpression(text string) []etok {
	tokens := []etok{}
	i := 0
	for i < len(text) {
		ch := text[i]
		switch {
		case ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r':
			i++
		case ch == '"' || ch == '\'':
			quote := ch
			i++
			var b strings.Builder
			for i < len(text) {
				c := text[i]
				if c == '\\' && i+1 < len(text) {
					next := text[i+1]
					if next == 'n' {
						b.WriteByte('\n')
					} else {
						b.WriteByte(next)
					}
					i += 2
					continue
				}
				if c == quote {
					break
				}
				b.WriteByte(c)
				i++
			}
			i++
			tokens = append(tokens, etok{"string", b.String()})
		case ch >= '0' && ch <= '9':
			start := i
			for i < len(text) && ((text[i] >= '0' && text[i] <= '9') || text[i] == '.') {
				i++
			}
			tokens = append(tokens, etok{"number", text[start:i]})
		case isNameStart(ch):
			start := i
			for i < len(text) && isNameChar(text[i]) {
				i++
			}
			tokens = append(tokens, etok{"name", text[start:i]})
		default:
			if i+1 < len(text) {
				two := text[i : i+2]
				if two == "==" || two == "!=" || two == "~=" || two == ">=" || two == "<=" {
					tokens = append(tokens, etok{"op", two})
					i += 2
					continue
				}
			}
			tokens = append(tokens, etok{"op", string(ch)})
			i++
		}
	}
	return tokens
}

func isNameStart(ch byte) bool {
	return ch == '_' || (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func isNameChar(ch byte) bool {
	return isNameStart(ch) || (ch >= '0' && ch <= '9')
}

type scope struct {
	vars    map[string]any
	parent  *scope
	globals map[string]any
}

func newScope(context map[string]any, globals map[string]any) *scope {
	vars := map[string]any{}
	for key, value := range context {
		vars[key] = value
	}
	return &scope{vars: vars, globals: globals}
}

func (s *scope) lookup(name string) (any, bool) {
	for current := s; current != nil; current = current.parent {
		if value, ok := current.vars[name]; ok {
			return value, true
		}
	}
	if s.globals != nil {
		value, ok := s.globals[name]
		return value, ok
	}
	return nil, false
}

func childScope(parent *scope) *scope {
	return &scope{vars: map[string]any{}, parent: parent, globals: parent.globals}
}

func truthy(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case bool:
		return v
	case string:
		return v != ""
	case []any:
		return len(v) > 0
	case map[string]any:
		return len(v) > 0
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		return rv.Len() > 0
	case reflect.Pointer, reflect.Interface:
		return !rv.IsNil()
	}
	return true
}

func getField(value any, name string) any {
	if value == nil {
		return nil
	}
	if m, ok := value.(map[string]any); ok {
		return m[name]
	}
	rv := reflect.ValueOf(value)
	for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return nil
		}
		rv = rv.Elem()
	}
	if rv.Kind() == reflect.Map && rv.Type().Key().Kind() == reflect.String {
		got := rv.MapIndex(reflect.ValueOf(name).Convert(rv.Type().Key()))
		if got.IsValid() {
			return got.Interface()
		}
	}
	return nil
}

type exprParser struct {
	tokens []etok
	pos    int
	scope  *scope
}

func (p *exprParser) peek() (etok, bool) {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos], true
	}
	return etok{}, false
}

func (p *exprParser) take() etok {
	t := p.tokens[p.pos]
	p.pos++
	return t
}

func (p *exprParser) accept(value string) bool {
	t, ok := p.peek()
	if ok && (t.typ == "op" || t.typ == "name") && t.val == value {
		p.pos++
		return true
	}
	return false
}

func (p *exprParser) parseOr() any {
	value := p.parseAnd()
	for p.accept("or") {
		right := p.parseAnd()
		if truthy(value) {
			// keep value
		} else {
			value = right
		}
	}
	return value
}

func (p *exprParser) parseAnd() any {
	value := p.parseNot()
	for p.accept("and") {
		right := p.parseNot()
		if truthy(value) {
			value = right
		}
	}
	return value
}

func (p *exprParser) parseNot() any {
	if p.accept("not") {
		return !truthy(p.parseNot())
	}
	return p.parseCompare()
}

func (p *exprParser) parseCompare() any {
	value := p.parsePrimary()
	t, ok := p.peek()
	if ok && t.typ == "op" {
		switch t.val {
		case "==", "!=", "~=", ">", "<", ">=", "<=":
			p.take()
			right := p.parsePrimary()
			switch t.val {
			case "==":
				return valuesEqual(value, right)
			case "!=", "~=":
				return !valuesEqual(value, right)
			}
			left, _ := asFloat(value)
			other, _ := asFloat(right)
			switch t.val {
			case ">":
				return left > other
			case "<":
				return left < other
			case ">=":
				return left >= other
			case "<=":
				return left <= other
			}
		}
	}
	return value
}

func valuesEqual(a, b any) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	af, aok := asFloat(a)
	bf, bok := asFloat(b)
	_, aIsString := a.(string)
	_, bIsString := b.(string)
	if aok && bok && !aIsString && !bIsString {
		return af == bf
	}
	return reflect.DeepEqual(a, b)
}

func (p *exprParser) parsePrimary() any {
	t, ok := p.peek()
	if !ok {
		return nil
	}
	switch t.typ {
	case "string":
		p.take()
		return t.val
	case "number":
		p.take()
		n, _ := strconv.ParseFloat(t.val, 64)
		return n
	case "op":
		if t.val == "(" {
			p.take()
			value := p.parseOr()
			p.accept(")")
			return value
		}
		if t.val == "-" {
			p.take()
			n, _ := asFloat(p.parsePrimary())
			return -n
		}
	}
	if t.typ == "name" {
		p.take()
		name := t.val
		switch name {
		case "true":
			return true
		case "false":
			return false
		case "nil", "none":
			return nil
		}
		if next, ok := p.peek(); ok && next.typ == "op" && next.val == "(" {
			p.take()
			args := []any{}
			if next, ok := p.peek(); !ok || next.typ != "op" || next.val != ")" {
				for {
					args = append(args, p.parseOr())
					if !p.accept(",") {
						break
					}
				}
			}
			p.accept(")")
			fn, _ := p.scope.lookup(name)
			if callable, ok := fn.(Fn); ok {
				return callable(args...)
			}
			return nil
		}
		value, _ := p.scope.lookup(name)
		for {
			next, ok := p.peek()
			if !ok || next.typ != "op" || next.val != "." {
				break
			}
			p.take()
			field, ok := p.peek()
			if !ok {
				break
			}
			p.take()
			value = getField(value, field.val)
		}
		return value
	}
	p.take()
	return nil
}

func evaluateExpression(text string, s *scope) any {
	p := &exprParser{tokens: tokenizeExpression(text), scope: s}
	return p.parseOr()
}

// Split at a pipe that is not inside a string.
func splitFilters(text string) []string {
	pieces := []string{}
	var current strings.Builder
	var quote byte
	for i := 0; i < len(text); i++ {
		ch := text[i]
		if quote != 0 {
			current.WriteByte(ch)
			if ch == quote {
				quote = 0
			}
		} else if ch == '"' || ch == '\'' {
			quote = ch
			current.WriteByte(ch)
		} else if ch == '|' {
			pieces = append(pieces, current.String())
			current.Reset()
		} else {
			current.WriteByte(ch)
		}
	}
	pieces = append(pieces, current.String())
	return pieces
}

func applyFilters(text string, s *scope) any {
	pieces := splitFilters(text)
	value := evaluateExpression(trimSpace(pieces[0]), s)
	for _, raw := range pieces[1:] {
		filter := trimSpace(raw)
		name := filter
		argument := ""
		if open := strings.Index(filter, "("); open > 0 && strings.HasSuffix(filter, ")") {
			name = trimSpace(filter[:open])
			argument = filter[open+1 : len(filter)-1]
		}
		switch name {
		case "safe":
			value = SafeHTML(asString(value))
		case "default":
			if value == nil || value == "" {
				value = evaluateExpression(argument, s)
				if value == nil {
					value = ""
				}
			}
		case "upper":
			value = strings.ToUpper(asString(value))
		case "lower":
			value = strings.ToLower(asString(value))
		case "trim":
			value = trimSpace(asString(value))
		}
	}
	return value
}

func toHTML(value any) string {
	switch v := value.(type) {
	case SafeHTML:
		return string(v)
	case nil:
		return ""
	case bool:
		if v {
			return "true"
		}
		return ""
	case string:
		return escapeHTML(v)
	case float64:
		return formatNumber(v)
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	default:
		return escapeHTML(fmt.Sprint(v))
	}
}

// ------------------------------------------------------------------ renderer

type engine struct {
	root    string
	globals map[string]any
	cache   map[string]*template
}

func newEngine(root string, globals map[string]any) *engine {
	return &engine{root: root, globals: globals, cache: map[string]*template{}}
}

func (e *engine) load(name string) (*template, error) {
	if cached, ok := e.cache[name]; ok {
		return cached, nil
	}
	path := filepath.Join(e.root, filepath.FromSlash(name))
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("view `%s` not found", name)
	}
	parsed, err := parseTemplate(string(data))
	if err != nil {
		return nil, fmt.Errorf("cannot render `%s`: %v", name, err)
	}
	parsed.name = name
	e.cache[name] = parsed
	return parsed, nil
}

func (e *engine) hasTemplate(name string) (bool, error) {
	path := filepath.Join(e.root, filepath.FromSlash(name))
	if _, err := os.Stat(path); err != nil {
		return false, nil
	}
	_, err := e.load(name)
	if err != nil {
		return false, err
	}
	return true, nil
}

func toList(value any) []any {
	if value == nil {
		return nil
	}
	if list, ok := value.([]any); ok {
		return list
	}
	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
		out := make([]any, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			out[i] = rv.Index(i).Interface()
		}
		return out
	}
	return nil
}

func (e *engine) renderNodes(nodes []tnode, s *scope, overrides map[string][]tnode) string {
	var out strings.Builder
	for _, raw := range nodes {
		switch n := raw.(type) {
		case textNode:
			out.WriteString(n.text)
		case varNode:
			out.WriteString(toHTML(applyFilters(n.code, s)))
		case includeNode:
			included, err := e.load(n.name)
			if err != nil {
				panic(err)
			}
			out.WriteString(e.renderNodes(included.nodes, s, overrides))
		case blockNode:
			body, ok := overrides[n.name]
			if !ok {
				body = n.body
			}
			out.WriteString(e.renderNodes(body, s, overrides))
		case ifNode:
			rendered := false
			for _, branch := range n.branches {
				if truthy(evaluateExpression(branch.cond, s)) {
					out.WriteString(e.renderNodes(branch.body, s, overrides))
					rendered = true
					break
				}
			}
			if !rendered && n.elseBody != nil {
				out.WriteString(e.renderNodes(n.elseBody, s, overrides))
			}
		case forNode:
			list := toList(evaluateExpression(n.expr, s))
			if len(list) == 0 {
				if n.elseBody != nil {
					out.WriteString(e.renderNodes(n.elseBody, s, overrides))
				}
				continue
			}
			for index, item := range list {
				child := childScope(s)
				if len(n.names) > 1 {
					if row := toList(item); row != nil {
						for i, name := range n.names {
							if i < len(row) {
								child.vars[name] = row[i]
							}
						}
					}
				} else if len(n.names) == 1 {
					child.vars[n.names[0]] = item
				}
				child.vars["loop"] = map[string]any{
					"index": float64(index + 1), "index0": float64(index),
					"first": index == 0, "last": index == len(list)-1,
					"length": float64(len(list)),
				}
				out.WriteString(e.renderNodes(n.body, child, overrides))
			}
		case setNode:
			s.vars[n.name] = evaluateExpression(n.expr, s)
		}
	}
	return out.String()
}

func (e *engine) Render(name string, context map[string]any) (result string, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			if e2, ok := recovered.(error); ok {
				err = e2
			} else {
				err = fmt.Errorf("cannot render `%s`: %v", name, recovered)
			}
			if err != nil && !strings.HasPrefix(err.Error(), "cannot render `") {
				err = fmt.Errorf("cannot render `%s`: %v", name, err)
			}
		}
	}()
	root, err := e.load(name)
	if err != nil {
		return "", err
	}
	chain := []*template{}
	seen := map[string]bool{}
	current := root
	for current != nil {
		if seen[current.name] {
			return "", fmt.Errorf("cannot render `%s`: template inheritance loops at `%s`", name, current.name)
		}
		seen[current.name] = true
		chain = append([]*template{current}, chain...)
		if current.extends != "" {
			parent, err := e.load(current.extends)
			if err != nil {
				return "", err
			}
			current = parent
		} else {
			current = nil
		}
	}
	overrides := map[string][]tnode{}
	for _, layer := range chain {
		for blockName, body := range layer.blocks {
			overrides[blockName] = body
		}
	}
	s := newScope(context, e.globals)
	return e.renderNodes(chain[0].nodes, s, overrides), nil
}
