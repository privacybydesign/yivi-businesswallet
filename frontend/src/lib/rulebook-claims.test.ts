import { describe, expect, it } from "vitest";
import { claimSummary, keyedItems } from "./rulebook-claims";

describe("claimSummary", () => {
  it("shows strings as they are and other values as JSON", () => {
    expect(claimSummary("Ada")).toBe("Ada");
    expect(claimSummary({ a: [1, 2] })).toBe('{"a":[1,2]}');
    expect(claimSummary(true)).toBe("true");
  });

  it("shows a dash for an empty value", () => {
    expect(claimSummary("")).toBe("—");
    expect(claimSummary(undefined)).toBe("—");
    expect(claimSummary(null)).toBe("—");
  });
});

describe("keyedItems", () => {
  it("gives repeated items distinct keys", () => {
    const keys = keyedItems([{ a: 1 }, "x", { a: 1 }]).map(
      (entry) => entry.key,
    );
    expect(new Set(keys).size).toBe(3);
  });
});
