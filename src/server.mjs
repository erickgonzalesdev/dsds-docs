import { createServer } from "node:http";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { tokensToCss, swatchValue } from "./css.mjs";
import { discover, listThemes, loadDocumentGraph, loadTokens } from "./load.mjs";
import {
  esc,
  foundationTokens,
  href,
  layout,
  renderCombos,
  renderSection,
  renderTraits,
  sideNav,
} from "./render.mjs";
import { resolveSource } from "./source.mjs";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const port = Number(process.env.PORT || 4174);
const defaultSource = process.env.DSDS_SOURCE || "";

function send(res, status, body, type = "text/html; charset=utf-8") {
  res.writeHead(status, { "content-type": type, "cache-control": "no-store" });
  res.end(body);
}

function loadRepo(src) {
  const repo = resolveSource(src);
  const systems = discover(repo).map((system) => {
    const entries = loadDocumentGraph(system.document);
    const systemEntry = entries.find((entry) => entry.kind === "system");
    return { ...system, entries, systemEntry, name: systemEntry?.name || system.id };
  });
  return { repo, systems };
}

function systemContext(systems, id, themeParam) {
  const system = systems.find((item) => item.id === id);
  if (!system) return null;
  const themes = listThemes(system.tokensDir);
  const theme = themeParam && themes.includes(themeParam) ? themeParam : system.defaultTheme || themes[0] || null;
  const tokens = loadTokens(system.tokensDir, theme);
  return { system, themes, theme, tokens };
}

const server = createServer((req, res) => {
  try {
    const url = new URL(req.url || "/", `http://${req.headers.host || "localhost"}`);
    if (url.pathname === "/favicon.ico") {
      res.writeHead(204);
      res.end();
      return;
    }
    if (url.pathname === "/app.css") {
      send(res, 200, readFileSync(join(root, "public", "app.css")), "text/css; charset=utf-8");
      return;
    }

    const src = url.searchParams.get("src") || defaultSource;

    if (url.pathname === "/" && req.method === "GET" && !src) {
      send(res, 200, layout({
        title: "DSDS docs",
        body: `<h1>Design docs</h1>
          <p class="lede">Point this app at a repository that contains DSDS documents and DTCG tokens. Pages are rendered live from those files.</p>
          <form class="source" method="get" action="/">
            <input name="src" placeholder="Local path or https://github.com/owner/repo" />
            <button class="sample" type="submit">Open</button>
          </form>`,
      }));
      return;
    }

    const { systems } = loadRepo(src);

    if (url.pathname === "/") {
      send(res, 200, layout({
        title: "DSDS docs",
        src,
        systems,
        body: `<h1>Design systems</h1>
          <p class="lede">Loaded from <code>${esc(src)}</code>. Refresh to pick up file changes.</p>
          <form class="source" method="get" action="/">
            <input name="src" value="${esc(src)}" />
            <button class="sample" type="submit">Open</button>
          </form>
          <ul>${systems.map((system) => `<li><a href="${esc(href(src, `/s/${system.id}`))}">${esc(system.name)}</a> — ${esc(system.systemEntry?.description || "")}</li>`).join("")}</ul>`,
      }));
      return;
    }

    const tokenMatch = url.pathname.match(/^\/s\/([^/]+)\/tokens\.css$/);
    if (tokenMatch) {
      const ctx = systemContext(systems, decodeURIComponent(tokenMatch[1]), url.searchParams.get("theme"));
      if (!ctx) {
        send(res, 404, "Unknown system", "text/plain; charset=utf-8");
        return;
      }
      send(res, 200, tokensToCss(ctx.tokens), "text/css; charset=utf-8");
      return;
    }

    const pageMatch = url.pathname.match(/^\/s\/([^/]+)(?:\/([^/]+))?$/);
    if (!pageMatch) {
      send(res, 404, "Not found", "text/plain; charset=utf-8");
      return;
    }

    const systemId = decodeURIComponent(pageMatch[1]);
    const entryId = pageMatch[2] ? decodeURIComponent(pageMatch[2]) : null;
    const ctx = systemContext(systems, systemId, url.searchParams.get("theme"));
    if (!ctx) {
      send(res, 404, "Unknown system", "text/plain; charset=utf-8");
      return;
    }

    const cssHref = `${href(src, `/s/${systemId}/tokens.css`)}${href(src, `/s/${systemId}/tokens.css`).includes("?") ? "&" : "?"}theme=${encodeURIComponent(ctx.theme || "")}`;
    const navEntries = ctx.system.entries.filter((entry) => entry.kind !== "system");

    if (!entryId) {
      const entry = ctx.system.systemEntry;
      send(res, 200, layout({
        title: entry?.name || systemId,
        src,
        systems,
        system: systemId,
        themes: ctx.themes,
        theme: ctx.theme,
        cssHref,
        path: `/s/${systemId}`,
        body: `<div class="layout">
          <aside class="side">${sideNav(src, systemId, navEntries)}</aside>
          <div>
            <h1>${esc(entry?.name || systemId)}</h1>
            <p class="lede">${esc(entry?.description || "")}</p>
            ${(entry?.sections || []).map(renderSection).join("")}
          </div>
        </div>`,
      }));
      return;
    }

    const entry = ctx.system.entries.find((item) => item.id === entryId);
    if (!entry) {
      send(res, 404, "Unknown entry", "text/plain; charset=utf-8");
      return;
    }

    const tokenNote = entry.kind === "token"
      ? `<p class="muted">Value source: ${esc(typeof entry.source === "string" ? entry.source : entry.source?.href || "")}</p>
         <p>Resolved: ${esc(String(swatchValue(ctx.tokens, entry.id) ?? ""))}</p>`
      : "";

    send(res, 200, layout({
      title: `${entry.name} · ${ctx.system.name}`,
      src,
      systems,
      system: systemId,
      themes: ctx.themes,
      theme: ctx.theme,
      cssHref,
      path: `/s/${systemId}/${encodeURIComponent(entry.id)}`,
      body: `<div class="layout">
        <aside class="side">${sideNav(src, systemId, navEntries)}</aside>
        <div>
          <p class="muted">${esc(ctx.system.name)} · ${esc(entry.kind)}</p>
          <h1>${esc(entry.name)}</h1>
          <p class="lede">${esc(entry.description || "")}</p>
          ${entry.kind === "component" ? `<p><span class="sample">${esc(entry.name)}</span></p>` : ""}
          ${tokenNote}
          ${entry.kind === "entry" ? foundationTokens(entry, ctx.tokens) : ""}
          ${(entry.sections || []).map(renderSection).join("")}
          ${renderTraits(entry)}
          ${renderCombos(entry)}
        </div>
      </div>`,
    }));
  } catch (error) {
    send(res, 400, layout({
      title: "Could not load design system",
      body: `<h1>Could not load design system</h1><p>${esc(error.message)}</p>
        <form class="source" method="get" action="/"><input name="src" /><button class="sample" type="submit">Open</button></form>`,
    }));
  }
});

server.listen(port, "127.0.0.1", () => {
  console.log(`DSDS docs on http://127.0.0.1:${port}`);
  if (defaultSource) console.log(`Default source: ${defaultSource}`);
});
