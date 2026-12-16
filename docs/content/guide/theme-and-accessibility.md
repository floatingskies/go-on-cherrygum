---
title: "Theme and accessibility"
order: 5
summary: "The Mint Aqua starter theme, the language accent and the accessibility choices."
---

The starter site ships with `public/assets/style.css`, a small plain CSS theme
built on Linux Mint colors and the Mint-Y-Aqua tone. The layout follows the
Mint site: a light header with a colored top line, centered footer, serif
headings and a reading width that is comfortable on large screens.

## Colors

The base is Mint-Y:

- Page background: `#ffffff`
- Bars and code background: `#ebebed`
- Text: `#303030`
- Borders: `#dfdfdf`
- Focus ring and selection: `#1f9ede`

The accent comes from the language of this framework: `#00add8` for normal
use and `#007c9c` for text and buttons. Change these values at the top of
`style.css` in the `:root` block:

```css
:root {
  --accent: #00add8;
  --accent-strong: #007c9c;
  --accent-soft: #e0f5fa;
  --accent-ink: #00586e;
}
```

## Dark mode

The theme follows `prefers-color-scheme`. In dark mode the page uses `#333339`
and bars use `#222226`, with text `#dadada`. The accent switches to
`--accent-dark` (`#4cc9ea`) for readable contrast on dark backgrounds. You do
not need a script or a class on `html`.

## Responsive layout

The page is fluid and has one breakpoint at 640px. On small screens the
header stacks, navigation wraps to the next line and buttons grow to fill the
row. There is no horizontal scrolling. `html` uses `-webkit-text-size-adjust`
and the hero title uses `clamp()` for a smooth size change.

## Accessibility

- A skip link appears on the first Tab press and jumps to `#main`.
- Focus outlines are visible on links, buttons and form controls.
- The header, navigation, main area and footer use the real HTML elements.
  The navigation has `aria-label="Main"` and the current page link has
  `aria-current="page"`.
- `prefers-reduced-motion` turns off smooth scrolling and transitions.
- Colors keep readable contrast in light and dark mode. Text never relies on
  color alone, and links in articles are underlined.
- Images scale down with the column, and long titles wrap instead of breaking
  the layout.

## Changing the look

Copy a rule, change a value, reload the preview. The CSS has comments and no
preprocessor, so you can edit it with any text editor. There is no inline
style in the layout, so the strict Content Security Policy keeps working.
