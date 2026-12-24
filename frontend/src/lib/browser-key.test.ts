import { afterEach, beforeEach, expect, test, vi } from "vitest";

beforeEach(() => {
  vi.resetModules();
  const stored = new Map<string, string>();
  vi.stubGlobal("window", {
    localStorage: {
      getItem: (k: string) => stored.get(k) ?? null,
      setItem: (k: string, v: string) => stored.set(k, v),
    },
  });
});
afterEach(() => vi.unstubAllGlobals());

test("a refresh keeps the browser's key", async () => {
  const before = (await import("./browser-key")).browserKey();
  vi.resetModules();
  const after = (await import("./browser-key")).browserKey();
  expect(before).toMatch(/^[0-9a-f]{48}$/);
  expect(after).toBe(before);
});

test("without storage a refresh of the tab keeps the key", async () => {
  vi.stubGlobal("window", {
    name: "",
    get localStorage(): never {
      throw new Error("blocked");
    },
  });
  const before = (await import("./browser-key")).browserKey();
  vi.resetModules();
  const after = (await import("./browser-key")).browserKey();
  expect(before).toMatch(/^[0-9a-f]{48}$/);
  expect(after).toBe(before);
});
