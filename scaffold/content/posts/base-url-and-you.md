---
title: "base_url, subpaths and static hosting"
date: "2026-01-10"
tags: [deploy, base_url]
summary: "How one helper keeps every link working at / and at /my-repo."
---

Project pages on GitHub Pages and GitLab Pages live under a subpath:
`https://user.github.io/my-repo/`. Local preview lives at `/`.

The framework handles the difference with one helper. Templates never write a
raw href:

```html
<link rel="stylesheet" href="{{ url('/assets/style.css') }}">
<a href="{{ url('/about') }}">About</a>
```

`url()` prefixes the `base_url` from `config/routes.toml`. Override it from the
command line when you deploy:

```bash
cherrygum build --base-url /my-repo
```

The generated CI files do this for you. They detect the repository name and
pass `/my-repo` when the site is not a `*.github.io` user site.
