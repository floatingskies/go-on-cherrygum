This site is a small static site. There is no server and no database: every
page is a file in `app/views/pages/`, every collection entry is a Markdown file
under `content/`.

## Structure

- `config/routes.toml`: site title, `base_url` and the route table.
- `app/controllers/`: one TOML file per route: which view to render and which
  data to load.
- `app/models/`: collection definitions.
- `app/views/`: layout, partials and pages.
- `public/`: assets copied as-is into `dist/`.

## Deploy

Push the repository to GitHub or GitLab. The included workflows build the site
and publish `dist/` for you.
