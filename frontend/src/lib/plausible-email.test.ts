import { describe, expect, it } from "vitest";
import { isPlausibleEmail } from "./plausible-email";

describe("isPlausibleEmail", () => {
  it.each(["a@b.c", "jan@example.nl", ".@..a", "a@b..c", "a@...", "é@b.😀"])(
    "accepts %j",
    (value) => {
      expect(isPlausibleEmail(value)).toBe(true);
    },
  );

  it.each([
    "",
    "example.nl",
    "@b.c",
    "a@",
    "a@b",
    "a@.",
    "a@..",
    "a@.c",
    "a@b.",
    "a@b@c.d",
    "a b@c.d",
    " a@b.c",
    "a@b.c\n",
  ])("rejects %j", (value) => {
    expect(isPlausibleEmail(value)).toBe(false);
  });
});
