import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { parse } from "yaml";

function walk(dir, acc = []) {
  if (!existsSync(dir)) return acc;
  for (const name of readdirSync(dir)) {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) walk(path, acc);
    else acc.push(path);
  }
  return acc;
}

function readJson(path) {
  return JSON.parse(readFileSync(path, "utf8"));
}

function readYaml(path) {
  return parse(readFileSync(path, "utf8"));
}

export function discover(root) {
  const catalogPath = join(root, "dsds", "catalog.json");
  if (existsSync(catalogPath)) {
    const catalog = readJson(catalogPath);
    return (catalog.systems || []).map((system) => ({
      id: system.id,
      document: resolve(root, "dsds", system.document),
      tokensDir: resolve(root, "dsds", system.tokens),
      defaultTheme: system.defaultTheme || null,
    }));
  }

  const dsdsRoot = existsSync(join(root, "dsds")) ? join(root, "dsds") : root;
  const systems = [];
  for (const document of walk(dsdsRoot).filter((path) => path.endsWith(".dsds.yaml") || path.endsWith(".dsds.yml"))) {
    const doc = readYaml(document);
    const system = (doc.entries || []).find((entry) => entry.kind === "system");
    if (!system) continue;
    const id = String(system.id || system.name || "system").replace(/-system$/, "").toLowerCase();
    const tokensDir = existsSync(join(root, "tokens", id))
      ? join(root, "tokens", id)
      : existsSync(join(root, "tokens"))
        ? join(root, "tokens")
        : dirname(document);
    systems.push({ id, document, tokensDir, defaultTheme: null });
  }
  if (!systems.length) throw new Error(`No DSDS system entry found in ${root}`);
  return systems;
}

export function loadDocumentGraph(documentPath) {
  const seen = new Set();
  const entries = [];

  function visit(path) {
    const abs = resolve(path);
    if (seen.has(abs) || !existsSync(abs)) return;
    seen.add(abs);
    const doc = readYaml(abs);
    for (const entry of doc.entries || []) entries.push({ ...entry, _file: abs });
    const refs = [...(doc.refs || []), ...((doc.entries || []).flatMap((entry) => entry.refs || []))];
    for (const ref of refs) {
      if (ref?.rel === "file" && ref.href) visit(resolve(dirname(abs), ref.href));
    }
  }

  visit(documentPath);
  return entries;
}

function isToken(node) {
  return node && typeof node === "object" && Object.prototype.hasOwnProperty.call(node, "$value");
}

export function flattenTokens(node, prefix = [], out = []) {
  if (!node || typeof node !== "object") return out;
  if (isToken(node)) {
    out.push({ path: prefix.join("."), token: node });
    return out;
  }
  for (const [key, child] of Object.entries(node)) {
    if (key.startsWith("$")) continue;
    flattenTokens(child, [...prefix, key], out);
  }
  return out;
}

export function listThemes(tokensDir) {
  const dir = join(tokensDir, "themes");
  if (!existsSync(dir)) return [];
  return readdirSync(dir)
    .filter((name) => name.endsWith(".tokens.json"))
    .map((name) => name.replace(/\.tokens\.json$/, ""));
}

export function loadTokens(tokensDir, themeName) {
  const files = [];
  for (const name of ["primitives.tokens.json", "semantic.tokens.json"]) {
    const path = join(tokensDir, name);
    if (existsSync(path)) files.push(readJson(path));
  }
  if (!files.length) {
    for (const path of walk(tokensDir).filter((item) => item.endsWith(".tokens.json") || item.endsWith(".json"))) {
      if (path.includes(`${join("themes")}`)) continue;
      files.push(readJson(path));
    }
  }
  const themePath = themeName ? join(tokensDir, "themes", `${themeName}.tokens.json`) : null;
  if (themePath && existsSync(themePath)) files.push(readJson(themePath));

  const map = new Map();
  for (const file of files) {
    for (const item of flattenTokens(file)) {
      const value = item.token?.$value;
      if (typeof value === "string" && value === `{${item.path}}` && map.has(item.path)) continue;
      map.set(item.path, item.token);
    }
  }
  return map;
}

export function resolveToken(map, path, stack = []) {
  const token = map.get(path);
  if (!token) return null;
  if (stack.includes(path)) throw new Error(`Circular token alias: ${[...stack, path].join(" -> ")}`);
  const value = token.$value;
  if (typeof value === "string" && /^\{.+\}$/.test(value)) {
    const resolved = resolveToken(map, value.slice(1, -1), [...stack, path]);
    if (!resolved) return null;
    return { ...resolved, path, description: token.$description || resolved.description };
  }
  let type = token.$type;
  if (!type && stack.length) {
    const parent = map.get(stack[stack.length - 1]);
    type = parent?.$type;
  }
  return {
    path,
    type,
    value,
    description: token.$description,
    extensions: token.$extensions,
  };
}
