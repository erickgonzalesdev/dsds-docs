# dsds-docs

Live documentation site for a design system repository that stores **DSDS** documents and **DTCG** tokens.

Point it at a local folder or a GitHub repository. Each request reads the current files, so edits show up on refresh.

## Run

```bash
npm install
DSDS_SOURCE=/path/to/design-system npm start
```

Open [http://127.0.0.1:4174](http://127.0.0.1:4174).

You can also start with no default source and paste a path or `https://github.com/owner/repo` into the form.

```bash
PORT=4174 DSDS_SOURCE=https://github.com/erickgonzalesdev/design-system npm start
```

## What it reads

- `dsds/catalog.json` when present, otherwise any `*.dsds.yaml` with a `kind: system` entry
- Split DSDS files linked with `rel: file`
- DTCG files under the system's token folder: `primitives.tokens.json`, `semantic.tokens.json`, and `themes/*.tokens.json`

## What it renders

- System overview and principles
- Foundations with swatches and type samples generated from DTCG tokens
- Component guidelines, traits, examples, and pairing rules
- Theme switching when the token folder has theme files

The page chrome uses the selected system's own tokens.
