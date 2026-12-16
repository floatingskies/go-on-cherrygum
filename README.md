# Go on Cherrygum

Documentation: https://floatingskies.github.io/go-on-cherrygum/ (built with Go on Cherrygum itself).

A small framework and static site generator written in Go. You write
Markdown and small HTML templates, and it turns them into a fast static site
made of plain HTML, CSS and JavaScript.

There is no database and no server to keep running. You install one command,
create a project, edit files and build. The result goes to GitHub Pages,
GitLab Pages or any folder that serves files.

It is part of the Trails and Rush family, next to
[Python on Trails](https://github.com/floatingskies/python-on-trails),
[Rust on Rush](https://github.com/floatingskies/rust-on-rush),
[Lua on Moonstone](https://github.com/floatingskies/lua-on-moonstone) and
[Go on Cherrygum](https://github.com/floatingskies/go-on-cherrygum). All four
share the same folder layout, TOML config, template tags and commands, so what
you learn here works in the other three.

## If you are new, start here

1. Install the CLI (see [Install](#install)).
2. Create a site and open it in your browser:

   ```bash
   cherrygum init my-site
   cd my-site
   cherrygum serve
   ```

   Open <http://127.0.0.1:4000>.

3. Write a post. Create `content/posts/my-first-day.md`:

   ```markdown
   ---
   title: "My first day"
   date: "2026-02-01"
   tags: [notes]
   summary: "A short line that appears in lists."
   ---

   Your text goes here. Markdown works: **bold**, lists, links and code.
   ```

4. Save the file and reload the page. The post is at `/posts/my-first-day`.
5. Build and publish:

   ```bash
   cherrygum build
   ```

   Upload the `dist/` folder anywhere, or push to GitHub or GitLab and let the
   included pipeline publish it.

You do not need a special editor, an extension or an AI assistant. Any text
editor works, and the command above is everything the tool needs.

## Install

```bash
cd go-on-cherrygum
go build -o cherrygum .
install -m755 cherrygum /usr/local/bin/cherrygum   # with the needed permissions
# or install into your Go bin folder:
go install github.com/floatingskies/go-on-cherrygum@latest
```

The scaffold is embedded in the binary. Once `cherrygum` is installed, you do
not need the source folder or Go to create and build sites.

Requirements: Go 1.22 or newer to build the CLI. The built binary has no runtime dependencies.. Current version: **1.0.0** (see
[`CHANGELOG.md`](CHANGELOG.md)).

## What you do as the programmer

| I want to... | Do this |
| --- | --- |
| Write a post | Create `content/posts/my-post.md` with front matter at the top. The file name becomes the URL. |
| Add a static page | Run `cherrygum g page contact`, edit `app/views/pages/contact.html`. Put long text in `content/pages/contact.md` and point the controller at it. |
| Add a list of things (notes, projects, books) | Run `cherrygum g collection notes`. It creates the model, the views, two controllers, two routes and a sample entry. |
| Change the address of a post | Add `slug: "my-address"` to the front matter. It wins over the file name. |
| Change the look | Open `public/assets/style.css`. Change the color variables at the top. The whole site follows. |
| Add translations | Add `languages = ["en", "pt"]` to `config/routes.toml`, create `hello.pt.md` next to `hello.md` and add `config/locales/pt.toml`. |
| Hide a post while writing | Add `draft: true` to the front matter. `serve` shows it, `build` skips it with a warning. |
| Publish | Run `cherrygum build` and upload `dist/`. |

## Commands

| Command | What it does |
| --- | --- |
| `cherrygum init <name> [--force]` | Creates a complete project: layout, pages, a `posts` collection, starter CSS, assets and CI files. |
| `cherrygum generate page <name>` (alias `cherrygum g page`) | Creates the controller, the view and the route for `/<name>`. |
| `cherrygum generate collection <name>` (alias `cherrygum g collection`) | Creates the model, the content folder with a sample entry, index and show views, two controllers and two routes. |
| `cherrygum serve [-p PORT] [--base-url /subpath]` | Starts the local preview at `http://127.0.0.1:4000`. A pure Go server that renders pages on every request, shows drafts and sends the security headers. |
| `cherrygum build [--base-url /subpath]` | Writes the static site into `dist/` with clean URLs, `404.html`, `.nojekyll`, `sitemap.xml`, `robots.txt` and `feed.xml` when configured. |
| `cherrygum version` | Prints the version. |

`build` replaces `dist/` on every run, so a file it no longer produces does not stay behind.

## Project layout

```
my-site/
├── config/routes.toml           # base_url, title, url, languages, [[routes]]
├── app/
│   ├── controllers/*.toml       # one file per route: template, collection, content
│   ├── models/*.toml            # collections: source, route, sort, tags, feed
│   └── views/
│       ├── layouts/application.html
│       ├── partials/nav.html
│       ├── partials/footer.html
│       └── pages/*.html
├── content/
│   ├── posts/*.md               # Markdown with YAML front matter
│   └── pages/about.md
├── public/assets/style.css      # copied as-is into dist/
├── dist/                        # build output
├── .github/workflows/deploy.yml
└── .gitlab-ci.yml
```

### Routes and controllers

`config/routes.toml` maps a path to a controller:

```toml
[[routes]]
path = "/about"
controller = "about"
title = "About"
nav = true
```

`app/controllers/about.toml` says what to render:

```toml
template = "pages/about.html"        # relative to app/views/
content = "content/pages/about.md"   # optional, rendered into content_html
```

A controller can also load a collection:

```toml
template = "pages/posts.html"
collection = "posts"                 # provides items and collection
```

`app/models/posts.toml` defines where entries live and what their URL looks
like:

```toml
source = "content/posts"
route = "/posts/:slug"
sort_by = "date"
order = "desc"
```

Entries are Markdown files with YAML front matter. `content/posts/hello.md` is
published at `/posts/hello`.

### Template context

| Variable | Contents |
| --- | --- |
| `site.title`, `site.description`, `site.lang`, `site.base_url`, `site.url` | values from `config/routes.toml` |
| `page.title`, `page.description`, `page.path`, `page.url` | current page |
| `nav` | list of `{title, path, url, active}` for routes with `nav = true` |
| `items` | entries of the controller collection |
| `item` | current entry, on routes with parameters |
| `content_html` | Markdown of the controller `content` file or of the current entry, as HTML. Print it with `| safe`. |
| `collection` | `{name, title, count}` when a collection is loaded |
| `tags`, `pagination`, `languages`, `tag`, `feed_url` | tag pages, pagination, language switcher and feed link |

Helpers:

```html
<link rel="stylesheet" href="{{ url('/assets/style.css') }}">
<a href="{{ url('/about') }}">About</a>
{{ link_to('About', '/about') }}
```

`url()` prefixes `base_url` and leaves `https://`, `mailto:` and `#anchor`
targets untouched. Values inside `{{ }}` are escaped for HTML by default, so a
title with `<` or `&` cannot break the page. Use `| safe` only for HTML you
trust, such as `content_html`.

Tags: `{{ value }}`, `{% if %}`, `{% elif %}`, `{% else %}`, `{% for %}`,
`{% block %}`, `{% extends %}`, `{% include %}`, `{% set %}`. Filters: `safe`,
`default`, `upper`, `lower`, `trim`.

### Collections extra fields

```toml
per_page = 5       # splits the list into /posts, /posts/page/2, ...
tags = "/tags"     # writes /tags and /tags/<tag>
feed = true        # writes dist/feed.xml (Atom), needs url in routes.toml
```

## The starter theme: Mint Aqua

The generated site comes with `public/assets/style.css`, a small theme built
on the colors of Linux Mint and Mint-Y-Aqua. The base is Mint-Y: white pages,
`#ebebed` bars, `#303030` text, `#dfdfdf` borders and `#1f9ede` for focus rings
and selection. The layout follows the Mint site: a light header with a colored
top line, a centered footer, serif headings and a comfortable reading width.

Each framework gets its language color as the accent:

| Framework | Accent | Strong variant (text and buttons) |
| --- | --- | --- |
| Python on Trails | `#3776ab` | `#27567f` |
| Rust on Rush | `#dea584` | `#9c5a2d` |
| Lua on Moonstone | `#000080` | `#000066` |
| Go on Cherrygum | `#00add8` | `#007c9c` |

You can change them at the top of `style.css` in the `:root` block. The theme
also includes:

- light and dark mode from `prefers-color-scheme`, with colors chosen for
  readable contrast;
- a fluid layout that works from small phones to wide screens, without
  horizontal scrolling;
- a skip link to the main content, visible focus outlines, semantic
  `header`, `nav`, `main` and `footer`, and `aria-current="page"` on the
  active nav link;
- reduced motion support, so animations and smooth scrolling respect the
  system setting;
- no inline styles or scripts, so the strict Content Security Policy works
  without exceptions.

The CSS is plain and commented. Copy a rule, change a variable, reload. You do
not need a preprocessor or a build step for styles.

## Security built in

The preview server sends these headers on every response:

- `Content-Security-Policy`: `default-src 'self'`, same origin images, styles
  and scripts, no plugins, no workers, no third party frames;
- `X-Content-Type-Options: nosniff`;
- `Referrer-Policy: no-referrer`;
- `X-Frame-Options: SAMEORIGIN`;
- `Cross-Origin-Opener-Policy: same-origin`;
- `Cross-Origin-Resource-Policy: same-origin`;
- `Permissions-Policy`: camera, microphone, geolocation, payment and USB are
  off;
- `X-Permitted-Cross-Domain-Policies: none`;
- `Cache-Control: no-store` while you develop.

It also:

- listens on `127.0.0.1` only and accepts only `localhost`, `127.0.0.1` and
  `::1` in the `Host` header, which blocks DNS rebinding from other sites;
- answers only `GET` and `HEAD`; any other method gets `405` with
  `Allow: GET, HEAD`;
- rejects NUL bytes and path traversal in the request path;
- escapes template values by default.

The build step:

- refuses to write outside `dist/`;
- skips symlinks in `public/`, so a link cannot copy a private file into the
  site;
- produces plain files with no runtime, no cookies and no database, so there
  is no server-side surface to patch after deploy.

The preview server is for your computer only. Do not expose it to the
internet.

## Why this instead of Ruby on Rails

Rails is a great tool for dynamic applications with a database, user accounts
and an admin area. The Trails family is for the other common job: a personal
site, blog, documentation or portfolio that should be fast, cheap and easy to
publish.

| | Trails and Rush family | Ruby on Rails |
| --- | --- | --- |
| What it produces | Static HTML, CSS and JS in `dist/` | A running Ruby application |
| What you install | One CLI (and its language runtime) | Ruby, Bundler, gems, database, web server |
| Hosting | Any static host or folder, often free | A server or platform that runs Ruby and a database |
| Database | None | Yes |
| Time to first page | One command, one folder | Create app, install gems, migrate database |
| Security surface | Files only, no runtime in production | Framework, gems and server must be updated |
| Learning curve | A few TOML files, one template language, Markdown | Full MVC framework with many conventions |
| Offline and AI free | Yes, the CLI does everything locally | Yes, but needs more setup |

What Rails has that this does not (yet): forms with validation, databases,
sessions, user accounts, admin panels, background jobs, uploads and mailers.
If you need those, use Rails or a small backend. If you need a site made of
pages and posts with no server, this family is enough.

The improvement roadmap shared by the four frameworks lives in `PLAN.md`
in the `frameworks` folder, next to the four repositories.

## Sitemap, drafts, languages and base_url

Set the absolute address of the published site in `config/routes.toml`:

```toml
url = "https://user.github.io/my-site"
```

Then `cherrygum build` writes `dist/sitemap.xml` with every page and every
language, `dist/robots.txt` and `dist/feed.xml` when a collection has
`feed = true`. Without `url`, these files are not written.

A post with `draft: true` is shown by the preview and skipped by `build` with a
warning. Delete the line to publish it.

For a site in several languages, set
`languages = ["en", "pt"]` and `default_language = "en"` in
`config/routes.toml`. The default language lives at `/` and the others at
`/pt/`, `/es/` and so on. `hello.pt.md` is the Portuguese version of
`hello.md`. Interface strings go in `config/locales/<code>.toml` and are read
with `{{ t('key') }}`.

Local preview runs at `/`, but project pages live under `/<repo>/`. Templates
only call `url()`, so nothing breaks in either place. You can override the base
without editing files:

```bash
cherrygum build --base-url /my-repo
```

## Deploy

### GitHub Pages

1. Create a repository on GitHub and push the project to `main`.
2. Open **Settings > Pages** and set **Source** to **GitHub Actions**.
3. The included `.github/workflows/deploy.yml` installs the CLI, detects the
   repository name, builds with `--base-url /<repo>` unless the repository is
   `<owner>.github.io`, and publishes `dist/`.

### GitLab Pages

Push the project to GitLab. The included `.gitlab-ci.yml` builds with
`--base-url /$CI_PROJECT_NAME` (or `/` for `*.gitlab.io` pages), moves `dist/`
to `public/` and keeps it as an artifact.

The included pipelines download the framework, run `go build` and use the
resulting binary. To use a fork, set `CHERRYGUM_GIT`, for example
`CHERRYGUM_GIT=https://github.com/you/go-on-cherrygum`.

## Good to know

- Go 1.22 or newer is needed only to build the binary. The CLI uses the Go
  standard library only, with no third party modules.
- The template engine is small and lives in this repository. It supports the
  tags and filters listed above. Complex expressions are not supported.
- The Markdown renderer covers headings, paragraphs, lists, quotes, fenced
  code, links, images, bold, italic and inline code.
- The TOML reader covers the TOML a site uses. Multiline strings are not read.
- `serve` renders in memory and does not write `dist/`, so you can preview
  drafts without touching the build output.
- `build` replaces `dist/` instead of writing only changed files.

## Development

```bash
go vet ./...
go test ./...
go build -o cherrygum .
```

## License

MIT. See [`LICENSE`](LICENSE).
