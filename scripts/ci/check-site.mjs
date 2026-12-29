/**
 * Copyright (c) Thomas Geens
 * SPDX-License-Identifier: MIT
 */

// Checks the guides in website/ against the rules of docs.secotron.eu:
// frontmatter, no level-one heading, every page in sidebar.json, no broken links, and
// every diagram shown in a light and a dark version with the same alt text.
// Usage: node scripts/ci/check-site.mjs [folder]
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { dirname, join, normalize, relative, sep } from "node:path";

const root = process.argv[2] ?? "website";
const errors = [];
const pages = readdirSync(root, { recursive: true })
  .map(String)
  .filter((p) => p.endsWith(".md"))
  .map((p) => p.split(sep).join("/"));
const read = (page) => readFileSync(join(root, page), "utf8");
const withoutCode = (text) =>
  text.replace(/^```[\s\S]*?^```/gm, "").replace(/`[^`\n]*`/g, "");
const anchors = (page) =>
  [...withoutHeadingsInCode(read(page)).matchAll(/^#{2,6} (.+)$/gm)].map((m) =>
    m[1]
      .toLowerCase()
      .replace(/[^\p{L}\p{N} _-]/gu, "")
      .trim()
      .replace(/ /g, "-"),
  );
const withoutHeadingsInCode = (text) => text.replace(/^```[\s\S]*?^```/gm, "");

for (const page of pages) {
  const text = read(page);
  const front = /^---\n([\s\S]*?)\n---\n/.exec(text)?.[1] ?? "";
  for (const field of ["title", "description"]) {
    if (!new RegExp(`^${field}: *\\S`, "m").test(front))
      errors.push(`${page}: no ${field} in the frontmatter`);
  }
  const prose = withoutCode(text);
  if (/^# /m.test(prose))
    errors.push(
      `${page}: remove the "# " heading; the title comes from the frontmatter`,
    );
  const shown = { light: [], dark: [] };
  for (const [, alt, href] of prose.matchAll(/!\[([^\]]*)\]\(([^)\s]+)\)/g)) {
    const [, path, theme, mode] =
      /^([^#]+)\.(light|dark)\.svg#gh-(light|dark)-mode-only$/.exec(href) ?? [];
    if (!alt.trim()) errors.push(`${page}: ${href} has no alt text`);
    if (!path || theme !== mode)
      errors.push(
        `${page}: ${href} must be <name>.light.svg#gh-light-mode-only or the same with dark`,
      );
    else {
      shown[theme].push(`${path} ${alt}`);
      if (!existsSync(join(root, dirname(page), `${path}.${theme}.svg`)))
        errors.push(`${page}: ${href} does not exist`);
    }
  }
  if (shown.light.join("\n") !== shown.dark.join("\n"))
    errors.push(
      `${page}: show each diagram in light and in dark, with the same alt text`,
    );
  for (const [, href] of prose.matchAll(/(?<!!\[[^\]]*)\]\(([^)\s]+)\)/g)) {
    if (/^[a-z]+:/i.test(href)) continue;
    const [path, anchor] = href.split("#");
    const target = path
      ? normalize(join(dirname(page), path))
          .split(sep)
          .join("/")
      : page;
    if (path && !path.endsWith(".md"))
      errors.push(`${page}: ${href} must link to a .md file`);
    else if (target.startsWith("..") || !existsSync(join(root, target)))
      errors.push(`${page}: ${href} does not exist`);
    else if (anchor && !anchors(target).includes(anchor))
      errors.push(`${page}: ${href} has no such heading`);
  }
}

const listed = [];
const walk = (items) => {
  for (const item of items) {
    if (typeof item === "string") listed.push(item);
    else if (item.items) walk(item.items);
    else listed.push(item.slug);
  }
};
walk(JSON.parse(readFileSync(join(root, "sidebar.json"), "utf8")).items);
for (const slug of listed)
  if (!pages.includes(`${slug}.md`))
    errors.push(`sidebar.json lists ${slug}, which does not exist`);
for (const page of pages)
  if (!listed.includes(page.slice(0, -3)))
    errors.push(`${page} is not in sidebar.json`);

if (errors.length) {
  console.error(
    errors.map((e) => `error: ${relative(".", root)}/${e}`).join("\n"),
  );
  process.exit(1);
}
console.log(`${pages.length} pages checked`);
