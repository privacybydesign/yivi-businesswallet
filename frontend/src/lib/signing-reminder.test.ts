import { describe, expect, it } from "vitest";
import { lastReminded } from "./signing-reminder";
import type { Signer } from "../api/signing";

function signer(lastRemindedAt?: string): Signer {
  return {
    id: crypto.randomUUID(),
    kind: "internal",
    name: "Alice",
    email: "alice@example.org",
    order: 1,
    status: "pending",
    placements: [],
    lastRemindedAt,
  };
}

describe("lastReminded", () => {
  it("is undefined when no signer was reminded", () => {
    expect(lastReminded({ signers: [signer(), signer()] })).toBeUndefined();
    expect(lastReminded({ signers: null })).toBeUndefined();
  });

  it("is the latest reminder across the signers", () => {
    expect(
      lastReminded({
        signers: [
          signer("2026-12-15T10:00:00Z"),
          signer(),
          signer("2026-12-15T12:30:00Z"),
          signer("2026-12-14T23:00:00Z"),
        ],
      }),
    ).toBe("2026-12-15T12:30:00Z");
  });
});
