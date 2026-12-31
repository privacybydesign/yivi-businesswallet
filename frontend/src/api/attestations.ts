import { z } from "zod";
import { absoluteApiUrl, request } from "./http";
import { auditEventSchema } from "./organization";
import type { AuditEvent } from "./organization";

// The value types an attribute may declare, mirroring the backend's
// SupportedAttributeTypes allow-list. The schema editor offers these as a
// dropdown; the backend rejects anything else on write.
export const SUPPORTED_ATTRIBUTE_TYPES = [
  "string",
  "integer",
  "number",
  "boolean",
  "date",
] as const;

export type AttestationAttributeType =
  (typeof SUPPORTED_ATTRIBUTE_TYPES)[number];

// One entry of an SD-JWT VC type metadata `display` array: a BCP-47 language
// tag paired with the text a wallet shows for that language. The credential
// display carries a `name`; a claim's display carries a `label`.
export const localizedNameSchema = z.object({
  lang: z.string(),
  name: z.string(),
});

export type LocalizedName = z.infer<typeof localizedNameSchema>;

export const localizedLabelSchema = z.object({
  lang: z.string(),
  label: z.string(),
});

export type LocalizedLabel = z.infer<typeof localizedLabelSchema>;

// A single attribute declared by an attestation schema: the disclosure key, a
// human label, the value type, whether it must be present when issuing, and
// optional per-language labels.
export const attestationAttributeSchema = z.object({
  key: z.string(),
  label: z.string(),
  type: z.string(),
  required: z.boolean(),
  display: z.array(localizedLabelSchema).optional(),
});

export type AttestationAttribute = z.infer<typeof attestationAttributeSchema>;

// Whether a schema/template describes a credential about a natural person or an
// organization. Drives how the issue wizard collects a recipient and how the
// credential is delivered (e-mail vs. QERDS).
export const attestationSubjectTypeSchema = z.enum([
  "natural_person",
  "organization",
]);

export type AttestationSubjectType = z.infer<
  typeof attestationSubjectTypeSchema
>;

// Subject-field tokens a template attribute can be bound to, so the issue wizard
// pre-fills that attribute from the recipient's known data. Kept in sync with the
// backend's SubjectSourceTokens vocabulary (internal/attestation/attestation.go).
// SUBJECT_SOURCE_FIELDS lists the tokens per subject type, in the order the
// template editor offers them; the editor maps each token to an i18n label.
export const SUBJECT_SOURCE_FIELDS: Record<AttestationSubjectType, string[]> = {
  natural_person: [
    "member.givenNames",
    "member.lastName",
    "member.fullName",
    "member.preferredName",
    "member.email",
    "member.phone",
    "member.role",
    "member.jobTitle",
    "member.department",
  ],
  organization: ["org.name", "org.kvkNumber", "org.euid", "org.digitalAddress"],
};

// The recipient data a source binding reads from. Fields are optional/nullable —
// a missing field resolves to an empty string (the wizard leaves the input blank).
export interface MemberSubject {
  givenNames?: string | null;
  lastName?: string | null;
  preferredName?: string | null;
  email?: string | null;
  phone?: string | null;
  role?: string | null;
  jobTitle?: string | null;
  departmentName?: string | null;
}

export interface OrgSubject {
  name?: string | null; // address-book display name
  legalName?: string | null;
  kvkNumber?: string | null;
  euid?: string | null;
  address?: string | null; // QERDS digital address
}

export type SubjectSourceValue =
  | { kind: "natural_person"; member: MemberSubject }
  | { kind: "organization"; org: OrgSubject };

