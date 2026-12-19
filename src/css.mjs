import { resolveToken } from "./load.mjs";

function cssColor(value) {
  if (!value || typeof value !== "object") return String(value ?? "");
  if (value.hex && (value.alpha == null || value.alpha === 1) && value.colorSpace === "srgb") return value.hex;
  const alpha = value.alpha == null ? "" : ` / ${value.alpha}`;
  const c = value.components || [];
  if (value.colorSpace === "oklch") return `oklch(${c[0]} ${c[1]} ${c[2]}${alpha})`;
  if (value.colorSpace === "srgb") {
    const [r, g, b] = c.map((n) => Math.round(Number(n) * 255));
    return value.alpha == null || value.alpha === 1 ? `rgb(${r} ${g} ${b})` : `rgb(${r} ${g} ${b} / ${value.alpha})`;
  }
  return value.hex || "";
}

function cssDimension(value) {
  if (!value || typeof value !== "object") return String(value ?? "");
  return `${value.value}${value.unit}`;
}

function cssFont(value) {
  const list = Array.isArray(value) ? value : [value];
  return list.filter(Boolean).map((name) => (/\s/.test(name) ? `"${name}"` : name)).join(", ");
}

function cssShadow(value) {
  if (Array.isArray(value)) return value.map(cssShadow).join(", ");
  if (!value || typeof value !== "object") return "none";
  return `${cssDimension(value.offsetX)} ${cssDimension(value.offsetY)} ${cssDimension(value.blur)} ${cssDimension(value.spread)} ${cssColor(value.color)}`;
}

function resolveAlias(map, value) {
  if (typeof value === "string" && /^\{.+\}$/.test(value)) {
    const resolved = resolveToken(map, value.slice(1, -1));
    return resolved ? resolved.value : value;
  }
  return value;
}

export function tokenToCss(resolved, map) {
  if (!resolved) return null;
  const { type, value, extensions } = resolved;
  if (type === "color") return cssColor(value);
  if (type === "dimension") return cssDimension(value);
  if (type === "fontFamily") return cssFont(value);
  if (type === "fontWeight" || type === "number") return String(value);
  if (type === "shadow") return cssShadow(value);
  if (type === "typography" && value && typeof value === "object") {
    const family = map ? resolveAlias(map, value.fontFamily) : value.fontFamily;
    const tracking = extensions?.["org.hci"]?.letterSpacingCss || (value.letterSpacing ? cssDimension(value.letterSpacing) : "0");
    return {
      fontFamily: cssFont(family),
      fontSize: cssDimension(value.fontSize),
      fontWeight: String(value.fontWeight),
      lineHeight: String(value.lineHeight),
      letterSpacing: tracking,
    };
  }
  return null;
}

export function tokensToCss(map) {
  const lines = [":root {"];
  for (const path of [...map.keys()].sort()) {
    let resolved;
    try {
      resolved = resolveToken(map, path);
    } catch {
      continue;
    }
    const css = tokenToCss(resolved, map);
    if (css == null) continue;
    const name = `--${path.replaceAll(".", "-")}`;
    if (typeof css === "object") {
      lines.push(`  ${name}-font-family: ${css.fontFamily};`);
      lines.push(`  ${name}-font-size: ${css.fontSize};`);
      lines.push(`  ${name}-font-weight: ${css.fontWeight};`);
      lines.push(`  ${name}-line-height: ${css.lineHeight};`);
      lines.push(`  ${name}-letter-spacing: ${css.letterSpacing};`);
    } else if (css) {
      lines.push(`  ${name}: ${css};`);
    }
  }

  const pick = (path, fallback) => {
    try {
      const css = tokenToCss(resolveToken(map, path), map);
      return typeof css === "string" && css ? css : fallback;
    } catch {
      return fallback;
    }
  };

  let bodyFont = pick("font.sans", "system-ui, sans-serif");
  for (const path of ["typography.body", "typography.bodyMd"]) {
    try {
      const resolved = resolveToken(map, path);
      const css = tokenToCss(resolved, map);
      if (css && typeof css === "object" && css.fontFamily) {
        bodyFont = css.fontFamily;
        break;
      }
    } catch {
      /* try the next body style */
    }
  }

  lines.push(`  --background: ${pick("color.canvas", "#ffffff")};`);
  lines.push(`  --foreground: ${pick("color.ink", "#111111")};`);
  lines.push(`  --primary: ${pick("color.primary", "#111111")};`);
  lines.push(`  --primary-foreground: ${pick("color.onPrimary", pick("color.canvas", "#ffffff"))};`);
  lines.push(`  --muted-foreground: ${pick("color.mute", pick("color.body", "#666666"))};`);
  lines.push(`  --border: ${pick("color.border", "#cccccc")};`);
  lines.push(`  --radius: ${pick("radius.none", "0px")};`);
  lines.push(`  --font-sans: ${pick("font.sans", "system-ui, sans-serif")};`);
  lines.push(`  --font-body: ${bodyFont};`);
  lines.push(`  --space-md: ${pick("space.md", "16px")};`);
  lines.push("}");
  return `${lines.join("\n")}\n`;
}

export function swatchValue(map, path) {
  try {
    return tokenToCss(resolveToken(map, path), map);
  } catch {
    return null;
  }
}
