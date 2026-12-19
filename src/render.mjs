import { swatchValue } from "./css.mjs";

export function esc(value) {
  return String(value ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function md(value) {
  return esc(value).replaceAll("\n", "<br />");
}

function href(src, path) {
  const url = new URL(path, "http://dsds.local");
  if (src) url.searchParams.set("src", src);
  return `${url.pathname}${url.search}`;
}

export function layout({ title, src, systems, system, themes, theme, cssHref, body, path = "/" }) {
  const nav = (systems || [])
    .map((item) => {
      const current = item.id === system ? ' aria-current="page"' : "";
      return `<a href="${esc(href(src, `/s/${item.id}`))}"${current}>${esc(item.name || item.id)}</a>`;
    })
    .join("");
  const themeNav = (themes || [])
    .map((name) => {
      const url = new URL(href(src, path), "http://dsds.local");
      url.searchParams.set("theme", name);
      return `<a href="${esc(url.pathname + url.search)}">${esc(name)}</a>`;
    })
    .join("");
  return `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>${esc(title)}</title>
  <link rel="stylesheet" href="${esc(cssHref || "/app.css")}" />
  <link rel="stylesheet" href="/app.css" />
</head>
<body>
  <header class="site-header">
    <a class="brand" href="${esc(href(src, "/"))}">DSDS docs</a>
    <nav>${nav}</nav>
    ${themeNav ? `<nav class="themes">${themeNav}</nav>` : ""}
  </header>
  <main>${body}</main>
</body>
</html>`;
}

function renderGuidelines(section) {
  const items = (section.items || [])
    .map((item) => `<div class="rule">
      <div class="level">${esc(item.level || "")}</div>
      <div>${md(item.statement || "")}</div>
      ${item.checks ? `<div class="muted">${esc(item.checks.map((check) => check.note || check.kind).join(" · "))}</div>` : ""}
    </div>`)
    .join("");
  return `<section><h2>${esc(section.title || "Guidelines")}</h2>${items}</section>`;
}

export function renderSection(section) {
  if (section.for === "agent") return "";
  if (section.kind === "guidelines") return renderGuidelines(section);
  if (section.kind === "definitions") {
    const items = (section.items || [])
      .map((item) => `<div class="rule"><strong>${esc(item.term)}</strong><div>${md(item.definition)}</div></div>`)
      .join("");
    return `<section><h2>${esc(section.title || "Definitions")}</h2>${items}</section>`;
  }
  if (section.kind === "examples") {
    const items = (section.items || [])
      .map((item) => `<div class="rule"><strong>${esc(item.title)}</strong><div>${md(item.description || "")}</div></div>`)
      .join("");
    return `<section><h2>${esc(section.title || "Examples")}</h2>${items}</section>`;
  }
  const free = (section.freeform || [])
    .map((item) => `<div class="rule"><strong>${esc(item.title || "")}</strong><pre class="narrative">${esc(item.body || "")}</pre></div>`)
    .join("");
  return `<section><h2>${esc(section.title || "")}</h2>${free}</section>`;
}

export function renderCombos(entry) {
  if (!entry.combos?.length) return "";
  const items = entry.combos
    .map((combo) => `<div class="rule">
      <div class="level">${esc(combo.level)}</div>
      <div>${esc(combo.subject)} → ${(combo.items || []).map(esc).join(", ")}</div>
      ${combo.note ? `<div class="muted">${md(combo.note)}</div>` : ""}
    </div>`)
    .join("");
  return `<section><h2>Pairing rules</h2>${items}</section>`;
}

export function renderTraits(entry) {
  if (!entry.traits?.length) return "";
  return entry.traits
    .map((trait) => {
      const values = (trait.values || [])
        .map((value) => `<li><strong>${esc(value.id)}</strong> — ${md(value.description || "")}</li>`)
        .join("");
      return `<section><h2>${esc(trait.name || trait.id)}</h2><ul>${values}</ul></section>`;
    })
    .join("");
}

export function foundationTokens(entry, tokens) {
  const id = entry.id || "";
  const paths = [...tokens.keys()].filter((path) => {
    if (id.endsWith("color") || id.includes("color")) return path.startsWith("color.");
    if (id.endsWith("spacing") || id.includes("spacing")) return path.startsWith("space.") || path.startsWith("spaceScale.");
    if (id.endsWith("typography") || id.includes("typography")) return path.startsWith("font.") || path.startsWith("typography.") || path.startsWith("typeface.");
    return false;
  });
  if (!paths.length) return "";
  const cards = paths
    .map((path) => {
      const css = swatchValue(tokens, path);
      if (path.startsWith("color.") && typeof css === "string" && css) {
        return `<div class="swatch"><div class="chip" style="background:${esc(css)}"></div><div>${esc(path)}</div><div class="muted">${esc(css)}</div></div>`;
      }
      if (path.startsWith("typography.") && css && typeof css === "object") {
        return `<div class="swatch"><div style="font-family:${esc(css.fontFamily)};font-size:${esc(css.fontSize)};font-weight:${esc(css.fontWeight)};letter-spacing:${esc(css.letterSpacing)}">${esc(path)}</div><div class="muted">${esc(css.fontSize)}</div></div>`;
      }
      return `<div class="swatch"><div>${esc(path)}</div><div class="muted">${esc(typeof css === "string" ? css : "")}</div></div>`;
    })
    .join("");
  return `<section><h2>Tokens</h2><div class="grid">${cards}</div></section>`;
}

export function sideNav(src, system, entries) {
  const groups = [
    ["Foundations", entries.filter((entry) => entry.kind === "entry" || entry.kind === "token" || entry.kind === "theme")],
    ["Components", entries.filter((entry) => entry.kind === "component")],
  ];
  return groups
    .map(([label, items]) => {
      if (!items.length) return "";
      return `<div><div class="muted">${esc(label)}</div>${items
        .map((entry) => `<a href="${esc(href(src, `/s/${system}/${encodeURIComponent(entry.id)}`))}">${esc(entry.name)}</a>`)
        .join("")}</div>`;
    })
    .join("");
}

export { href };