// resolveSubjectSource returns the value a source token resolves to for the given
// recipient, or "" when the token is unknown for the subject or the field is empty.
export function resolveSubjectSource(
  token: string,
  subject: SubjectSourceValue,
): string {
  const value = (v: string | null | undefined): string => v ?? "";
  if (subject.kind === "natural_person") {
    const m = subject.member;
    switch (token) {
      case "member.givenNames":
        return value(m.givenNames);
      case "member.lastName":
        return value(m.lastName);
      case "member.fullName":
        return [m.givenNames, m.lastName]
          .map((p) => (p ?? "").trim())
          .filter(Boolean)
          .join(" ");
      case "member.preferredName":
        return value(m.preferredName);
      case "member.email":
        return value(m.email);
      case "member.phone":
        return value(m.phone);
      case "member.role":
        return value(m.role);
      case "member.jobTitle":
        return value(m.jobTitle);
      case "member.department":
        return value(m.departmentName);
      default:
        return "";
    }
  }
  const o = subject.org;
  switch (token) {
    case "org.name":
      return value(o.legalName) || value(o.name);
    case "org.kvkNumber":
      return value(o.kvkNumber);
    case "org.euid":
      return value(o.euid);
    case "org.digitalAddress":
      return value(o.address);
    default:
      return "";
  }
}

// A credential schema: the shape of an attestation (its VCT + attributes),
// independent of any issuance defaults. logoUri is the API path serving the
// uploaded credential image for the admin builder preview ("" when none); the
// generated issuer config bundle embeds the image as a data: URI for wallets.
export const attestationSchemaSchema = z.object({
  id: z.string(),
  organizationId: z.string(),
  vct: z.string(),
  displayName: z.string(),
  credentialConfigId: z.string(),
  attributes: z.array(attestationAttributeSchema),
  display: z.array(localizedNameSchema).optional(),
  subjectType: attestationSubjectTypeSchema,
  qualified: z.boolean(),
  status: z.string(),
  // The WE BUILD rulebook the schema was imported from; absent for a schema the
  // organization defined. A rulebook schema's vct and attributes are fixed.
  rulebook: z.string().optional(),
  logoUri: z.string(),
  createdAt: z.string(),
  updatedAt: z.string(),
});

export type AttestationSchema = z.infer<typeof attestationSchemaSchema>;

const attestationSchemaListSchema = z.array(attestationSchemaSchema);

// The credential-image change to apply after saving a schema: a File uploads a
// new image, "remove" clears the current one, and "keep" leaves it untouched.
export type SchemaLogoChange = File | "keep" | "remove";

// The backend returns the image as a path on the API; make it absolute so an
// <img> loads it from the API origin even when the SPA is served elsewhere.
function withAbsoluteLogo(schema: AttestationSchema): AttestationSchema {
  return schema.logoUri
    ? { ...schema, logoUri: absoluteApiUrl(schema.logoUri) }
    : schema;
}

// A template pairs a schema with issuance defaults (validity, key material,
// prefilled attributes) and is enriched server-side with the schema's fields.
export const attestationTemplateSchema = z.object({
  id: z.string(),
  organizationId: z.string(),
  schemaId: z.string(),
  name: z.string(),
  defaultAttributes: z.record(z.string(), z.string()).optional(),
  attributeSources: z.record(z.string(), z.string()).optional(),
  validitySeconds: z.number().optional(),
  keyMaterialId: z.string().optional(),
  status: z.string(),
  createdAt: z.string(),
  updatedAt: z.string(),
  vct: z.string(),
  displayName: z.string(),
  attributes: z.array(attestationAttributeSchema),
  subjectType: attestationSubjectTypeSchema,
  qualified: z.boolean(),
  // Set when the template's schema was imported from a WE BUILD rulebook.
  rulebook: z.string().optional(),
  issuedCount: z.number(),
});

export type AttestationTemplate = z.infer<typeof attestationTemplateSchema>;

const attestationTemplateListSchema = z.array(attestationTemplateSchema);

// An onboarding attestation is one template in the org's auto-issue set: the
// credentials issued to a new member when they accept an invitation.
export const onboardingAttestationSchema = z.object({
  templateId: z.string(),
  name: z.string(),
  vct: z.string(),
  displayName: z.string(),
  subjectType: attestationSubjectTypeSchema,
  position: z.number(),
});

export type OnboardingAttestation = z.infer<typeof onboardingAttestationSchema>;

const onboardingAttestationListSchema = z.array(onboardingAttestationSchema);

