import { describe, expect, it } from "vitest";
import { issuedAttestationsQueryKey } from "./attestations.queries";
import { mandateWriteKeys, mandatesQueryKey } from "./mandates.queries";

describe("mandateWriteKeys", () => {
  it("refreshes the issued list, whose EU-PoAs a revocation withdraws", () => {
    const keys = mandateWriteKeys("acme").map((key) => key.join("/"));
    expect(keys).toContain(issuedAttestationsQueryKey("acme").join("/"));
    expect(keys).toContain(mandatesQueryKey("acme").join("/"));
  });
});
