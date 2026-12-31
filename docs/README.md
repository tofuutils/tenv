# tenv documentation website

This website is built with [Docusaurus](https://docusaurus.io/). It is deployed
to GitHub Pages by `.github/workflows/deploy-docs.yml` on every push to `main`
that changes files under `docs/`.

## How the docs are generated

The pages in `docs/docs/*.md` are generated from `README.md` by
`scripts/gen-docs.py`. Do not edit the generated markdown by hand: your changes
will be overwritten on the next generation.

To change documentation content:

1. Edit `README.md`.
2. Run `make docs` from the repository root, or run `python3 scripts/gen-docs.py`
   from the repository root.
3. Commit both the README change and the regenerated files in `docs/docs/`.

The generator splits the README on `##` headings, converts HTML details blocks
into headings, and rewrites links between README sections to cross-page links.

## Local development

Install the dependencies once:

```bash
cd docs
npm install
```

Start the local development server:

```bash
npm start
```

The site is available at `http://localhost:3000/tenv/`. Most changes reload
live. If you changed `README.md`, run the generator first.

## Build

```bash
cd docs
npm run build
```

This writes the static site to `docs/build/`. To preview the production build:

```bash
npm run serve
```

## Deployment

Deployment runs in GitHub Actions through `.github/workflows/deploy-docs.yml`.
Do not use `npm run deploy`.

For the workflow to publish, the repository must have GitHub Pages configured
with **GitHub Actions** as the source.
