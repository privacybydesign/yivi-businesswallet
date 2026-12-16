import { describe, expect, it } from "vitest";
import {
  attestationReads,
  attestationRulebooksQueryKey,
  attestationSchemasQueryKey,
  credentialOffersQueryKey,
  heldAttestationsQueryKey,
  issuedAttestationQueryKey,
  issuedAttestationsQueryKey,
  rulebookRecipientQueryKey,
} from "./attestations.queries";

describe("attestationReads", () => {
  const reads = attestationReads("acme");
  const covers = (queryKey: readonly unknown[]): boolean => reads({ queryKey });

  it("covers the ledger, the offers and the wallet", () => {
    expect(covers(issuedAttestationsQueryKey("acme"))).toBe(true);
    expect(covers(issuedAttestationQueryKey("acme", "id-1"))).toBe(true);
    expect(covers(credentialOffersQueryKey("acme"))).toBe(true);
    expect(covers(heldAttestationsQueryKey("acme", "nl"))).toBe(true);
  });

  it("covers what a recipient shared, for the issue form", () => {
    expect(covers(rulebookRecipientQueryKey("acme", "eucc", "ebcore:x"))).toBe(
      true,
    );
    expect(covers(attestationRulebooksQueryKey("acme"))).toBe(false);
  });

  it("leaves what only the reader changes, and other orgs", () => {
    expect(covers(attestationSchemasQueryKey("acme"))).toBe(false);
    expect(covers(issuedAttestationsQueryKey("other"))).toBe(false);
  });
});
