---
title: "Getting started"
order: 1
summary: "Install Go on Cherrygum, create a site and preview it in three commands."
---

Go on Cherrygum turns Markdown files and small HTML templates into a static site made
of plain HTML, CSS and JavaScript. There is no database and no server to keep
running.

## 1. Install the command

Go 1.22 or newer is required to build the CLI.

```bash
go install github.com/floatingskies/go-on-cherrygum@latest
# or from a clone of this repository:
go build -o cherrygum .
```

The scaffold is embedded in the binary. After installing, the binary is all
you need to create and build sites.

## 2. Create a site

```bash
cherrygum init my-site
cd my-site
cherrygum serve
```

Open <http://127.0.0.1:4000>. The starter site already has a home page, an
about page, a posts collection and a theme that works on phones and in dark
mode.

## 3. Write your first post

Create `content/posts/my-first-post.md`:

```markdown
---
title: "My first post"
date: "2026-02-01"
tags: [notes]
summary: "One line for lists and feeds."
---

Your text here. Markdown works: **bold**, lists, links and code.
```

The file name becomes the address: `/posts/my-first-post`. Reload the preview
to see it.

## 4. Publish

```bash
cherrygum build
```

The site is written into `dist/`. Upload that folder to any static host, or
use the GitHub Pages workflow that comes with the starter site.

## Next pages

- [Project layout](../project-layout/) shows where each file lives.
- [Commands](../commands/) lists every command and flag.
- [Templates](../templates/) explains the variables you can use.
