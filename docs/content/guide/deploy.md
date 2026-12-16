---
title: "Deploy"
order: 7
summary: "Publish to GitHub Pages or GitLab Pages, with the right base_url."
---

## GitHub Pages

1. Push the project to a repository on GitHub.
2. Open **Settings > Pages** and set **Source** to **GitHub Actions**.
3. Push to `main`. The included `.github/workflows/deploy.yml` detects the
   repository name, builds with `--base-url /<repo>` unless the repository is
   `<owner>.github.io`, and publishes `dist/`.

The files are served as a project site at
`https://<owner>.github.io/<repo>/`. A custom domain serves the site at `/`,
so the workflow is still correct when the repository is named
`<owner>.github.io`.

## GitLab Pages

Push the project to GitLab. The included `.gitlab-ci.yml` builds with
`--base-url /$CI_PROJECT_NAME` (or `/` for `*.gitlab.io` pages), moves `dist/`
to `public/` and exposes it as an artifact. GitLab Pages needs the artifact
folder to be named `public/`, which is why the pipeline moves it.

## Building by hand

```bash
cherrygum build --base-url /my-repo
```

Upload the contents of `dist/` to any static host. The folder has clean URLs
(`posts/hello/index.html`), a `404.html` page and a `.nojekyll` file for
GitHub Pages.

## Using a fork in CI

The generated pipelines can build with your own copy of the framework. Set one
repository variable in the CI settings:

Set `CHERRYGUM_GIT` (for example `https://github.com/you/go-on-cherrygum`). Without it the pipeline downloads Go on Cherrygum from GitHub and runs `go build`.

## This documentation site

The repository you are reading builds this documentation with Go on Cherrygum itself.
Its workflow lives in `.github/workflows/pages.yml` and publishes the `docs/`
folder to GitHub Pages.
