# __SITE_TITLE__

This site is built with Go on Cherrygum. You write Markdown pages and small HTML
templates; the command turns them into plain HTML, CSS and JavaScript in
`dist/`. No database and no server are needed.

## Your first edit

1. Read `content/posts/welcome.md` to see how front matter works.
2. Add a new file in `content/posts/`, for example `my-post.md`:

   ```markdown
   ---
   title: "My post"
   date: "2026-02-01"
   tags: [notes]
   summary: "One line for lists and feeds."
   ---

   Write your text here.
   ```

3. Run `cherrygum serve` and open <http://127.0.0.1:4000>. The new post is at
   `/posts/my-post`.
4. Change colors and spacing in `public/assets/style.css`. The variables at
   the top of the file control the whole theme. It already supports dark mode,
   small screens, keyboard focus and reduced motion.
5. Run `cherrygum build` when you are ready to publish. Upload `dist/` to any
   static host.

## Commands

```bash
cherrygum serve                            # preview at http://127.0.0.1:4000
cherrygum serve --base-url /__SITE_NAME__          # preview as if under a subpath
cherrygum build                            # static site into dist/
cherrygum build --base-url /__SITE_NAME__          # override base_url for deploy
cherrygum g page contact                   # controller + view + route
cherrygum g collection notes               # model + content + views + routes
```

## Where things live

```
config/routes.toml          routes, title, url, languages and base_url
app/controllers/*.toml      one file per route: view and data
app/models/*.toml           collection definitions
app/views/layouts/          shared layout
app/views/partials/         reusable pieces (nav, footer)
app/views/pages/            page templates
content/posts/*.md          collection entries (Markdown + front matter)
content/pages/about.md      Markdown for the about page
public/                     assets copied as-is into dist/
dist/                       build output (generated)
.github/workflows/deploy.yml
.gitlab-ci.yml
```

## Write an entry

Add `content/posts/my-post.md` with title, date, optional tags and optional
summary. The file name becomes the URL, so `cherrygum build` writes
`dist/posts/my-post/index.html`. A `slug:` field in the front matter changes
the URL. A `draft: true` entry is shown by `serve` and skipped by `build`.

## Deploy

### GitHub Pages

1. Push the repository to GitHub.
2. Open **Settings > Pages** and set the source to **GitHub Actions**.
3. Push to `main`. The workflow detects the repository name, builds with
   `--base-url /<repo>` unless the repository is `<owner>.github.io`, and
   publishes `dist/`.

### GitLab Pages

1. Push the repository to GitLab.
2. The included `.gitlab-ci.yml` builds the site, moves `dist/` to `public/`
   and exposes it as an artifact. GitLab Pages serves it.
3. `--base-url` is set from `$CI_PROJECT_NAME`, except for `*.gitlab.io`
   group or user pages, which stay at `/`.

The pipelines download Go on Cherrygum, run `go build` and use the
resulting `cherrygum` binary. Set `CHERRYGUM_GIT` to build with a fork instead,
for example `https://github.com/you/go-on-cherrygum`. Once the CLI is built,
you need only the binary to create and build sites.