// Signing key material used to issue attestations: either wallet-managed or a
// qualified certificate held by a provider.
export const attestationKeySchema = z.object({
  id: z.string(),
  organizationId: z.string(),
  kind: z.string(),
  label: z.string(),
  providerRef: z.string().optional(),
  status: z.string(),
  createdAt: z.string(),
  updatedAt: z.string(),
});

export type AttestationKey = z.infer<typeof attestationKeySchema>;

const attestationKeyListSchema = z.array(attestationKeySchema);

// A ledger entry for an issued attestation, reconciled server-side on read.
export const issuedAttestationSchema = z.object({
  id: z.string(),
  organizationId: z.string(),
  templateId: z.string().optional(),
  schemaVct: z.string(),
  recipientKind: z.string(),
  recipientUserId: z.string().optional(),
  recipientRef: z.string(),
  // Strings for an organization-defined schema; any JSON value for a rulebook one.
  attributes: z.record(z.string(), z.unknown()),
  qualified: z.boolean(),
  status: z.string(),
  // The delivery channel the offer was routed over: "email", "qerds", or "none"
  // (shown as a QR directly, no message sent).
  delivery: z.string(),
  // The issuer reports the claim itself (the EU issuer), so it arrives as an event.
  claimReported: z.boolean().optional(),
  issuedByUserId: z.string().optional(),
  claimedAt: z.string().optional(),
  expiresAt: z.string().optional(),
  revokedAt: z.string().optional(),
  // Why the issuer revoked it; the holder was told this.
  revocationReason: z.string().optional(),
  cancelledAt: z.string().optional(),
  // The mandate an EU-PoA was issued from.
  mandateId: z.string().optional(),
  createdAt: z.string(),
  updatedAt: z.string(),
});

export type IssuedAttestation = z.infer<typeof issuedAttestationSchema>;

const issuedAttestationListSchema = z.array(issuedAttestationSchema);

// How a held credential arrived (backend/internal/attestation/held_store.go).
export const HELD_SOURCES = ["qerds", "openid4vci", "bootstrap"] as const;

export type HeldSource = (typeof HELD_SOURCES)[number];

// A credential the organization HOLDS (the "Received" facet). The claims live in
// the holder engine; this is the thin org-scoped index over it. displayName and
// logoUri are the credential's own type-metadata title and logo, resolved by the
// backend for the request's language ("" when the credential carried no such
// metadata — the UI then falls back to the VCT-derived name and shows no logo).
// issuerName is the issuer's localized display name, already falling back to the
// raw issuer identifier (issuer, a URL) server-side when the credential carried no
// issuer display metadata.
// expiresAt and revoked carry the validity the holder engine has stored: absent
// expiresAt means the credential does not expire, revoked means its last observed
// Token Status List bit read something other than valid.
export const heldAttestationSchema = z.object({
  id: z.string(),
  organizationId: z.string(),
  credentialRef: z.string(),
  vct: z.string(),
  issuer: z.string(),
  issuerName: z.string().default(""),
  source: z.enum(HELD_SOURCES),
  sourceMessageId: z.string().optional(),
  receivedAt: z.string(),
  createdAt: z.string(),
  displayName: z.string().default(""),
  logoUri: z.string().default(""),
  expiresAt: z.string().optional(),
  revoked: z.boolean().default(false),
  // What the wallet knows of the credential's integrity: its iat and format,
  // whether it carries a status list, and when that was last read.
  issuedAt: z.string().optional(),
  format: z.string().default(""),
  hasStatusList: z.boolean().default(false),
  statusCheckedAt: z.string().optional(),
});

export type HeldAttestation = z.infer<typeof heldAttestationSchema>;

const heldAttestationListSchema = z.array(heldAttestationSchema);

