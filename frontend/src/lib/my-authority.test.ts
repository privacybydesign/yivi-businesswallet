import { describe, expect, it } from "vitest";
import type { Mandate, MandateAuthority } from "../api/mandates";
import type { Representation } from "../api/wallet";
import {
  claimableRepresentations,
  currentMandates,
  myAuthorityShows,
} from "./my-authority";

const none: MandateAuthority = {
  mayGrant: false,
  legalRepresentative: false,
  fullMandate: false,
  jointAuthority: false,
};

function rep(over: Partial<Representation>): Representation {
  return {
    id: "r1",
    kind: "bestuurder",
    givenNames: "Bob",
    familyName: "Director",
    authority: "sole",
    claimed: false,
    createdAt: "2026-01-01T00:00:00Z",
    ...over,
  };
}

function mandate(status: string): Mandate {
  return {
    id: status,
    organizationId: "o",
    type: "full",
    status,
    grantorUserId: null,
    grantorName: null,
    granteeUserId: "u",
    granteeName: "U",
    scope: "organization",
    scopeDepartmentId: null,
    scopeDepartmentName: null,
    parentMandateId: null,
    validFrom: "2026-01-01T00:00:00Z",
    validUntil: null,
    revokedAt: null,
    revokedByUserId: null,
    revocationReason: null,
    createdAt: "2026-01-01T00:00:00Z",
  };
}

describe("claimableRepresentations", () => {
  it("offers the unclaimed directors to someone who is not one yet", () => {
    const reps = [
      rep({ id: "free" }),
      rep({ id: "taken", claimed: true }),
      rep({ id: "proxy", kind: "gevolmachtigde" }),
    ];
    expect(claimableRepresentations(reps, none).map((r) => r.id)).toEqual([
      "free",
    ]);
  });

  it("offers nothing to a legal representative", () => {
    expect(
      claimableRepresentations([rep({})], {
        ...none,
        legalRepresentative: true,
      }),
    ).toEqual([]);
  });
});

describe("currentMandates", () => {
  it("keeps the active and pending ones", () => {
    const got = currentMandates(
      ["active", "pending", "revoked", "expired"].map(mandate),
    );
    expect(got.map((m) => m.status)).toEqual(["active", "pending"]);
  });
});

describe("myAuthorityShows", () => {
  it("stays hidden for a member with nothing to show", () => {
    expect(myAuthorityShows(none, [], [])).toBe(false);
  });

  it("shows for a director, a mandate holder, or a claimable row", () => {
    expect(
      myAuthorityShows({ ...none, legalRepresentative: true }, [], []),
    ).toBe(true);
    expect(myAuthorityShows(none, [mandate("active")], [])).toBe(true);
    expect(myAuthorityShows(none, [], [rep({})])).toBe(true);
  });
});
