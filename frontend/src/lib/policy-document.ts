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

export function parsePolicy(source: string): PolicyBlock[] {
  const blocks: PolicyBlock[] = [];
  // A paragraph or list item runs on over the lines that follow it.
  let open: "paragraph" | "list" | "table" | null = null;
  let text = "";
  const flush = (): void => {
    const block = blocks.at(-1);
    if (open === "paragraph" && block?.kind === "paragraph") {
      block.content = policyInline(text);
    } else if (open === "list" && block?.kind === "list") {
      block.items.push(policyInline(text));
    }
    text = "";
  };
  for (const raw of source.replaceAll("\r\n", "\n").split("\n")) {
    const line = raw.trim();
    const heading = HEADING.exec(line);
    const bullet = BULLET.exec(line);
    if (line === "" || heading) {
      flush();
      open = null;
      if (heading) {
        blocks.push({
          kind: "heading",
          level: heading[1].length as 1 | 2 | 3,
          id: policyHeadingId(heading[2]),
          text: heading[2],
        });
      }
    } else if (bullet) {
      flush();
      if (open !== "list") blocks.push({ kind: "list", items: [] });
      open = "list";
      text = bullet[1];
    } else if (TABLE_ROW.test(line)) {
      flush();
      const table = blocks.at(-1);
      if (open === "table" && table?.kind === "table") {
        if (!TABLE_RULE.test(line)) table.rows.push(cells(line));
      } else {
        blocks.push({ kind: "table", head: cells(line), rows: [] });
      }
      open = "table";
    } else if (open === "paragraph" || open === "list") {
      text += ` ${line}`;
    } else {
      blocks.push({ kind: "paragraph", content: [] });
      open = "paragraph";
      text = line;
    }
  }
  flush();
  return blocks;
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
