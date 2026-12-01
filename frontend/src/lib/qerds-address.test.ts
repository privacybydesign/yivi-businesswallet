import { describe, expect, it } from "vitest";
import { isPlausibleAddress } from "./qerds-address";

describe("isPlausibleAddress", () => {
  it("takes an e-mail-like address and an ebcore id", () => {
    expect(isPlausibleAddress("acme@qerds.localhost.test")).toBe(true);
    expect(isPlausibleAddress("ebcore:iso6523:0106:12345678")).toBe(true);
  });

  it("refuses what is neither", () => {
    expect(isPlausibleAddress("acme")).toBe(false);
    expect(isPlausibleAddress("a@b@qerds.test")).toBe(false);
    expect(isPlausibleAddress("a b@qerds.test")).toBe(false);
    expect(isPlausibleAddress("acme@qerds.")).toBe(false);
    expect(isPlausibleAddress("acme@.test")).toBe(false);
    expect(isPlausibleAddress("ebcore:iso6523:106:12345678")).toBe(false);
    expect(isPlausibleAddress("ebcore:iso6523:0106:")).toBe(false);
  });
});
