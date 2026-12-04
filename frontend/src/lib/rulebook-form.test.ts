import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import type { RulebookField } from "../api/attestations";
import { en } from "../i18n/locales/en";
import { nl } from "../i18n/locales/nl";
import type { FormGroup } from "./rulebook-form";
import {
  applyClaims,
  buildClaims,
  emptyGroup,
  formErrors,
  hasValue,
  samplePlaceholder,
  withLockedClaims,
} from "./rulebook-form";

const representative: RulebookField = {
  key: "legal_representative",
  label: "Legal representative",
  type: "array",
  required: true,
  minItems: 1,
  item: {
    key: "",
    label: "",
    type: "object",
    required: true,
    variants: [
      {
        key: "natural_person",
        fields: [
          {
            key: "full_name",
            label: "Full name",
            type: "string",
            required: true,
          },
          {
            key: "date_of_birth",
            label: "Date of birth",
            type: "date",
            required: true,
          },
        ],
      },
      {
        key: "legal_person",
        fields: [
          { key: "name", label: "Name", type: "string", required: true },
        ],
      },
    ],
  },
};

const form: RulebookField[] = [
  {
    key: "issuing_authority",
    label: "Issuing authority",
    type: "string",
    required: true,
  },
  {
    key: "legal_person_name",
    label: "Legal person name",
    type: "string",
    required: true,
  },
  {
    key: "registration_member_state",
    label: "Member state",
    type: "string",
    required: true,
    pattern: "^[A-Z]{2}$",
  },
  {
    key: "legal_person_status",
    label: "Status",
    type: "string",
    enum: ["active", "inactive"],
  },
  {
    key: "share_capital",
    label: "Share capital",
    type: "object",
    fields: [
      { key: "amount", label: "Amount", type: "string", required: true },
    ],
  },
  {
    key: "ownership",
    label: "Ownership",
    type: "number",
    minimum: 0,
    maximum: 100,
  },
  {
    key: "website",
    label: "Website",
    type: "string",
    format: "uri",
  },
  { key: "renewal", label: "Renewal", type: "datetime" },
  representative,
];

const locked = { issuing_authority: "Acme B.V." };

function filled(): FormGroup {
  const group = emptyGroup(form);
  group.values.legal_person_name = "Supplier B.V.";
  group.values.registration_member_state = "NL";
  const reps = group.values.legal_representative as FormGroup[];
  reps[0].values.full_name = "Jan Jansen";
  reps[0].values.date_of_birth = "1980-01-01";
  return group;
}

describe("emptyGroup", () => {
  it("starts every value empty, with a required array at its minimum rows", () => {
    const group = emptyGroup(form);
    expect(group.values.legal_person_name).toBe("");
    const reps = group.values.legal_representative as FormGroup[];
    expect(reps).toHaveLength(1);
    expect(reps[0].variant).toBe("natural_person");
  });
});

describe("buildClaims", () => {
  it("leaves out empty optional claims and the claims the issuer sets", () => {
    expect(buildClaims(form, filled(), locked)).toEqual({
      legal_person_name: "Supplier B.V.",
      registration_member_state: "NL",
      legal_representative: [
        { full_name: "Jan Jansen", date_of_birth: "1980-01-01" },
      ],
    });
  });

  it("sends only the chosen variant's fields", () => {
    const group = filled();
    const rep = (group.values.legal_representative as FormGroup[])[0];
    rep.variant = "legal_person";
    rep.values.name = "Parent Holding B.V.";
    expect(buildClaims(form, group, locked).legal_representative).toEqual([
      { name: "Parent Holding B.V." },
    ]);
  });

  it("turns numbers into numbers and a date-time's date into UTC midnight", () => {
    const group = filled();
    group.values.ownership = "45.5";
    group.values.renewal = "2027-03-01";
    const claims = buildClaims(form, group, locked);
    expect(claims.ownership).toBe(45.5);
    expect(claims.renewal).toBe("2027-03-01T00:00:00Z");
  });
});

