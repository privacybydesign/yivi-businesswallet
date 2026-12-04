import type { TFunction } from "i18next";
import type { Mandate, MandateAuthority } from "../api/mandates";
import { mandateGrantAvailability } from "./mandate";

// The six powers rb-eu-poa §4.4 allows. `value` is sent verbatim; the label is ours.
export const EU_POA_POWERS = [
  { key: "formation", value: "The formation of companies" },
  {
    key: "constitution",
    value:
      "Changes to the instrument of constitution of companies and the statutes if contained in a separate instrument",
  },
  {
    key: "branches",
    value: "Registration and closure of branches of the Company",
  },
  {
    key: "conversions",
    value:
      "All legal transactions regarding cross-border conversions involving the Company",
  },
  {
    key: "mergers",
    value:
      "All legal transactions regarding cross border mergers involving the Company",
  },
  {
    key: "divisions",
    value:
      "All legal transactions regarding cross border divisions involving the Company",
  },
] as const;

export const EU_POA_DOCUMENT_KINDS = [
  "passport",
  "national_id_card",
  "residence_permit",
  "driving_license",
] as const;

export const EU_POA_SUBSTITUTIONS = ["not_allowed", "allowed"] as const;

// The attorney is a member with an e-mail address, so the offer goes there.
export const EU_POA_DELIVERY = "email";

export function euPoaPowerLabel(value: string, t: TFunction): string {
  const power = EU_POA_POWERS.find((p) => p.value === value);
  return power ? t(`euPoa.powers.${power.key}`) : value;
}

export interface EuPoaPersonValues {
  dateOfBirth: string;
  placeOfBirth: string;
  documentKind: string;
  documentNumber: string;
  fullAddress: string;
}

export interface EuPoaFormValues {
  principal: EuPoaPersonValues;
  attorney: EuPoaPersonValues;
  company: {
    legalForm: string;
    registerName: string;
    registerLocation: string;
    registeredOffice: string;
    jurisdiction: string;
  };
  powers: string[];
  substitution: string;
  validUntil: string;
  signingPlace: string;
  applicableLaw: string;
}

const NL = "NL";

function emptyPerson(): EuPoaPersonValues {
  return {
    dateOfBirth: "",
    placeOfBirth: "",
    documentKind: EU_POA_DOCUMENT_KINDS[0],
    documentNumber: "",
    fullAddress: "",
  };
}

// The register name and jurisdiction default to the Dutch register this wallet reads.
export function emptyEuPoaForm(): EuPoaFormValues {
  return {
    principal: emptyPerson(),
    attorney: emptyPerson(),
    company: {
      legalForm: "",
      registerName: "Kamer van Koophandel",
      registerLocation: "",
      registeredOffice: "",
      jurisdiction: NL,
    },
    powers: [],
    substitution: EU_POA_SUBSTITUTIONS[0],
    validUntil: "",
    signingPlace: "",
    applicableLaw: NL,
  };
}

// The grantor is the principal, so only they may issue, and only while they could
// still grant it (the backend re-checks both).
export function euPoaMayIssue(
  mandate: Mandate,
  authority: MandateAuthority | undefined,
  callerUserId: string | undefined,
): boolean {
  return (
    authority !== undefined &&
    mandate.status === "active" &&
    mandateGrantAvailability(authority) === "available" &&
    callerUserId !== undefined &&
    mandate.grantorUserId === callerUserId
  );
}

export type EuPoaErrorKey =
  | "euPoa.errors.required"
  | "euPoa.errors.powerRequired"
  | "euPoa.errors.notInFuture"
  | "euPoa.errors.afterMandate";

// Which dates of birth the wallet already holds; those are not asked for.
export interface EuPoaKnown {
  principalDob: boolean;
  attorneyDob: boolean;
}

// Field paths ("attorney.documentNumber", "validUntil") to an error key. Dates are
// compared as YYYY-MM-DD in UTC, as the backend does.
export function euPoaFormErrors(
  values: EuPoaFormValues,
  mandate: Mandate,
  today: string,
  known: EuPoaKnown,
): Record<string, EuPoaErrorKey> {
  const errors: Record<string, EuPoaErrorKey> = {};
  const require = (path: string, value: string): void => {
    if (value.trim() === "") {
      errors[path] = "euPoa.errors.required";
    }
  };
  for (const role of ["principal", "attorney"] as const) {
    const person = values[role];
    const dobKnown =
      role === "principal" ? known.principalDob : known.attorneyDob;
    if (!dobKnown) {
      require(`${role}.dateOfBirth`, person.dateOfBirth);
    }
    require(`${role}.placeOfBirth`, person.placeOfBirth);
    require(`${role}.documentNumber`, person.documentNumber);
    require(`${role}.fullAddress`, person.fullAddress);
  }
  for (const [field, value] of Object.entries(values.company)) {
    require(`company.${field}`, value);
  }
  require("signingPlace", values.signingPlace);
  require("applicableLaw", values.applicableLaw);
  if (values.powers.length === 0) {
    errors.powers = "euPoa.errors.powerRequired";
  }

  if (values.validUntil === "") {
    errors.validUntil = "euPoa.errors.required";
  } else if (values.validUntil <= today) {
    errors.validUntil = "euPoa.errors.notInFuture";
  } else if (
    mandate.validUntil !== null &&
    values.validUntil > utcDay(mandate.validUntil)
  ) {
    errors.validUntil = "euPoa.errors.afterMandate";
  }
  return errors;
}

export function utcDay(iso: string): string {
  return new Date(iso).toISOString().slice(0, 10);
}
