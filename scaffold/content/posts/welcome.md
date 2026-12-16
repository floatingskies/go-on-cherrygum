---
title: "Welcome to __SITE_TITLE__"
date: "2026-01-15"
tags: [start, static]
summary: "The first entry of the posts collection. Delete it and write your own."
---

This entry lives in `content/posts/welcome.md`. The file name becomes the url:
`/posts/welcome`.

## What you get

- A layout at `app/views/layouts/application.html`.
- Reusable pieces in `app/views/partials/`.
- Markdown collections defined in `app/models/`.
- Clean urls that work on GitHub Pages and GitLab Pages.

## Write a new entry

Create `content/posts/my-entry.md` with front matter:

```markdown
---
title: "My entry"
date: "2026-02-01"
tags: [notes]
---

Text here.
```

Then run `cherrygum build`. The file becomes `dist/posts/my-entry/index.html`.
