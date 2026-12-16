package main

// A small Markdown renderer. It covers what a site entry normally uses:
// headings, paragraphs, lists, quotes, fenced code, links, images, emphasis
// and inline code. Raw HTML is kept as written.

import (
	"regexp"
	"strings"
)

var (
	mdCodeSpan   = regexp.MustCompile("`([^`]+)`")
	mdImage      = regexp.MustCompile(`!\[([^\]]*)\]\(([^\s\)]+)\)`)
	mdLink       = regexp.MustCompile(`\[([^\]]+)\]\(([^\s\)]+)\)`)
	mdBoldStar   = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	mdBoldUnder  = regexp.MustCompile(`__([^_]+)__`)
	mdItalicStar = regexp.MustCompile(`\*([^*]+)\*`)
	mdItalicUnd  = regexp.MustCompile(`_([^_]+)_`)
	mdPlacehold  = regexp.MustCompile("\x00(\\d+)\x00")
	mdFenceOpen  = regexp.MustCompile("^\\s*```(.*)$")
	mdFenceClose = regexp.MustCompile("^\\s*```\\s*$")
	mdHeading    = regexp.MustCompile(`^(#+)\s+(.*)$`)
	mdHR         = regexp.MustCompile(`^\s*(---+|\*\*\*+)\s*$`)
	mdQuote      = regexp.MustCompile(`^\s*>\s?(.*)$`)
	mdUL         = regexp.MustCompile(`^\s*[-*+]\s+(.*)$`)
	mdOL         = regexp.MustCompile(`^\s*\d+\.\s+(.*)$`)
	mdTag        = regexp.MustCompile(`<[^>]+>`)
	mdSpaces     = regexp.MustCompile(`\s+`)
)

func escapeMarkdown(text string) string {
	text = strings.ReplaceAll(text, "&", "&amp;")
	text = strings.ReplaceAll(text, "<", "&lt;")
	text = strings.ReplaceAll(text, ">", "&gt;")
	return text
}

func markdownInline(text string) string {
	codes := []string{}
	text = mdCodeSpan.ReplaceAllStringFunc(text, func(match string) string {
		inner := match[1 : len(match)-1]
		codes = append(codes, "<code>"+escapeMarkdown(inner)+"</code>")
		return "\x00" + itoa(len(codes)-1) + "\x00"
	})
	text = escapeMarkdown(text)
	text = mdImage.ReplaceAllString(text, `<img src="$2" alt="$1">`)
	text = mdLink.ReplaceAllString(text, `<a href="$2">$1</a>`)
	text = mdBoldStar.ReplaceAllString(text, `<strong>$1</strong>`)
	text = mdBoldUnder.ReplaceAllString(text, `<strong>$1</strong>`)
	text = mdItalicStar.ReplaceAllString(text, `<em>$1</em>`)
	text = mdItalicUnd.ReplaceAllString(text, `<em>$1</em>`)
	text = mdPlacehold.ReplaceAllStringFunc(text, func(match string) string {
		sub := mdPlacehold.FindStringSubmatch(match)
		n := atoiSafe(sub[1])
		if n >= 0 && n < len(codes) {
			return codes[n]
		}
		return ""
	})
	return text
}

func renderMarkdown(source string) string {
	lines := strings.Split(strings.ReplaceAll(source, "\r", ""), "\n")
	out := []string{}
	paragraph := []string{}

	flush := func() {
		if len(paragraph) == 0 {
			return
		}
		out = append(out, "<p>"+markdownInline(strings.Join(paragraph, " "))+"</p>")
		paragraph = paragraph[:0]
	}

	index := 0
	for index < len(lines) {
		line := lines[index]
		if strings.TrimSpace(line) == "" {
			flush()
			index++
			continue
		}
		if fence := mdFenceOpen.FindStringSubmatch(line); fence != nil {
			flush()
			language := ""
			if fields := strings.Fields(fence[1]); len(fields) > 0 {
				language = fields[0]
			}
			code := []string{}
			index++
			for index < len(lines) && !mdFenceClose.MatchString(lines[index]) {
				code = append(code, lines[index])
				index++
			}
			index++
			class := ""
			if language != "" {
				class = ` class="language-` + language + `"`
			}
			out = append(out, "<pre><code"+class+">"+escapeMarkdown(strings.Join(code, "\n"))+"</code></pre>")
			continue
		}
		if heading := mdHeading.FindStringSubmatch(line); heading != nil {
			flush()
			size := len(heading[1])
			tag := "h" + itoa(size)
			out = append(out, "<"+tag+">"+markdownInline(heading[2])+"</"+tag+">")
			index++
			continue
		}
		if mdHR.MatchString(line) {
			flush()
			out = append(out, "<hr>")
			index++
			continue
		}
		if mdQuote.MatchString(line) {
			flush()
			quote := []string{}
			for index < len(lines) {
				m := mdQuote.FindStringSubmatch(lines[index])
				if m == nil {
					break
				}
				quote = append(quote, m[1])
				index++
			}
			out = append(out, "<blockquote>"+markdownInline(strings.Join(quote, " "))+"</blockquote>")
			continue
		}
		if mdUL.MatchString(line) {
			flush()
			items := []string{}
			for index < len(lines) {
				m := mdUL.FindStringSubmatch(lines[index])
				if m == nil {
					break
				}
				items = append(items, "<li>"+markdownInline(m[1])+"</li>")
				index++
			}
			out = append(out, "<ul>"+strings.Join(items, "")+"</ul>")
			continue
		}
		if mdOL.MatchString(line) {
			flush()
			items := []string{}
			for index < len(lines) {
				m := mdOL.FindStringSubmatch(lines[index])
				if m == nil {
					break
				}
				items = append(items, "<li>"+markdownInline(m[1])+"</li>")
				index++
			}
			out = append(out, "<ol>"+strings.Join(items, "")+"</ol>")
			continue
		}
		paragraph = append(paragraph, strings.TrimSpace(line))
		index++
	}
	flush()
	return strings.Join(out, "\n")
}

func markdownPlain(html string) string {
	plain := mdTag.ReplaceAllString(html, " ")
	plain = mdSpaces.ReplaceAllString(plain, " ")
	return strings.TrimSpace(plain)
}
