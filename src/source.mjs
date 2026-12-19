import { createHash } from "node:crypto";
import { existsSync, mkdirSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { spawnSync } from "node:child_process";

const CACHE = join(tmpdir(), "dsds-docs-cache");

function githubUrl(src) {
  const trimmed = src.trim().replace(/\.git$/, "");
  const match = trimmed.match(/^(?:https?:\/\/github\.com\/|git@github\.com:)([\w.-]+)\/([\w.-]+)$/i);
  if (!match) return null;
  return `https://github.com/${match[1]}/${match[2]}.git`;
}

export function resolveSource(src) {
  if (!src || !String(src).trim()) {
    throw new Error("Point the app at a DSDS repository path or GitHub URL.");
  }
  const value = String(src).trim();
  const remote = githubUrl(value);
  if (remote) {
    mkdirSync(CACHE, { recursive: true });
    const dir = join(CACHE, createHash("sha1").update(remote).digest("hex"));
    if (existsSync(join(dir, ".git"))) {
      const pulled = spawnSync("git", ["-C", dir, "pull", "--ff-only"], { encoding: "utf8" });
      if (pulled.status !== 0) {
        rmSync(dir, { recursive: true, force: true });
      }
    }
    if (!existsSync(join(dir, ".git"))) {
      const cloned = spawnSync("git", ["clone", "--depth", "1", remote, dir], { encoding: "utf8" });
      if (cloned.status !== 0) {
        throw new Error(`Could not clone ${remote}: ${cloned.stderr || cloned.stdout}`);
      }
    }
    return dir;
  }
  if (/^https?:\/\//i.test(value) || value.startsWith("git@")) {
    throw new Error("Only local paths and github.com repository URLs are supported.");
  }
  const local = resolve(value);
  if (!existsSync(local)) throw new Error(`Path not found: ${local}`);
  return local;
}