// An inbound credential offer waiting for the organization to accept or decline
// it (backend/internal/attestation/offer_store.go). Receiving an offer over QERDS
// does not add the credential to the wallet — accepting it does. The offer
// deeplink itself is never served: it is a bearer token, so the backend replays
// it server-side on accept.
export const credentialOfferSchema = z.object({
  id: z.string(),
  organizationId: z.string(),
  sourceMessageId: z.string(),
  senderOrgName: z.string().default(""),
  senderAddress: z.string().default(""),
  fromParty: z.string().default(""),
  credentialName: z.string().default(""),
  status: z.string(),
  // Absent on every offer this list serves: only pending ones are listed, and a
  // pending offer has no decision yet.
  decidedAt: z.string().optional(),
  receivedAt: z.string(),
  createdAt: z.string(),
});

export type CredentialOffer = z.infer<typeof credentialOfferSchema>;

const credentialOfferListSchema = z.array(credentialOfferSchema);

// One disclosed attribute of a held credential: its payload key, the issuer
// metadata display label (empty when the credential carries no label — the UI
// falls back to the key), and the value (any JSON type, rendered generically).
export const heldAttributeSchema = z.object({
  key: z.string(),
  label: z.string(),
  value: z.unknown(),
  // Labels of the claims inside an object or array value, keyed by their path
  // below key ("post_code", "[].full_name").
  nestedLabels: z.record(z.string(), z.string()).optional(),
});

export type HeldAttribute = z.infer<typeof heldAttributeSchema>;

// The detail view of a held credential: its index metadata, validity (see
// heldAttestationSchema) plus the disclosed attributes read from the holder engine,
// display-ordered and labelled server-side.
export const heldAttestationClaimsSchema = z.object({
  id: z.string(),
  vct: z.string(),
  issuer: z.string(),
  issuerName: z.string(),
  displayName: z.string().default(""),
  logoUri: z.string().default(""),
  source: z.string(),
  receivedAt: z.string(),
  expiresAt: z.string().optional(),
  revoked: z.boolean().default(false),
  // What the wallet knows of the credential's integrity: its iat and format,
  // whether it carries a status list, and when that was last read.
  issuedAt: z.string().optional(),
  format: z.string().default(""),
  hasStatusList: z.boolean().default(false),
  statusCheckedAt: z.string().optional(),
  attributes: z.array(heldAttributeSchema),
  // The WE BUILD rulebook the credential type belongs to, and where its claims
  // do not match that rulebook's schema.
  rulebook: z.string().optional(),
  rulebookViolations: z.array(z.string()).optional(),
});

export type HeldAttestationClaims = z.infer<typeof heldAttestationClaimsSchema>;

// The response to a POST issue: the ledger entry plus the wallet offer link
// (and an optional transaction code the recipient must enter).
export const issueResultSchema = issuedAttestationSchema.extend({
  offerUri: z.string(),
  txCode: z.string().optional(),
});

export type IssueResult = z.infer<typeof issueResultSchema>;

// The public view of an offered attestation, keyed by an opaque claim token.
// Served without a slug or authentication so a recipient can claim via a link.
export const attestationClaimSchema = z.object({
  status: z.string(),
  offerUri: z.string(),
  txCode: z.string().optional(),
  organizationName: z.string(),
  credentialName: z.string(),
});

export type AttestationClaim = z.infer<typeof attestationClaimSchema>;

export interface AttestationSchemaInput {
  vct: string;
  displayName: string;
  credentialConfigId: string;
  attributes: AttestationAttribute[];
  display?: LocalizedName[];
  subjectType: AttestationSubjectType;
  qualified: boolean;
  status?: string;
}

export interface AttestationSchemaUpdate {
  displayName: string;
  credentialConfigId: string;
  attributes: AttestationAttribute[];
  display?: LocalizedName[];
  subjectType: AttestationSubjectType;
  qualified: boolean;
  status: string;
}

export interface AttestationTemplateInput {
  schemaId: string;
  name: string;
  defaultAttributes?: Record<string, string>;
  attributeSources?: Record<string, string>;
  validitySeconds?: number;
  keyMaterialId?: string;
}

export interface AttestationTemplateUpdate {
  name: string;
  defaultAttributes?: Record<string, string>;
  attributeSources?: Record<string, string>;
  validitySeconds?: number;
  keyMaterialId?: string;
  status: string;
}

