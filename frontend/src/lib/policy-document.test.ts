import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { SUPPORTED_LANGUAGES } from "../i18n";
import { parsePolicy, policyHeadingId, policyInline } from "./policy-document";
import type { PolicyBlock } from "./policy-document";

function statement(language: string): PolicyBlock[] {
  const path = fileURLToPath(
    new URL(`../content/privacy/${language}.md`, import.meta.url),
  );
  return parsePolicy(readFileSync(path, "utf8"));
}

function shape(blocks: PolicyBlock[]): string[] {
  return blocks.map((block) => {
    if (block.kind === "heading") return `h${block.level}`;
    if (block.kind === "list") return `list:${block.items.length}`;
    if (block.kind === "table") {
      return `table:${block.head.length}x${block.rows.length}`;
    }
    return block.kind;
  });
}

describe("policyInline", () => {
  it("reads bold, code and links, and leaves the rest as text", () => {
    expect(
      policyInline("Mail **us** at <a@b.nl>, see <https://x.nl/p> or `k`."),
    ).toEqual([
      { kind: "text", text: "Mail " },
      { kind: "bold", text: "us" },
      { kind: "text", text: " at " },
      { kind: "link", text: "a@b.nl", href: "mailto:a@b.nl" },
      { kind: "text", text: ", see " },
      { kind: "link", text: "https://x.nl/p", href: "https://x.nl/p" },
      { kind: "text", text: " or " },
      { kind: "code", text: "k" },
      { kind: "text", text: "." },
    ]);
  });

  it("never makes a link of anything but https and mail", () => {
    expect(policyInline("<javascript:alert(1)> <script>")).toEqual([
      { kind: "text", text: "<javascript:alert(1)>" },
      { kind: "text", text: " " },
      { kind: "text", text: "<script>" },
    ]);
  });
});

describe("parsePolicy", () => {
  it("joins wrapped lines and reads headings, lists and tables", () => {
    const blocks = parsePolicy(
      [
        "# Title",
        "",
        "One",
        "two.",
        "",
        "- a",
        "  b",
        "- c",
        "",
        "| H1 | H2 |",
        "|---|---|",
        "| x | y |",
      ].join("\r\n"),
    );
    expect(blocks).toEqual([
      { kind: "heading", level: 1, id: "title", text: "Title" },
      { kind: "paragraph", content: [{ kind: "text", text: "One two." }] },
      {
        kind: "list",
        items: [[{ kind: "text", text: "a b" }], [{ kind: "text", text: "c" }]],
      },
      {
        kind: "table",
        head: [[{ kind: "text", text: "H1" }], [{ kind: "text", text: "H2" }]],
        rows: [[[{ kind: "text", text: "x" }], [{ kind: "text", text: "y" }]]],
      },
    ]);
  });

  it("starts a new block without a blank line where the kind changes", () => {
    const text = (value: string) => [{ kind: "text", text: value }];
    expect(
      parsePolicy(
        [
          "one",
          "- a",
          "| H |",
          "|---|",
          "| x |",
          "two",
          "## Head",
          "three",
          "",
          "- b",
          "",
          "- c",
        ].join("\n"),
      ),
    ).toEqual([
      { kind: "paragraph", content: text("one") },
      { kind: "list", items: [text("a")] },
      { kind: "table", head: [text("H")], rows: [[text("x")]] },
      { kind: "paragraph", content: text("two") },
      { kind: "heading", level: 2, id: "head", text: "Head" },
      { kind: "paragraph", content: text("three") },
      { kind: "list", items: [text("b")] },
      { kind: "list", items: [text("c")] },
    ]);
  });

  it("gives a heading an anchor from its words", () => {
    expect(policyHeadingId("1. Je account en inloggen")).toBe(
      "1-je-account-en-inloggen",
    );
  });
});

describe("the privacy statement", () => {
  it("exists in every language, with the same structure", () => {
    const [first, ...others] = SUPPORTED_LANGUAGES.map((language) =>
      shape(statement(language)),
    );
    expect(first.length).toBeGreaterThan(0);
    for (const other of others) {
      expect(other).toEqual(first);
    }
  });

  it("has one title and no unresolved placeholder", () => {
    for (const language of SUPPORTED_LANGUAGES) {
      const blocks = statement(language);
      expect(shape(blocks).filter((kind) => kind === "h1")).toHaveLength(1);
      expect(JSON.stringify(blocks)).not.toMatch(/BEVESTIGEN|TO CONFIRM/);
    }
  });
});
