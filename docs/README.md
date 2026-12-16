# Go on Cherrygum documentation

This folder is the documentation site for Go on Cherrygum. The site is built
with Go on Cherrygum itself, so the guide runs on the framework it documents.

```bash
# from the repository root, after installing the CLI (or building it there)
cd docs
../cherrygum serve --base-url /            # preview on http://127.0.0.1:4000
../cherrygum build --base-url /go-on-cherrygum    # static files in docs/dist
```

Edit the Markdown pages in `content/guide/` and the views in `app/views/`.
`.github/workflows/pages.yml` builds this folder and publishes `docs/dist` to
GitHub Pages.
