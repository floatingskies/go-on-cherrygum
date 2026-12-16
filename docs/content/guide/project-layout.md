---
title: "Project layout"
order: 2
summary: "What each folder and file means in a site created by init."
---

All four frameworks in the family use the same folder layout. A site created
by `cherrygum init my-site` looks like this:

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
├── public/assets/               # copied as-is into dist/
├── dist/                        # build output
├── .github/workflows/deploy.yml
└── .gitlab-ci.yml
```

## Routes and controllers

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

## Models and entries

`app/models/posts.toml` defines where entries live and what their URL looks
like:

```toml
source = "content/posts"
route = "/posts/:slug"
sort_by = "date"
order = "desc"
title = "Posts"
```

An entry is a Markdown file with YAML front matter. The file name becomes the
`:slug`, so `content/posts/hello.md` is published at `/posts/hello`. A `slug:`
key in the front matter wins over the file name.

Optional model fields:

```toml
per_page = 5       # splits the list into /posts, /posts/page/2, ...
tags = "/tags"     # writes /tags and /tags/<tag>
feed = true        # writes dist/feed.xml (Atom), needs url in routes.toml
```

## Templates and assets

Templates live in `app/views` and use `{{ value }}` for output and
`{% if %}` / `{% for %}` / `{% block %}` for logic. Files in `public/` are
copied to `dist/` without changes. The starter `public/assets/style.css`
holds the whole theme.

## URLs and base_url

Local preview runs at `/`. Project pages on GitHub Pages and GitLab Pages run
at `/<repo>/`. Templates only call `url()`, so links and assets keep working
in both places. See ../commands/ for the `--base-url` flag.