export interface AttestationKeyInput {
  kind: string;
  label: string;
  providerRef?: string;
}

export interface IssueAttestationInput {
  templateId: string;
  recipient: { kind: string; userId?: string; ref: string };
  attributes: Record<string, unknown>;
  // "email" (send a claim link) or "qr" (show the QR directly, no e-mail) for a
  // natural person; omitted for organizations (always delivered over QERDS).
  deliveryMethod?: "email" | "qr";
}

// lang is the active app language (from i18next); the backend resolves the
// held credentials' titles and logos in it, so switching language re-fetches
// localized metadata.
export function getHeldAttestations(
  slug: string,
  lang: string,
  signal?: AbortSignal,
): Promise<HeldAttestation[]> {
  return request(`${base(slug)}/held?lang=${encodeURIComponent(lang)}`, {
    schema: heldAttestationListSchema,
    signal,
  });
}

export function getHeldAttestationClaims(
  slug: string,
  heldId: string,
  lang: string,
  signal?: AbortSignal,
): Promise<HeldAttestationClaims> {
  return request(
    `${base(slug)}/held/${encodeURIComponent(heldId)}/claims?lang=${encodeURIComponent(lang)}`,
    {
      schema: heldAttestationClaimsSchema,
      signal,
    },
  );
}

export function deleteHeldAttestation(
  slug: string,
  heldId: string,
  signal?: AbortSignal,
): Promise<void> {
  return request(`${base(slug)}/held/${encodeURIComponent(heldId)}`, {
    schema: z.void(),
    method: "DELETE",
    signal,
  });
}

export function getCredentialOffers(
  slug: string,
  signal?: AbortSignal,
): Promise<CredentialOffer[]> {
  return request(`${base(slug)}/offers`, {
    schema: credentialOfferListSchema,
    signal,
  });
}

export function acceptCredentialOffer(
  slug: string,
  offerId: string,
  signal?: AbortSignal,
): Promise<HeldAttestation> {
  return request(`${base(slug)}/offers/${encodeURIComponent(offerId)}/accept`, {
    schema: heldAttestationSchema,
    method: "POST",
    signal,
  });
}

export function declineCredentialOffer(
  slug: string,
  offerId: string,
  signal?: AbortSignal,
): Promise<void> {
  return request(
    `${base(slug)}/offers/${encodeURIComponent(offerId)}/decline`,
    {
      schema: z.void(),
      method: "POST",
      signal,
    },
  );
}

// One claim of a rulebook's issue form, as the backend builds it from the
// rulebook's JSON schema (rulebook.Field).
export interface RulebookField {
  key: string;
  label: string;
  type: string;
  required?: boolean;
  enum?: string[];
  pattern?: string;
  format?: string;
  minLength?: number;
  minimum?: number;
  maximum?: number;
  minItems?: number;
  fields?: RulebookField[];
  variants?: RulebookVariant[];
  item?: RulebookField;
}

export interface RulebookVariant {
  key: string;
  fields: RulebookField[];
}

export const rulebookFieldSchema: z.ZodType<RulebookField> = z.lazy(() =>
  z.object({
    key: z.string(),
    label: z.string(),
    type: z.string(),
    required: z.boolean().optional(),
    enum: z.array(z.string()).optional(),
    pattern: z.string().optional(),
    format: z.string().optional(),
    minLength: z.number().optional(),
    minimum: z.number().optional(),
    maximum: z.number().optional(),
    minItems: z.number().optional(),
    fields: z.array(rulebookFieldSchema).optional(),
    variants: z
      .array(
        z.object({ key: z.string(), fields: z.array(rulebookFieldSchema) }),
      )
      .optional(),
    item: rulebookFieldSchema.optional(),
  }),
);

