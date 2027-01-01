// A policy text (src/content) as blocks to render. It reads the small part of
// Markdown those texts use: headings, paragraphs, bullet lists, tables, and
// inside a line bold, code and a link in angle brackets. Anything else stays
// plain text: the texts are ours, and no HTML in them is ever interpreted.

export type PolicyInline =
  | { kind: "text"; text: string }
  | { kind: "bold"; text: string }
  | { kind: "code"; text: string }
  | { kind: "link"; text: string; href: string };

export type PolicyBlock =
  | { kind: "heading"; level: 1 | 2 | 3; id: string; text: string }
  | { kind: "paragraph"; content: PolicyInline[] }
  | { kind: "list"; items: PolicyInline[][] }
  | { kind: "table"; head: PolicyInline[][]; rows: PolicyInline[][][] };

const MAILTO = "mailto:";
const INLINE = /\*\*([^*]+)\*\*|`([^`]+)`|<([^<>\s]+)>/g;
const HEADING = /^(#{1,3}) (.+)$/;
const BULLET = /^- (.+)$/;
const TABLE_ROW = /^\|(.+)\|$/;
const TABLE_RULE = /^\|[\s|:-]+\|$/;

export function policyInline(line: string): PolicyInline[] {
  const parts: PolicyInline[] = [];
  let last = 0;
  for (const match of line.matchAll(INLINE)) {
    if (match.index > last) {
      parts.push({ kind: "text", text: line.slice(last, match.index) });
    }
    const [, bold, code, link] = match;
    if (bold !== undefined) {
      parts.push({ kind: "bold", text: bold });
    } else if (code !== undefined) {
      parts.push({ kind: "code", text: code });
    } else if (link.startsWith("https://")) {
      parts.push({ kind: "link", text: link, href: link });
    } else if (link.includes("@")) {
      parts.push({ kind: "link", text: link, href: MAILTO + link });
    } else {
      parts.push({ kind: "text", text: match[0] });
    }
    last = match.index + match[0].length;
  }
  if (last < line.length) {
    parts.push({ kind: "text", text: line.slice(last) });
  }
  return parts;
}

// The anchor of a heading: its words in lower case, joined by dashes.
export function policyHeadingId(text: string): string {
  return text
    .toLowerCase()
    .replaceAll(/[^\p{L}\p{N}]+/gu, "-")
    .replaceAll(/^-|-$/g, "");
}

function cells(row: string): PolicyInline[][] {
  return row
    .slice(1, -1)
    .split("|")
    .map((cell) => policyInline(cell.trim()));
}

// A block as its source lines, before the text inside them is read.
type RawBlock =
  | { kind: "heading"; level: 1 | 2 | 3; text: string }
  | { kind: "paragraph"; text: string }
  | { kind: "list"; items: string[] }
  | { kind: "table"; head: string; rows: string[] };

// The block a line belongs to: open, now holding the line, or a new one. A
// paragraph or list item runs on over the lines that follow it.
function addLine(open: RawBlock | null, line: string): RawBlock {
  const heading = HEADING.exec(line);
  if (heading) {
    const level = heading[1].length as 1 | 2 | 3;
    return { kind: "heading", level, text: heading[2] };
  }
  const bullet = BULLET.exec(line);
  if (bullet) {
    if (open?.kind !== "list") return { kind: "list", items: [bullet[1]] };
    open.items.push(bullet[1]);
    return open;
  }
  if (TABLE_ROW.test(line)) {
    if (open?.kind !== "table") return { kind: "table", head: line, rows: [] };
    if (!TABLE_RULE.test(line)) open.rows.push(line);
    return open;
  }
  if (open?.kind === "paragraph") {
    open.text += ` ${line}`;
    return open;
  }
  if (open?.kind === "list") {
    open.items[open.items.length - 1] += ` ${line}`;
    return open;
  }
  return { kind: "paragraph", text: line };
}

function policyBlock(raw: RawBlock): PolicyBlock {
  switch (raw.kind) {
    case "heading":
      return { ...raw, id: policyHeadingId(raw.text) };
    case "paragraph":
      return { kind: "paragraph", content: policyInline(raw.text) };
    case "list":
      return { kind: "list", items: raw.items.map(policyInline) };
    case "table":
      return {
        kind: "table",
        head: cells(raw.head),
        rows: raw.rows.map(cells),
      };
  }
}

export function parsePolicy(source: string): PolicyBlock[] {
  const blocks: RawBlock[] = [];
  let open: RawBlock | null = null;
  for (const raw of source.replaceAll("\r\n", "\n").split("\n")) {
    const line = raw.trim();
    if (line === "") {
      open = null;
      continue;
    }
    const block = addLine(open, line);
    if (block !== open) blocks.push(block);
    open = block;
  }
  return blocks.map(policyBlock);
}

// Where the privacy statement is served.
export const PRIVACY_PATH = "/privacy";
// The language a link asks the statement to be shown in.
export const PRIVACY_LANGUAGE_PARAM = "lang";

// The statement's address, in language when the page linking to it shows one
// the visitor did not choose in the wallet.
export function privacyPath(language?: string): string {
  return language === undefined
    ? PRIVACY_PATH
    : `${PRIVACY_PATH}?${PRIVACY_LANGUAGE_PARAM}=${encodeURIComponent(language.split("-")[0])}`;
}
