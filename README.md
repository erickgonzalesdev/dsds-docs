# dsds-docs

Live documentation site for a design system repository that stores **DSDS** documents and **DTCG** tokens.

The app is a small Go server: `html/template`, HTMX, and lessweb CSS, in the same spirit as the website builder. It does not include a CMS, database, or static site generator.

## Run

```bash
DSDS_SOURCE=/path/to/design-system go run .
```

Open [http://127.0.0.1:4174](http://127.0.0.1:4174).

You can also start with no default source and paste a path or `https://github.com/owner/repo`.

```bash
PORT=4174 DSDS_SOURCE=https://github.com/erickgonzalesdev/design-system go run .
```

Each request reads the current files, so a refresh picks up edits.

## What it renders

- System overview and principles
- Foundations with swatches generated from DTCG tokens
- Component guidelines, traits, and pairing rules
- Theme switching when the token folder has theme files

Page chrome uses the selected system's tokens on top of lessweb structure.
