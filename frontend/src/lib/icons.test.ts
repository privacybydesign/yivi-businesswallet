import { readdirSync, readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

const ICONS_DIR = fileURLToPath(new URL("../assets/icons", import.meta.url));
const ICON_SOURCE = fileURLToPath(new URL("../ui/icon.tsx", import.meta.url));

// Icon returns null for a name with no file, so a name in IconName without
// its SVG renders nothing, silently.
describe("icons", () => {
  it("has an SVG for every IconName, and a name for every SVG", () => {
    const union = /export type IconName =([^;]+);/.exec(
      readFileSync(ICON_SOURCE, "utf8"),
    );
    const names = [...(union?.[1] ?? "").matchAll(/"([a-z_]+)"/g)].map(
      (match) => match[1],
    );
    const files = readdirSync(ICONS_DIR)
      .filter((file) => file.endsWith(".svg"))
      .map((file) => file.replace(".svg", ""));
    expect(names.length).toBeGreaterThan(0);
    expect([...names].sort()).toEqual([...files].sort());
  });
});