// A WE BUILD attestation rulebook a schema can be imported from: its issue form,
// a sample of valid claims for the form's placeholders, and the issuer claims the
// server sets from the calling organization.
export const attestationRulebookSchema = z.object({
  id: z.string(),
  vct: z.string(),
  name: z.string(),
  subjectType: attestationSubjectTypeSchema,
  upstream: z.string(),
  attributes: z.array(attestationAttributeSchema),
  sample: z.record(z.string(), z.unknown()),
  form: z.array(rulebookFieldSchema),
  issuerClaims: z.record(z.string(), z.unknown()),
});

export type AttestationRulebook = z.infer<typeof attestationRulebookSchema>;

const attestationRulebookListSchema = z.array(attestationRulebookSchema);

export function getAttestationRulebooks(
  slug: string,
  signal?: AbortSignal,
): Promise<AttestationRulebook[]> {
  return request(`${base(slug)}/rulebooks`, {
    schema: attestationRulebookListSchema,
    signal,
  });
}

// The issuer's newest request for the recipient's company data (its EBWOID),
// sent as an org-to-org credential request.
export const EBWOID_VCT = "uri:eu.ebw.oid.1";
export const EBWOID_CLAIMS = ["id", "name"];

const recipientRequestSchema = z.object({
  status: z.enum(["sent", "completed", "failed", "expired"]),
  respondedAt: z.string().optional(),
});

export type RecipientRequest = z.infer<typeof recipientRequestSchema>;

// What the issue form fills in for a recipient organization: the issuing
// organization's own address book, and the register's data once the recipient
// shared it.
export const rulebookRecipientSchema = z.object({
  claims: z.record(z.string(), z.unknown()),
  request: recipientRequestSchema.nullable(),
});

export type RulebookRecipient = z.infer<typeof rulebookRecipientSchema>;

export function getRulebookRecipient(
  slug: string,
  rulebookId: string,
  address: string,
  signal?: AbortSignal,
): Promise<RulebookRecipient> {
  return request(
    `${base(slug)}/rulebooks/${encodeURIComponent(rulebookId)}/recipient?address=${encodeURIComponent(address)}`,
    { schema: rulebookRecipientSchema, signal },
  );
}

export async function importAttestationRulebook(
  slug: string,
  rulebookId: string,
  signal?: AbortSignal,
): Promise<AttestationSchema> {
  const schema = await request(
    `${base(slug)}/rulebooks/${encodeURIComponent(rulebookId)}/import`,
    {
      schema: attestationSchemaSchema,
      method: "POST",
      signal,
    },
  );
  return withAbsoluteLogo(schema);
}

function base(slug: string): string {
  return `/api/v1/orgs/${encodeURIComponent(slug)}/attestations`;
}

export async function getAttestationSchemas(
  slug: string,
  signal?: AbortSignal,
): Promise<AttestationSchema[]> {
  const schemas = await request(`${base(slug)}/schemas`, {
    schema: attestationSchemaListSchema,
    signal,
  });
  return schemas.map(withAbsoluteLogo);
}

export async function getAttestationSchema(
  slug: string,
  schemaId: string,
  signal?: AbortSignal,
): Promise<AttestationSchema> {
  const schema = await request(
    `${base(slug)}/schemas/${encodeURIComponent(schemaId)}`,
    {
      schema: attestationSchemaSchema,
      signal,
    },
  );
  return withAbsoluteLogo(schema);
}

export async function createAttestationSchema(
  slug: string,
  input: AttestationSchemaInput,
  signal?: AbortSignal,
): Promise<AttestationSchema> {
  const schema = await request(`${base(slug)}/schemas`, {
    schema: attestationSchemaSchema,
    method: "POST",
    body: input,
    signal,
  });
  return withAbsoluteLogo(schema);
}

export async function updateAttestationSchema(
  slug: string,
  schemaId: string,
  input: AttestationSchemaUpdate,
  signal?: AbortSignal,
): Promise<AttestationSchema> {
  const schema = await request(
    `${base(slug)}/schemas/${encodeURIComponent(schemaId)}`,
    {
      schema: attestationSchemaSchema,
      method: "PATCH",
      body: input,
      signal,
    },
  );
  return withAbsoluteLogo(schema);
}

