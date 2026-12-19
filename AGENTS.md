# AGENTS.md

Small Go docs server for DSDS repositories.

- Stack: Go, `html/template`, HTMX, lessweb CSS.
- Do not add Next.js, React, PocketBase, or a CMS.
- Read DSDS YAML and DTCG JSON on each request.
- Keep the UI simple. System pages use that system's tokens.
- Railway deploy uses the Dockerfile. Listen on `0.0.0.0:$PORT`. Healthcheck path is `/up`.
- Private GitHub sources need `GITHUB_TOKEN`. Do not log the token.
