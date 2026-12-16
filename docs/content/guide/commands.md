---
title: "Commands"
order: 3
summary: "init, generate, serve, build and the flags each command takes."
---

## Command list

- `cherrygum init <name> [--force]`: creates a complete project with layout,
  pages, a `posts` collection, starter CSS, assets and CI files.
- `cherrygum generate page <name> [--force]`: creates
  `app/controllers/<name>.toml`, `app/views/pages/<name>.html` and a
  `[[routes]]` entry. Alias: `cherrygum g page <name>`.
- `cherrygum generate collection <name> [--force]`: creates the model,
  `content/<name>/` with a sample entry, index and show views, two controllers
  and two routes. Alias: `cherrygum g collection <name>`.
- `cherrygum serve [-p PORT] [--base-url PATH]`: starts the local preview at
  `http://127.0.0.1:4000`. It is a pure Go server that renders pages on every request, shows drafts and sends the security headers. It renders in memory and does not write `dist/`.
- `cherrygum build [--base-url PATH]`: writes the static site into `dist/`.
  It replaces `dist/` on every run, so a file it no longer produces does not stay behind.
- `cherrygum version`: prints the version.

## Generated files

`cherrygum g page contact` writes:

```
app/controllers/contact.toml
app/views/pages/contact.html
config/routes.toml (one new [[routes]] block)
```

`cherrygum g collection notes` writes:

```
app/models/notes.toml
app/controllers/notes_index.toml
app/controllers/notes_show.toml
app/views/pages/notes.html
app/views/pages/notes_show.html
content/notes/first-notes.md
config/routes.toml (two new [[routes]] blocks)
```

## base_url

The `base_url` value in `config/routes.toml` is the path where the site is
published. Local preview and user pages use `/`. Project pages use
`/<repo>`. You can override it from the command line without editing files:

```bash
cherrygum build --base-url /my-repo
cherrygum serve --base-url /my-repo
```

The helper `url()` prefixes every path with `base_url`. It leaves `https://`,
`mailto:` and `#anchor` targets unchanged.

## Drafts, sitemap and feed

Set `url = "https://user.github.io/my-repo"` in `config/routes.toml` and
`build` writes `dist/sitemap.xml` and `dist/robots.txt`. A model with
`feed = true` also writes `dist/feed.xml` (Atom).

An entry with `draft: true` in its front matter is shown by `serve` and
skipped by `build` with a warning.

A controller with `dynamic_only = true` is skipped by `build` with a warning,
because it cannot be exported as a static page.

## Languages

Set `languages = ["en", "pt"]`, `default_language = "en"` and optionally
`content_language = "en"` in `config/routes.toml`. The default language lives
at `/` and the others at `/pt/`, `/es/` and so on. Create `hello.pt.md` next
to `hello.md` to translate an entry. Interface strings live in
`config/locales/<code>.toml` and are read with `{{ t('key') }}`.
