---
title: "Templates"
order: 4
summary: "The values available in views, the helpers and the template tags."
---

Views are HTML files in `app/views` with Jinja-style tags. This framework has its own small template engine with `{{ value }}`, `{% if %}`, `{% elif %}`, `{% else %}`, `{% for %}`, `{% block %}`, `{% extends %}`, `{% include %}`, `{% set %}` and `{% raw %}`. Complex expressions are not supported.

## Tags and filters

```html
{{ value }}                          escaped output
{{ content_html | safe }}            HTML you trust, such as rendered Markdown
{% if page.title %}...{% endif %}
{% if a %}...{% elif b %}...{% else %}...{% endif %}
{% for post in items %}...{% else %}...{% endfor %}
{% extends "layouts/application.html" %}
{% block content %}...{% endblock %}
{% include "partials/nav.html" %}
{% set name = value %}
```

Filters: `safe`, `default`, `upper`, `lower`, `trim`.

Values printed with `{{ }}` are escaped for HTML by default. A title with `<`
or `&` cannot break the page. Use `| safe` only for HTML you trust.

## Helpers

```html
<link rel="stylesheet" href="{{ url('/assets/style.css') }}">
<a href="{{ url('/about') }}">About</a>
{{ link_to('About', '/about') }}
```

`url()` prefixes `base_url` and leaves `https://`, `mailto:` and `#anchor`
targets unchanged. `link_to()` builds an anchor with an escaped label and a
prefixed link. `t('key')` reads a string from `config/locales/`.

## Context

- `site.title`, `site.description`, `site.lang`, `site.base_url`, `site.url`:
  values from `config/routes.toml`.
- `page.title`, `page.description`, `page.path`, `page.path_plain`,
  `page.url`: the current page.
- `nav`: list of `{title, path, path_plain, url, active}` for routes with
  `nav = true`.
- `items`: entries of the controller collection, each with front matter fields
  plus `slug` and `url`.
- `item`: the current entry, on routes with parameters.
- `content_html`: Markdown of the controller `content` file or of the current
  entry, as HTML.
- `collection`: `{name, title, count}` when a collection is loaded.
- `tags`: list of `{name, slug, url, count}` when the model sets `tags`.
- `pagination`: `{page, count, paths, prev, next}` when the model sets
  `per_page`.
- `languages`: list of `{code, label, url, path, active}` for the language
  switcher.
- `tag`: current tag name on a tag page.
- `feed_url`: `/feed.xml` when a collection with `feed = true` has entries.

## A minimal page view

```html
{% extends "layouts/application.html" %}

{% block content %}
  <article>
    <h1>{{ page.title }}</h1>
    <div class="prose">{{ content_html | safe }}</div>
  </article>
{% endblock %}
```

## How this framework renders Markdown

This framework has its own small Markdown renderer. It covers headings, paragraphs, lists, quotes, fenced code, links, images, bold, italic and inline code. Tables are not supported.