describe("withLockedClaims", () => {
  it("keeps the locked claims inside an object the form also fills", () => {
    expect(
      withLockedClaims(
        { issuer: { location_status: "registered" }, vat_id: "NL1" },
        { issuer: { country: "NL", name: "Yivi B.V." } },
      ),
    ).toEqual({
      issuer: {
        location_status: "registered",
        country: "NL",
        name: "Yivi B.V.",
      },
      vat_id: "NL1",
    });
  });

  it("lets a locked claim win, as the server does", () => {
    expect(withLockedClaims({ country: "BE" }, { country: "NL" })).toEqual({
      country: "NL",
    });
  });
});

describe("formErrors", () => {
  it("passes a filled form", () => {
    expect(formErrors(form, filled(), locked)).toEqual({});
  });

  it("names each failing field by its path", () => {
    const group = filled();
    group.values.legal_person_name = " ";
    group.values.registration_member_state = "nl";
    group.values.ownership = "120";
    group.values.website = "not a url";
    (group.values.legal_representative as FormGroup[])[0].values.full_name = "";
    expect(formErrors(form, group, locked)).toEqual({
      legal_person_name: "required",
      registration_member_state: "pattern",
      ownership: "maximum",
      website: "uri",
      "legal_representative.0.full_name": "required",
    });
  });

  it("checks an optional group only once something in it is filled", () => {
    const group = filled();
    expect(formErrors(form, group, locked).share_capital).toBeUndefined();
    (group.values.share_capital as FormGroup).values.amount = "";
    expect(
      formErrors(form, group, locked)["share_capital.amount"],
    ).toBeUndefined();
  });

  it("checks an e-mail address", () => {
    const fields: RulebookField[] = [
      { key: "email", label: "E-mail", type: "string", format: "email" },
    ];
    const errorFor = (email: string): string | undefined =>
      formErrors(fields, { values: { email }, variant: "" }, {}).email;
    expect(errorFor("post@example.nl")).toBeUndefined();
    for (const bad of [
      "post",
      "post@",
      "@example.nl",
      "post@example",
      "a@b@c.nl",
      "a b@c.nl",
      "post@example.",
    ]) {
      expect(errorFor(bad), bad).toBe("email");
    }
  });

  it("asks for the minimum number of rows", () => {
    const group = filled();
    group.values.legal_representative = [];
    expect(formErrors(form, group, locked).legal_representative).toBe(
      "minItems",
    );
  });
});

describe("samplePlaceholder", () => {
  const sample = {
    legal_person_name: "EUDI WALLET SOLUTIONS AS",
    renewal: "2027-03-01T00:00:00Z",
    legal_representative: [
      { full_name: "Lysende Blomst" },
      { name: "PARENT HOLDING AS" },
    ],
  };

  it("reads a nested value, through the array element that has it", () => {
    expect(samplePlaceholder(sample, ["legal_person_name"])).toBe(
      "EUDI WALLET SOLUTIONS AS",
    );
    expect(samplePlaceholder(sample, ["legal_representative", "name"])).toBe(
      "PARENT HOLDING AS",
    );
    expect(samplePlaceholder(sample, ["missing"])).toBeUndefined();
  });

  it("shows a date-time's date, as its field takes it", () => {
    expect(samplePlaceholder(sample, ["renewal"])).toBe("2027-03-01");
  });
});