// Uploads, replaces or clears a schema's credential image via the multipart logo
// sub-resource. A File replaces the image; "remove" clears it; "keep" is a no-op
// the caller should skip.
export async function uploadAttestationSchemaLogo(
  slug: string,
  schemaId: string,
  change: Exclude<SchemaLogoChange, "keep">,
  signal?: AbortSignal,
): Promise<AttestationSchema> {
  const form = new FormData();
  if (change instanceof File) {
    form.append("logo", change);
  } else {
    form.append("removeLogo", "true");
  }
  const schema = await request(
    `${base(slug)}/schemas/${encodeURIComponent(schemaId)}/logo`,
    {
      schema: attestationSchemaSchema,
      method: "PUT",
      body: form,
      signal,
    },
  );
  return withAbsoluteLogo(schema);
}

// The Veramo issuer GitOps config generated from a schema: the metadata fragment
// (keyed by credential config id, merged into conf/metadata/<instance>.json) and
// a VCT document. Committing this to the issuer's ops repo is what makes the
// schema's translations show in a wallet — the issuer's runtime config API is
// disabled in the deployment, so display is provisioned by files. The inner
// documents are opaque here (passed through verbatim for the operator to copy).
export const attestationIssuerConfigSchema = z.object({
  credentialConfigId: z.string(),
  metadata: z.record(z.string(), z.unknown()),
  vct: z.unknown(),
});

export type AttestationIssuerConfig = z.infer<
  typeof attestationIssuerConfigSchema
>;

export function getAttestationSchemaIssuerConfig(
  slug: string,
  schemaId: string,
  signal?: AbortSignal,
): Promise<AttestationIssuerConfig> {
  return request(
    `${base(slug)}/schemas/${encodeURIComponent(schemaId)}/issuer-config`,
    {
      schema: attestationIssuerConfigSchema,
      signal,
    },
  );
}

export function deleteAttestationSchema(
  slug: string,
  schemaId: string,
  signal?: AbortSignal,
): Promise<void> {
  return request(`${base(slug)}/schemas/${encodeURIComponent(schemaId)}`, {
    schema: z.void(),
    method: "DELETE",
    signal,
  });
}

export function getAttestationTemplates(
  slug: string,
  signal?: AbortSignal,
): Promise<AttestationTemplate[]> {
  return request(`${base(slug)}/templates`, {
    schema: attestationTemplateListSchema,
    signal,
  });
}

export function getAttestationTemplate(
  slug: string,
  templateId: string,
  signal?: AbortSignal,
): Promise<AttestationTemplate> {
  return request(`${base(slug)}/templates/${encodeURIComponent(templateId)}`, {
    schema: attestationTemplateSchema,
    signal,
  });
}

export function createAttestationTemplate(
  slug: string,
  input: AttestationTemplateInput,
  signal?: AbortSignal,
): Promise<AttestationTemplate> {
  return request(`${base(slug)}/templates`, {
    schema: attestationTemplateSchema,
    method: "POST",
    body: input,
    signal,
  });
}

export function updateAttestationTemplate(
  slug: string,
  templateId: string,
  input: AttestationTemplateUpdate,
  signal?: AbortSignal,
): Promise<AttestationTemplate> {
  return request(`${base(slug)}/templates/${encodeURIComponent(templateId)}`, {
    schema: attestationTemplateSchema,
    method: "PATCH",
    body: input,
    signal,
  });
}

export function deleteAttestationTemplate(
  slug: string,
  templateId: string,
  signal?: AbortSignal,
): Promise<void> {
  return request(`${base(slug)}/templates/${encodeURIComponent(templateId)}`, {
    schema: z.void(),
    method: "DELETE",
    signal,
  });
}

export function getOnboardingAttestations(
  slug: string,
  signal?: AbortSignal,
): Promise<OnboardingAttestation[]> {
  return request(`${base(slug)}/onboarding`, {
    schema: onboardingAttestationListSchema,
    signal,
  });
}

export function setOnboardingAttestations(
  slug: string,
  templateIds: string[],
  signal?: AbortSignal,
): Promise<OnboardingAttestation[]> {
  return request(`${base(slug)}/onboarding`, {
    schema: onboardingAttestationListSchema,
    method: "PUT",
    body: { templateIds },
    signal,
  });
}

