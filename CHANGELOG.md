# Changelog

All notable changes to Go on Cherrygum are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [1.0.0] - 2026-12-16

First stable release, at feature parity with Python on Trails, Rust on Rush
and Lua on Moonstone.

### Added

- `cherrygum init`, `generate page`, `generate collection`, `serve` and `build`,
  with `--version`, `--force`, `--port` and `--base-url`.
- Embedded scaffold: the installed binary creates and builds sites without the
  source folder.
- Collections, pagination, tag pages, Atom feeds, drafts, `dynamic_only`,
  languages, locale files and language-suffixed entries.
- Sitemap, `robots.txt`, clean URLs, `404.html`, `.nojekyll` and generated
  GitHub Pages and GitLab Pages pipelines.
- Starter theme on Mint-Y-Aqua colors with the Go accent `#00add8`, dark mode,
  skip link, visible focus and small screen layout.
- Preview server with loopback only binding, `Host` validation, `GET` and
  `HEAD` only, NUL and traversal checks and nine security headers including
  `Content-Security-Policy`, `Permissions-Policy` and
  `X-Permitted-Cross-Domain-Policies`.
- `build` skips symlinks in `public/` and refuses paths outside `dist/`.