describe("applyClaims", () => {
  it("fills empty fields, nested groups and rows from known claims", () => {
    const group = applyClaims(form, emptyGroup(form), {
      legal_person_name: "Supplier B.V.",
      share_capital: { amount: "1000" },
      legal_representative: [
        { full_name: "Jan Jansen", date_of_birth: "1980-01-01" },
        { name: "Parent Holding B.V." },
      ],
    });
    expect(group.values.legal_person_name).toBe("Supplier B.V.");
    expect((group.values.share_capital as FormGroup).values.amount).toBe(
      "1000",
    );
    const reps = group.values.legal_representative as FormGroup[];
    expect(reps).toHaveLength(2);
    expect(reps[0].variant).toBe("natural_person");
    expect(reps[0].values.full_name).toBe("Jan Jansen");
    expect(reps[1].variant).toBe("legal_person");
    expect(reps[1].values.name).toBe("Parent Holding B.V.");
  });

  it("keeps what the person issuing already typed", () => {
    const start = emptyGroup(form);
    start.values.legal_person_name = "Typed";
    const reps = start.values.legal_representative as FormGroup[];
    reps[0].values.full_name = "Typed person";
    const group = applyClaims(form, start, {
      legal_person_name: "Supplier B.V.",
      legal_representative: [{ full_name: "Jan Jansen" }],
    });
    expect(group.values.legal_person_name).toBe("Typed");
    expect(
      (group.values.legal_representative as FormGroup[])[0].values.full_name,
    ).toBe("Typed person");
  });
});

describe("hasValue", () => {
  it("tells a filled value from an empty one", () => {
    const group = filled();
    expect(hasValue(form[1], group.values.legal_person_name)).toBe(true);
    expect(hasValue(form[4], group.values.share_capital)).toBe(false);
  });
});

// The claim keys of the rulebooks the wizard issues, read from the vendored
// schemas, each need a label in both languages.
const HIDDEN = new Set([
  "vct",
  "iss",
  "sub",
  "iat",
  "nbf",
  "exp",
  "jti",
  "cnf",
  "status",
  "trust_anchor",
  "trust_anchor_url",
  "schema_version",
  "issuance_date",
]);
const SCHEMAS = [
  "ds004-eucc-sd-jwt.json",
  "vat-id-sd-jwt.json",
  "ubo-sd-jwt.json",
  "lei-sd-jwt.json",
];

function schemaNames(): { keys: Set<string>; options: Set<string> } {
  const keys = new Set<string>();
  const options = new Set<string>();
  const walk = (node: unknown): void => {
    if (Array.isArray(node)) {
      node.forEach(walk);
      return;
    }
    if (typeof node !== "object" || node === null) {
      return;
    }
    for (const [k, v] of Object.entries(node)) {
      if (k === "enum" && Array.isArray(v)) {
        v.forEach((option) => options.add(String(option)));
      }
      if (k === "properties" && typeof v === "object" && v !== null) {
        for (const [prop, sub] of Object.entries(
          v as Record<string, unknown>,
        )) {
          keys.add(prop);
          walk(sub);
        }
      } else {
        walk(v);
      }
    }
  };
  for (const file of SCHEMAS) {
    const url = new URL(
      `../../../backend/internal/attestation/rulebook/schemas/${file}`,
      import.meta.url,
    );
    const doc = JSON.parse(readFileSync(fileURLToPath(url), "utf8")) as {
      properties: Record<string, unknown>;
      $defs?: Record<string, unknown>;
    };
    for (const [k, v] of Object.entries(doc.properties)) {
      if (!HIDDEN.has(k)) {
        keys.add(k);
        walk(v);
      }
    }
    for (const [name, def] of Object.entries(doc.$defs ?? {})) {
      if (name.includes(".")) {
        keys.add(name.slice(name.lastIndexOf(".") + 1));
      }
      walk(def);
    }
  }
  return { keys, options };
}

describe("claim labels", () => {
  it("names every option in English and Dutch", () => {
    const enOptions: Record<string, string> =
      en.attestations.rulebookForm.options;
    const nlOptions: Record<string, string> =
      nl.attestations.rulebookForm.options;
    for (const option of schemaNames().options) {
      expect(enOptions[option], `en ${option}`).toBeTruthy();
      expect(nlOptions[option], `nl ${option}`).toBeTruthy();
    }
  });

  it("names every rulebook claim in English and Dutch", () => {
    const enLabels: Record<string, string> =
      en.attestations.rulebookForm.claims;
    const nlLabels: Record<string, string> =
      nl.attestations.rulebookForm.claims;
    for (const key of schemaNames().keys) {
      expect(enLabels[key], `en ${key}`).toBeTruthy();
      expect(nlLabels[key], `nl ${key}`).toBeTruthy();
    }
  });
});