export function getAttestationKeys(
  slug: string,
  signal?: AbortSignal,
): Promise<AttestationKey[]> {
  return request(`${base(slug)}/keys`, {
    schema: attestationKeyListSchema,
    signal,
  });
}

export function createAttestationKey(
  slug: string,
  input: AttestationKeyInput,
  signal?: AbortSignal,
): Promise<AttestationKey> {
  return request(`${base(slug)}/keys`, {
    schema: attestationKeySchema,
    method: "POST",
    body: input,
    signal,
  });
}

export function suspendAttestationKey(
  slug: string,
  keyId: string,
  signal?: AbortSignal,
): Promise<AttestationKey> {
  return request(`${base(slug)}/keys/${encodeURIComponent(keyId)}/suspend`, {
    schema: attestationKeySchema,
    method: "POST",
    signal,
  });
}

export function revokeAttestationKey(
  slug: string,
  keyId: string,
  signal?: AbortSignal,
): Promise<AttestationKey> {
  return request(`${base(slug)}/keys/${encodeURIComponent(keyId)}/revoke`, {
    schema: attestationKeySchema,
    method: "POST",
    signal,
  });
}

export function getIssuedAttestations(
  slug: string,
  signal?: AbortSignal,
): Promise<IssuedAttestation[]> {
  return request(base(slug), {
    schema: issuedAttestationListSchema,
    signal,
  });
}

export function getIssuedAttestation(
  slug: string,
  issuedId: string,
  signal?: AbortSignal,
): Promise<IssuedAttestation> {
  return request(`${base(slug)}/${encodeURIComponent(issuedId)}`, {
    schema: issuedAttestationSchema,
    signal,
  });
}

export function issueAttestation(
  slug: string,
  input: IssueAttestationInput,
  signal?: AbortSignal,
): Promise<IssueResult> {
  return request(base(slug), {
    schema: issueResultSchema,
    method: "POST",
    body: input,
    signal,
  });
}

export function revokeIssuedAttestation(
  slug: string,
  issuedId: string,
  reason: string,
  signal?: AbortSignal,
): Promise<IssuedAttestation> {
  return request(`${base(slug)}/${encodeURIComponent(issuedId)}/revoke`, {
    schema: issuedAttestationSchema,
    method: "POST",
    body: { reason },
    signal,
  });
}

export function cancelIssuedAttestation(
  slug: string,
  issuedId: string,
  signal?: AbortSignal,
): Promise<IssuedAttestation> {
  return request(`${base(slug)}/${encodeURIComponent(issuedId)}/cancel`, {
    schema: issuedAttestationSchema,
    method: "POST",
    signal,
  });
}

// Public, unauthenticated: fetches an offered attestation by its claim token.
export function getAttestationClaim(
  token: string,
  signal?: AbortSignal,
): Promise<AttestationClaim> {
  return request(`/api/v1/attestations/claim/${encodeURIComponent(token)}`, {
    schema: attestationClaimSchema,
    signal,
  });
}

// A held credential's trail, oldest first: received and status changes. A
// removed credential is not found, so its removal is never in it.
export function getHeldAttestationHistory(
  slug: string,
  heldId: string,
  signal?: AbortSignal,
): Promise<AuditEvent[]> {
  return request(`${base(slug)}/held/${encodeURIComponent(heldId)}/history`, {
    schema: z
      .object({ events: z.array(auditEventSchema) })
      .transform((page) => page.events),
    signal,
  });
}

// Re-reads this credential's issuer status list; answers whether it changed
// state.
export function recheckHeldAttestation(
  slug: string,
  heldId: string,
  signal?: AbortSignal,
): Promise<boolean> {
  return request(`${base(slug)}/held/${encodeURIComponent(heldId)}/recheck`, {
    schema: z.object({ changed: z.boolean() }).transform((r) => r.changed),
    method: "POST",
    body: {},
    signal,
  });
}
