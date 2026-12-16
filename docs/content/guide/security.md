---
title: "Security"
order: 6
summary: "Headers, host validation, safe builds and why the preview server is local only."
---

Go on Cherrygum is a static site generator. The published site is a folder of HTML,
CSS and other files, with no runtime, no cookies and no database to patch.
The development server and the build step still take care of the details
below.

## Headers on the preview server

Every response, including errors, sends:

- `Content-Security-Policy`: `default-src 'self'; img-src 'self' data:;
  style-src 'self'; script-src 'self'; object-src 'none'; base-uri 'self';
  form-action 'self'; frame-ancestors 'self'; manifest-src 'self';
  media-src 'self'; worker-src 'none'`
- `X-Content-Type-Options`: `nosniff`
- `Referrer-Policy`: `no-referrer`
- `X-Frame-Options`: `SAMEORIGIN`
- `Cross-Origin-Opener-Policy`: `same-origin`
- `Cross-Origin-Resource-Policy`: `same-origin`
- `Permissions-Policy`: `camera=(), microphone=(), geolocation=(), payment=(),
  usb=()`
- `X-Permitted-Cross-Domain-Policies`: `none`
- `Cache-Control`: `no-store`

Because styles and scripts must come from the same origin, the scaffold has
no inline style and no inline script.

## Host validation and methods

The preview listens on `127.0.0.1` only. It accepts only `localhost`,
`127.0.0.1` and `::1` in the `Host` header. A request with another host name
gets `400 Bad Request`. This blocks DNS rebinding, where a page on another
site tries to read the local preview.

Only `GET` and `HEAD` are accepted. Any other method, such as `POST` or
`DELETE`, gets `405 Method Not Allowed` with `Allow: GET, HEAD`. Requests with
a NUL byte or a path that tries to leave the site are rejected.

The preview server is for your computer. Do not expose it to the internet.

## Safe builds

- `build` refuses to write outside `dist/`, even if a route name contains
  `..` or starts with a slash.
- `build` skips symlinks in `public/`, so a link cannot copy a private file
  into the site.
- `public/` files are copied only inside the project folder.

## HTML escaping

All `{{ value }}` output is escaped for HTML by default. That protects page
titles, summaries, tags and translated strings. Only values marked with
`| safe` are printed as HTML. Markdown from your own content files is the
normal case for `| safe`.

## Dependency surface

The CLI uses only the Go standard library, with no third party modules. The generated site has no dependencies at all.
