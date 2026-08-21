# Resume

My resume as a static site, built with [Hugo](https://gohugo.io) and hosted on
GitHub Pages. All the content lives in one YAML file. A small Go tool validates
it and exports a [JSON Resume](https://jsonresume.org/schema) copy that gets
published next to the site.

**Live:** https://ethan-domokos.ca ·
**JSON:** https://ethan-domokos.ca/resume.json

## Running it locally

With Docker and the VS Code
[Dev Containers](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers)
extension, open the repo and pick **Reopen in Container**. Hugo and Go come
with it. Otherwise install Hugo **extended** 0.165.0 and Go 1.26 yourself.

Then:

```sh
make serve      # http://localhost:1313, reloads as you edit
```

Other targets:

```sh
make build      # production build into public/
make validate   # check data/resume.yaml
make export     # write resume.json to the repo root
make test       # go vet + tests for the validator
make clean      # remove build output
```

## Editing the content

Everything is in [`data/resume.yaml`](data/resume.yaml). Field names follow the
JSON Resume schema, so the export works with other tools that read that format.

- Dates are quoted strings: `YYYY`, `YYYY-MM`, or `YYYY-MM-DD`. An empty
  `endDate` renders as *Present*.
- Bullets go through Markdown, so `**bold**` and `[links](https://example.com)`
  work.
- `make validate` catches missing fields, bad or backwards date ranges, URLs
  without a scheme, and misspelled keys. CI runs it too and fails the build.

For a PDF, print the page from your browser. The stylesheet has a print layout
that drops the site chrome and lays it out for paper.

## What's where

```
data/resume.yaml              all the content
content/_index.md             optional intro text under the header
layouts/                      page templates
assets/css/main.css           screen (light/dark) + print styles
tools/                        Go module: validator and JSON Resume exporter
.devcontainer/                dev environment
.github/workflows/deploy.yml  build, validate, deploy
```

`tools/` is a separate module so Hugo doesn't mistake the repo for a
[Hugo Module](https://gohugo.io/hugo-modules/).

## Deploying

In **Settings → Pages**, set **Source** to **GitHub Actions**. That's the only
setup step. After that every push to `main` builds and deploys; pull requests
run the same build without deploying.

The workflow passes `--baseURL` from the `configure-pages` action, so the site
works from a project path like `et-do.github.io/resume/` or from a custom
domain at the root.
The `baseURL` in `hugo.toml` only matters for local builds.

## Forking this for your own resume

1. Fork the repo, or clone it and push to a new one.
2. Replace `data/resume.yaml` with your own details.
3. Update `baseURL` and `title` in `hugo.toml`.
4. In **Settings → Pages**, set **Source** to **GitHub Actions**.
5. Push to `main`.

If you name your repo `<username>.github.io`, the site is served from the domain
root instead of `/resume/` and everything else stays the same.

## Versions

Hugo (extended) 0.165.0 and Go 1.26. Hugo's version is pinned in two places
that need to match, or local builds render with a different Hugo than CI:
`HUGO_VERSION` in [the workflow](.github/workflows/deploy.yml), and the Hugo
feature in [`devcontainer.json`](.devcontainer/devcontainer.json).

Styling is plain CSS, not Sass, so there's no Dart Sass to install.
