import { describe, expect, it } from "vitest";
import type { Mandate, MandateAuthority } from "../api/mandates";
import type { EuPoaFormValues } from "./eu-poa";
import {
  EU_POA_POWERS,
  emptyEuPoaForm,
  euPoaFormErrors,
  euPoaMayIssue,
} from "./eu-poa";

function mandate(overrides: Partial<Mandate> = {}): Mandate {
  return {
    id: "m-1",
    organizationId: "org-1",
    type: "full",
    status: "active",
    grantorUserId: "user-boss",
    grantorName: "Bo Boss",
    granteeUserId: "user-maria",
    granteeName: "Maria Schmidt",
    scope: "organization",
    scopeDepartmentId: null,
    scopeDepartmentName: null,
    parentMandateId: null,
    validFrom: "2026-11-01T00:00:00Z",
    validUntil: "2027-03-01T00:00:00Z",
    revokedAt: null,
    revokedByUserId: null,
    revocationReason: null,
    createdAt: "2026-11-01T00:00:00Z",
    ...overrides,
  };
}

const director: MandateAuthority = {
  mayGrant: true,
  legalRepresentative: true,
  fullMandate: false,
  jointAuthority: false,
};

describe("euPoaMayIssue", () => {
  it("lets the grantor of an active mandate issue it", () => {
    expect(euPoaMayIssue(mandate(), director, "user-boss")).toBe(true);
  });

  it("refuses someone who did not grant it", () => {
    expect(euPoaMayIssue(mandate(), director, "user-other")).toBe(false);
  });

  it("refuses a mandate that is not active", () => {
    expect(
      euPoaMayIssue(mandate({ status: "revoked" }), director, "user-boss"),
    ).toBe(false);
  });

  it("refuses a jointly registered director without a mandate of their own", () => {
    const joint = { ...director, jointAuthority: true };
    expect(euPoaMayIssue(mandate(), joint, "user-boss")).toBe(false);
  });
});

function complete(): EuPoaFormValues {
  const person = {
    dateOfBirth: "",
    placeOfBirth: "Utrecht",
    documentKind: "passport",
    documentNumber: "NZ1234567",
    fullAddress: "Herengracht 100, Amsterdam",
  };
  return {
    ...emptyEuPoaForm(),
    principal: person,
    attorney: person,
    company: {
      legalForm: "B.V.",
      registerName: "Kamer van Koophandel",
      registerLocation: "Utrecht",
      registeredOffice: "Keizersgracht 200, Amsterdam",
      jurisdiction: "NL",
    },
    powers: [EU_POA_POWERS[0].value],
    validUntil: "2027-02-01",
    signingPlace: "Amsterdam",
  };
}

const today = "2026-12-02";
const known = { principalDob: true, attorneyDob: true };

describe("euPoaFormErrors", () => {
  it("passes a complete form", () => {
    expect(euPoaFormErrors(complete(), mandate(), today, known)).toEqual({});
  });

  it("asks for at least one power", () => {
    const values = { ...complete(), powers: [] };
    expect(euPoaFormErrors(values, mandate(), today, known).powers).toBe(
      "euPoa.errors.powerRequired",
    );
  });

  it("asks for an empty document number", () => {
    const values = complete();
    values.attorney = { ...values.attorney, documentNumber: " " };
    expect(
      euPoaFormErrors(values, mandate(), today, known)[
        "attorney.documentNumber"
      ],
    ).toBe("euPoa.errors.required");
  });

  it("asks for a date of birth only when the wallet holds none", () => {
    const errors = euPoaFormErrors(complete(), mandate(), today, {
      principalDob: false,
      attorneyDob: true,
    });
    expect(errors["principal.dateOfBirth"]).toBe("euPoa.errors.required");
    expect(errors["attorney.dateOfBirth"]).toBeUndefined();
  });

  it("refuses an end after the mandate's", () => {
    const values = { ...complete(), validUntil: "2027-03-02" };
    expect(euPoaFormErrors(values, mandate(), today, known).validUntil).toBe(
      "euPoa.errors.afterMandate",
    );
  });

  it("refuses an end that is not after today", () => {
    const values = { ...complete(), validUntil: today };
    expect(euPoaFormErrors(values, mandate(), today, known).validUntil).toBe(
      "euPoa.errors.notInFuture",
    );
  });

  it("accepts any later end under an open-ended mandate", () => {
    const values = { ...complete(), validUntil: "2040-01-01" };
    expect(
      euPoaFormErrors(values, mandate({ validUntil: null }), today, known),
    ).toEqual({});
  });
});

describe("EU_POA_POWERS", () => {
  it("sends the six rulebook powers verbatim", () => {
    expect(EU_POA_POWERS).toHaveLength(6);
    expect(EU_POA_POWERS[3].value).toBe(
      "All legal transactions regarding cross-border conversions involving the Company",
    );
    expect(EU_POA_POWERS[4].value).toBe(
      "All legal transactions regarding cross border mergers involving the Company",
    );
  });
});
