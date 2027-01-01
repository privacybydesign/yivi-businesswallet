import { z } from "zod";
import type { Language } from "../i18n/language";
import { absoluteApiUrl, request } from "./http";
import { browserKey } from "../lib/browser-key";
import { auditEventSchema } from "./organization";
import type { AuditEvent } from "./organization";

// Identity proofing: flows defined by org admins, who choose which members may
// use them and which is the default, the org's settings, API keys and webhook
// endpoint, and requests any member can send, to a member or an external
// person. Only a request's outcome and assurance level come back, plus, for an
// approved external person, the name on their document for a limited time.
//
// Step, check and status values are plain strings rather than zod enums, so a
// value the backend adds never breaks the page. The few closed sets that stay
// enums fall back (.catch) to their most conservative value on one they do not
// know, for the same reason.

const assuranceTierSchema = z.object({
  level: z.string(),
  minPercent: z.number(),
});

export type ProofingAssuranceTier = z.infer<typeof assuranceTierSchema>;

// Whether a flow has the diploma step: once their identity is approved, its
// subject must add their DUO diploma extracts (the PDFs from mijn.duo.nl),
// checked by the wallet.
export const DIPLOMA_MODES = ["off", "required", "always_review"] as const;
// An unknown mode reads as required: the page then asks for diplomas rather
// than silently skipping a step the backend enforces.
const diplomaModeSchema = z.enum(DIPLOMA_MODES).catch("required");

// Whether a flow has the address step: once their identity is approved, its
// subject enters their postal address. It is what they declare, not read off
// a document. always_review also sends every address to a reviewer.
const ADDRESS_MODES = ["off", "required", "always_review"] as const;
// An unknown mode reads as required, as diplomaModeSchema.
const addressModeSchema = z.enum(ADDRESS_MODES).catch("required");
export type AddressMode = z.infer<typeof addressModeSchema>;

// How an address was checked when it was kept: found in the Dutch address
// register, Dutch but the register could not be asked, outside the
// Netherlands, or the same as or other than the registered (BRP) address the
// Yivi app disclosed. An address kept before addresses were checked has none.
export const ADDRESS_VERIFICATIONS = [
  "verified",
  "unchecked",
  "unsupported",
  "registered",
  "registered_mismatch",
] as const;
export type AddressVerification = (typeof ADDRESS_VERIFICATIONS)[number];

// Where an address that waits for a reviewer stands: a self-declared one, or
// one other than the registered address. An unknown state reads as none.
export const ADDRESS_REVIEWS = [
  "pending",
  "confirmed",
  "rejected",
  "lapsed",
] as const;
export type AddressReviewState = (typeof ADDRESS_REVIEWS)[number];

// The parts of a session a reviewer decides on: the identity as a whole, a
// data request, or an extra step.
export const REVIEW_KINDS = [
  "identity",
  "address",
  "employment",
  "diplomas",
  "data_request",
] as const;
export type ReviewKind = (typeof REVIEW_KINDS)[number];
// The kinds a step's own review is of, beside the session's outcome.
export type StepReviewKind = Extract<
  ReviewKind,
  "address" | "employment" | "diplomas"
>;

// An extra step of a session: where it stands, until when it takes input
// while open, and why one did not pass.
const proofingStepSchema = z.object({
  kind: z.string(),
  state: z.string(),
  until: z.string().optional(),
  code: z.string().optional(),
  reviewed: z.boolean().optional(),
});

export type ProofingStep = z.infer<typeof proofingStepSchema>;

// A reviewer's decision on a request: its session's review or a step's (its
// address, its Verzekeringsbericht), the outcome, why, by whom and when.
const proofingDecisionSchema = z.object({
  kind: z.enum(["review", "address", "employment", "diplomas"]),
  outcome: z.string(),
  reason: z.string().optional(),
  errorCode: z.string().optional(),
  decidedBy: z.string().optional(),
  decidedAt: z.string(),
});

const postalAddressSchema = z.object({
  street: z.string(),
  houseNumber: z.string(),
  postalCode: z.string(),
  city: z.string(),
  country: z.string(),
});

// The postal address a subject entered; registered is the BRP address a
// registered_mismatch differs from.
const proofingAddressSchema = postalAddressSchema.extend({
  verification: z.enum(ADDRESS_VERIFICATIONS).optional().catch(undefined),
  registered: postalAddressSchema.optional(),
});

export type ProofingAddress = z.infer<typeof proofingAddressSchema>;
// What the address step sends; the backend sets the verification.
export type ProofingAddressInput = Omit<
  ProofingAddress,
  "verification" | "registered"
>;

// An address as the Dutch address register writes it.
const registerAddressSchema = z.object({
  street: z.string(),
  houseNumber: z.string(),
  postalCode: z.string(),
  city: z.string(),
});

export type RegisterAddress = z.infer<typeof registerAddressSchema>;

// Whether a flow has the employment step: once their identity is approved,
// its subject uploads their UWV Verzekeringsbericht (the sealed PDF from
// mijn.uwv.nl), checked by the wallet. always_review also sends every kept
// statement to a reviewer.
const EMPLOYMENT_MODES = ["off", "required", "always_review"] as const;
// An unknown mode reads as required, as diplomaModeSchema.
const employmentModeSchema = z.enum(EMPLOYMENT_MODES).catch("required");
export type EmploymentMode = z.infer<typeof employmentModeSchema>;

// The relation kinds a Verzekeringsbericht holds, as the backend names them
// (employment.Kind*). Sick pay through the employer is kept as that job.
export const EMPLOYMENT_KIND = {
  employment: "employment",
  benefit: "benefit",
  otherIncome: "other_income",
} as const;

// The employment relations a UWV Verzekeringsbericht lists, as of the date
// UWV made it; relations is empty when it lists none.
const proofingEmploymentSchema = z.object({
  statementDate: z.string(),
  // A current relation that is not a benefit; without one the session goes
  // to review.
  employed: z.boolean(),
  relations: z.array(
    z.object({
      // employment, benefit (paid by UWV) or other_income (paid without
      // hours worked).
      kind: z.string(),
      // The employer, or "UWV" for a benefit, never the benefit's name.
      employer: z.string(),
      // "" for a UWV benefit.
      payrollTaxNumber: z.string(),
      // "" when the statement gives none.
      contractForm: z.string(),
      from: z.string(),
      to: z.string(),
    }),
  ),
});

export type ProofingEmployment = z.infer<typeof proofingEmploymentSchema>;

// Whether a flow has the VOG step: once their identity check finished, its
// subject uploads their VOG (Verklaring Omtrent het Gedrag), which
// validatie.nl confirms and the wallet matches with the identity.
const VOG_MODES = ["off", "required"] as const;
// An unknown mode reads as required, as diplomaModeSchema. Absent (a request
// or page from before the step) reads as off where it is used.
const vogModeSchema = z.enum(VOG_MODES).catch("required");
export type VogMode = z.infer<typeof vogModeSchema>;

// What a request keeps of a VOG: the day Justis issued it and the screening
// codes it covers; never the kenmerk or the holder.
const proofingVogSchema = z.object({
  issueDate: z.string(),
  aspectCodes: z.array(z.string()),
  profileCodes: z.array(z.string()),
});

export type ProofingVog = z.infer<typeof proofingVogSchema>;

// What a flow's sessions are for: an identity check, or an external person
// asking for the data held of them ("see my data") or for its erasure
// ("delete my data"). A data request goes to review once the person is
// proven, with the org's sessions of that person. The data requests are every
// org's own flows (DATA_REQUEST_KINDS), not flows an admin sets up: they are
// never in the flow list, and the backend has them at data-request-flows.
export const DATA_REQUEST_KINDS = ["data_access", "data_erasure"] as const;
export type DataRequestKind = (typeof DATA_REQUEST_KINDS)[number];
export const FLOW_KINDS = ["identity", ...DATA_REQUEST_KINDS] as const;
const flowKindSchema = z.enum(FLOW_KINDS).catch("identity");
export type FlowKind = z.infer<typeof flowKindSchema>;

export function isDataRequest(
  kind: FlowKind | undefined,
): kind is DataRequestKind {
  return kind === "data_access" || kind === "data_erasure";
}
export type DiplomaMode = z.infer<typeof diplomaModeSchema>;

// A DUO diploma extract a session holds: what DUO printed about the
// qualification, checked against DUO's signature and the proofed identity.
const proofingDiplomaSchema = z.object({
  documentType: z.string(),
  qualification: z.string(),
  profiles: z.array(z.string()),
  institution: z.string(),
  placeOfIssue: z.string(),
  dateAwarded: z.string(),
  nlqfLevel: z.string().optional(),
  eqfLevel: z.string().optional(),
  // The number duo.nl/diplomacontrole checks.
  documentNumber: z.string(),
  signedAt: z.string().optional(),
  addedAt: z.string(),
});

export type ProofingDiploma = z.infer<typeof proofingDiplomaSchema>;

// An extract as the hosted page lists it: only what the subject needs to
// recognise it, never its document number, since the link's token alone
// opens the page.
const hostedDiplomaSchema = proofingDiplomaSchema.pick({
  qualification: true,
  institution: true,
  dateAwarded: true,
  nlqfLevel: true,
});

export type HostedDiploma = z.infer<typeof hostedDiplomaSchema>;

// Why each requested item is collected, by item and then language: what the
// person reads before they start.
const attributeReasonsSchema = z.record(
  z.string(),
  z.record(z.string(), z.string()),
);

export type AttributeReasons = z.infer<typeof attributeReasonsSchema>;

// A flow version as the proofing service stores it. The id is stable across
// versions; exactly one version is active, the one new requests run.
// What the maker of a flow picked themselves, next to what its level and items
// bring; "" is a document method nobody picked.
const flowChosenSchema = z.object({
  details: z.boolean(),
  holder: z.boolean(),
  documentMethod: z.enum(["", "chip", "photo", "both", "none"]),
  chipAuthentication: z.boolean(),
});

export type FlowChosen = z.infer<typeof flowChosenSchema>;

const proofingFlowSchema = z.object({
  id: z.string(),
  version: z.number(),
  active: z.boolean(),
  name: z.string(),
  steps: z.array(z.string()),
  // The engine's answer: the page runs every step itself, no app is chosen.
  // Absent is false.
  browserOnly: z.boolean().optional(),
  // Whether that app can run the flow, as the service decides it.
  yiviApp: z.boolean().optional(),
  idemApp: z.boolean().optional(),
  requestedAttributes: z.array(z.string()).optional(),
  ageOver: z.number().optional(),
  // Absent for a version saved before reasons existed.
  attributeReasons: attributeReasonsSchema.optional(),
  selfieLocation: z.string().optional(),
  // "regula", "engine", or absent for the proofing service's default.
  faceProvider: z.string().optional(),
  // The document scan service of the document photo: "idscan", "regula", or
  // absent for the deployment's default.
  documentProvider: z.string().optional(),
  // The apps a session may run in ("idem", "yivi"); absent allows both.
  apps: z.array(z.string()).optional(),
  acceptedDocumentTypes: z.array(z.string()).optional(),
  acceptedIssuingCountries: z.array(z.string()).optional(),
  requiredChecks: z.array(z.string()).optional(),
  checkThresholds: z.record(z.string(), z.number()).optional(),
  requiredAssuranceLevel: z.string().optional(),
  bsnPolicy: z.string().optional(),
  keepFacePhotos: z.boolean().optional(),
  blurBsn: z.boolean().optional(),
  blurPortrait: z.boolean().optional(),
  retentionOverrideSeconds: z.number().optional(),
  sessionTtlSeconds: z.number().optional(),
  assuranceTiers: z.array(assuranceTierSchema).optional(),
  legalBasis: z.string().optional(),
  processingPurpose: z.string().optional(),
  alwaysReview: z.boolean().optional(),
  chosen: flowChosenSchema.optional(),
  createdAt: z.string(),
  // False for a flow a recipient cannot finish with only the vcmrtd app.
  completable: z.boolean(),
  // A flow that matches the face without reading the chip: every session on
  // it carries the sender's own photo, sent through the API.
  // Absent on a single version (created, edited, a version list).
  needsReferencePhoto: z.boolean().optional(),
  // The admin made it available to members; default is the org's one default,
  // the one a request form preselects, whoever may use it. A member's list
  // only holds allowed flows.
  allowed: z.boolean(),
  default: z.boolean(),
  // The most days an external person's data is kept on this flow: the flow's
  // retention, else the org's, plus the engine's extra day. Absent on a single
  // version.
  retentionDays: z.number().optional(),
  // Absent on a single version (created, edited, a version list): the flow
  // list carries it.
  diplomaMode: diplomaModeSchema.optional(),
  // Absent on a single version, as diplomaMode.
  addressMode: addressModeSchema.optional(),
  // Absent on a single version, as diplomaMode.
  employmentMode: employmentModeSchema.optional(),
  // Absent on a single version, as diplomaMode.
  vogMode: vogModeSchema.optional(),
  // Absent on a single version, as diplomaMode.
  kind: flowKindSchema.optional(),
  // The flow's "Allow sending this flow as a link" switch: off, the send
  // form offers only Show on this screen. Absent on a single version, as
  // diplomaMode.
  hostedEnabled: z.boolean().optional(),
  // The page the flow's links send the person back to. Absent for none and on
  // a single version, as diplomaMode.
  hostedReturnUrl: z.string().optional(),
  // The brand the flow's sessions wear by default; absent for none.
  brandId: z.string().optional(),
});

export type ProofingFlow = z.infer<typeof proofingFlowSchema>;

// Whether a session's document photo, taken in the browser by the ID scan,
// is still to come (pending) or in; absent when the flow takes none.
const documentScanSchema = z
  .enum(["pending", "done"])
  .optional()
  .catch(undefined);

const proofingRequestSchema = z.object({
  id: z.string(),
  // The member who sent it; absent for one the API created, and once that
  // member's account is gone.
  requestedById: z.string().optional(),
  requestedByName: z.string(),
  // Set for a request the org's software created with one of its keys.
  apiKeyName: z.string().optional(),
  subjectUserId: z.string().optional(),
  // Whether the request went to an external person, not a member.
  external: z.boolean(),
  subjectName: z.string(),
  subjectEmail: z.string(),
  proofedName: z.string().optional(),
  flowId: z.string(),
  flowName: z.string(),
  flowVersion: z.number().optional(),
  // The app the subject used ("idem_app", "yivi_app", "browser"); absent while
  // nobody opened the session.
  method: z.string().optional(),
  status: z.string(),
  assuranceLevel: z.string().optional(),
  eidasLevel: z.string().optional(),
  // The level the flow demanded at send; absent when it demanded none.
  requiredAssuranceLevel: z.string().optional(),
  errorCode: z.string().optional(),
  linkExpiresAt: z.string(),
  createdAt: z.string(),
  completedAt: z.string().optional(),
  // When the session's personal data is due to be purged; purgedAt once it was.
  purgeAt: z.string().optional(),
  purgedAt: z.string().optional(),
  // Whether the session asks for diploma extracts, the ones it holds, and
  // until when the subject can add one (absent until approved).
  diplomaMode: diplomaModeSchema,
  diplomas: z.array(proofingDiplomaSchema),
  diplomasUntil: z.string().optional(),
  // Whether the session asks for the postal address, the one entered, and
  // until when the subject can enter it (absent until approved, and once
  // entered).
  addressMode: addressModeSchema,
  address: proofingAddressSchema.optional(),
  addressUntil: z.string().optional(),
  // A self-declared address, or one other than the registered address, waits
  // for a reviewer: pending until confirmed or rejected. The session keeps its
  // outcome.
  addressReview: z.enum(ADDRESS_REVIEWS).optional().catch(undefined),
  // When a reviewer decided it.
  addressReviewedAt: z.string().optional(),
  // When the first waiting step review lapses unanswered.
  stepReviewDueAt: z.string().optional(),
  // When a reviewer last decided the identity.
  identityReviewedAt: z.string().optional(),
  // What reviewers decided, with their reasons, oldest first: only on the
  // single request, for an admin or a reviewer.
  decisions: z.array(proofingDecisionSchema).optional(),
  // Whether the session asks for the UWV Verzekeringsbericht, the employment
  // kept from it, and until when the subject can upload it (absent until
  // approved, and once kept).
  employmentMode: employmentModeSchema,
  employment: proofingEmploymentSchema.optional(),
  employmentUntil: z.string().optional(),
  // Whether the session asks for a VOG, what was kept of it, and until when
  // the subject can upload it (absent until approved, and once kept).
  vogMode: vogModeSchema.optional(),
  vog: proofingVogSchema.optional(),
  vogUntil: z.string().optional(),
  // Whether the flow's document photo, taken in the browser by the ID scan,
  // is still to come; absent when the flow takes none.
  documentScan: documentScanSchema,
  // An Idem session whose app did its part: the ID scan, after it, is next.
  appDone: z.boolean().optional(),
  // Why the kept Verzekeringsbericht went to review (no_current_employment,
  // current_benefit, current_other_income); absent otherwise. Its review
  // waits or was decided as employmentReview, beside the session's outcome.
  reviewReason: z.string().optional(),
  employmentReview: z.enum(ADDRESS_REVIEWS).optional().catch(undefined),
  employmentReviewedAt: z.string().optional(),
  // Where the kept diploma extracts' review stands, on a flow that sends
  // them to one, and when it was decided or lapsed.
  diplomasReview: z.enum(ADDRESS_REVIEWS).optional().catch(undefined),
  diplomasReviewedAt: z.string().optional(),
  // How many extracts, and whether the statement, wait for a reviewer to
  // check their seal again: it could not be checked at upload. Their step
  // cannot be confirmed before.
  uncheckedDiplomas: z.number().optional(),
  uncheckedEmployment: z.boolean().optional(),
  // Those files, waiting or decided: outcome is empty while one waits, then
  // kept, not_checked, or why it was refused.
  sealChecks: z
    .array(
      z.object({
        kind: z.enum(["diplomas", "employment"]),
        fileName: z.string(),
        outcome: z.string(),
        uploadedAt: z.string(),
        checkedAt: z.string().nullable().optional(),
      }),
    )
    .optional()
    .catch(undefined),
  // The extra steps the flow asks for, each with its own outcome.
  steps: z.array(proofingStepSchema).optional(),
  // A request in review whose flow version sends every session to review.
  flowAlwaysReview: z.boolean().optional(),
  // Every reason the engine sent a request in review there; absent for one
  // that went there before they were kept.
  checkReviewReasons: z
    .array(
      z.object({
        code: z.string(),
        fields: z.array(z.string()).optional(),
        comparedWith: z.string().optional(),
        score: z.number().optional(),
      }),
    )
    .optional(),
  // A request for one known person: only subjectName, born on the date it
  // was sent with, is approved (IDENTITY_MISMATCH otherwise).
  expectedSubject: z.boolean(),
  // A data request goes to review once the person is proven; an approved
  // "see my data" request's data downloads until dataExportUntil.
  flowKind: flowKindSchema,
  dataExportUntil: z.string().optional(),
});

export type ProofingRequest = z.infer<typeof proofingRequestSchema>;
export type ProofingDecision = z.infer<typeof proofingDecisionSchema>;

// mailSent is false when the org's mail could not be sent: the request stands,
// but the recipient never got its link. deepLink is an on-screen Idem session's
// vcmrtd link, the QR code the page shows, until deepLinkExpiresAt; absent for
// a mailed or Yivi request.
const proofingSentSchema = proofingRequestSchema.extend({
  mailSent: z.boolean(),
  deepLink: z.string().optional(),
  deepLinkExpiresAt: z.string().optional(),
  // A hosted request's link to the hosted page, for the member to hand the
  // person; valid 72 hours.
  hostedUrl: z.string().optional(),
});

export type ProofingSent = z.infer<typeof proofingSentSchema>;

// The body of a new flow and of a new version of one: every setting the
// proofing service takes. Omitted optional fields inherit the tenant's policy.
export interface ProofingFlowSpec {
  name: string;
  steps: string[];
  requestedAttributes?: string[];
  ageOver?: number;
  attributeReasons?: AttributeReasons;
  faceProvider?: string;
  documentProvider?: string;
  apps?: string[];
  acceptedDocumentTypes?: string[];
  acceptedIssuingCountries?: string[];
  requiredChecks?: string[];
  checkThresholds?: Record<string, number>;
  requiredAssuranceLevel?: string;
  bsnPolicy?: string;
  keepFacePhotos?: boolean;
  blurBsn?: boolean;
  blurPortrait?: boolean;
  retentionOverrideSeconds?: number;
  sessionTtlSeconds?: number;
  assuranceTiers?: ProofingAssuranceTier[];
  legalBasis?: string;
  processingPurpose?: string;
  alwaysReview?: boolean;
  chosen?: FlowChosen;
}

export interface ProofingFlowSelection {
  flowIds: string[];
  defaultFlowId: string;
}

// The app the subject proofs with, and how the session reaches them: mailed
// (the default) or shown on the sender's screen. A Yivi session runs its face
// check in the browser showing its QR, so it is on-screen only. A flow the
// browser runs alone (browserOnly) takes no app: its method is browser.
export type ProofingAppMethod = "idem_app" | "yivi_app";
// pending starts the session with the flow; the app is chosen in it after.
export type ProofingMethod = ProofingAppMethod | "browser" | "pending";
export type ProofingChannel = "email" | "on_screen" | "hosted";

// An external person's request names its flow, or for a data request its
// kind: it runs on the org's own flow of that kind.
export type ProofingRequestInput =
  | { userId: string; flowId: string }
  | ({
      email: string;
      name: string;
      // YYYY-MM-DD: with name, only that person can pass.
      birthDate?: string;
      method?: ProofingMethod;
      channel?: ProofingChannel;
      // False ends a link on its own thank-you page, though its flow has a
      // return page.
      redirect?: boolean;
      // One of the org's brands the request wears.
      brandId?: string;
    } & ({ flowId: string } | { flowKind: DataRequestKind }));

// How the org's "delete my data" requests are decided once the person is
// proven: by a reviewer, or automatically (the sure matches erased at once, the
// unsure ones left to a reviewer). What the law makes the org keep is its legal
// retention. ErasureHandling in backend/internal/proofing.
export const ERASURE_HANDLINGS = ["review", "automatic"] as const;
export type ErasureHandling = (typeof ERASURE_HANDLINGS)[number];

// How the org's webhook endpoint has been answering. State is a plain string:
// an unknown one renders neutrally.
const webhookHealthSchema = z.object({
  state: z.string(),
  lastStatusCode: z.number().optional(),
  failingSince: z.string().optional(),
  pendingRetries: z.number(),
});

export type WebhookHealth = z.infer<typeof webhookHealthSchema>;

// What the proofing mail, hosted page and Idem app say besides the org's
// theme, their one look. Empty strings fall back to the org's name, or leave
// a line out. An org's has no colour or logo; a hosted page's carries its
// flow's own.
const proofingBrandingSchema = z.object({
  displayName: z.string(),
  primaryColor: z.string(),
  supportContact: z.string(),
  privacyUrl: z.string(),
  logoUri: z.string(),
  // Leaves the "powered by" line off the hosted pages.
  hidePoweredBy: z.boolean(),
  // Puts the org's theme on the Idem app and the hosted page.
  showTheme: z.boolean().catch(true),
});

export type ProofingBranding = z.infer<typeof proofingBrandingSchema>;

// How long the law makes the org keep the data of every identity check,
// counted from the check's end, and why, in the languages the person's page
// speaks.
const proofingLegalRetentionSchema = z.object({
  months: z.number(),
  reasonEn: z.string(),
  reasonNl: z.string(),
});

export type ProofingLegalRetention = z.infer<
  typeof proofingLegalRetentionSchema
>;

// What the org set once for all its flows. Its session lifetime and data
// retention are fixed defaults, which a flow overrides.
const proofingSettingsSchema = z.object({
  sessionTtlSeconds: z.number(),
  dataRetentionDays: z.number(),
  erasureHandling: z.enum(ERASURE_HANDLINGS).catch("review"),
  // Null without one.
  legalRetention: proofingLegalRetentionSchema.nullable(),
  branding: proofingBrandingSchema,
  // Where a hosted page may send its subject back to and be embedded on.
  allowedRedirectOrigins: z.array(z.string()),
});

export type ProofingSettings = z.infer<typeof proofingSettingsSchema>;

// The external requests of the last 30 days on one flow, by outcome; what the
// outcome counts leave is still pending or in progress. As last reconciled by a
// request list read.
const proofingStatsRowSchema = z.object({
  flowId: z.string(),
  sessions: z.number(),
  approved: z.number(),
  rejected: z.number(),
  needsReview: z.number(),
  expired: z.number(),
  // Withdrawn before they finished; not counted under expired.
  cancelled: z.number(),
});

export type ProofingStatsRow = z.infer<typeof proofingStatsRowSchema>;

const proofingStatsSchema = z.object({
  since: z.string(),
  rows: z.array(proofingStatsRowSchema),
});

export type ProofingStats = z.infer<typeof proofingStatsSchema>;

// An absent field is left as it is. The session lifetime and data retention
// are not the org's to change.
export interface ProofingSettingsUpdate {
  erasureHandling?: ErasureHandling;
  // Null removes it.
  legalRetention?: ProofingLegalRetention | null;
  allowedRedirectOrigins?: string[];
}

const proofingApiKeySchema = z.object({
  id: z.string(),
  name: z.string(),
  prefix: z.string(),
  // What the key may call; results:read reads verified identities.
  scopes: z.array(z.string()),
  // Absent once the user who created the key is gone.
  createdByName: z.string().optional(),
  createdAt: z.string(),
  lastUsedAt: z.string().optional(),
  revokedAt: z.string().optional(),
  // False for a key made before keys were kept to be shown again.
  revealable: z.boolean(),
});

export type ProofingApiKey = z.infer<typeof proofingApiKeySchema>;

// The one answer that carries the key's secret.
const createdProofingApiKeySchema = proofingApiKeySchema.extend({
  secret: z.string(),
});

export type CreatedProofingApiKey = z.infer<typeof createdProofingApiKeySchema>;

// The org's endpoint; secret is set only in the answer that created it or
// rotated it.
const proofingWebhookSchema = z.object({
  configured: z.boolean(),
  url: z.string().optional(),
  events: z.array(z.string()),
  secretLast4: z.string().optional(),
  secret: z.string().optional(),
  health: webhookHealthSchema,
  availableEvents: z.array(z.string()),
  maxAttempts: z.number(),
});

export type ProofingWebhook = z.infer<typeof proofingWebhookSchema>;

const webhookDeliverySchema = z.object({
  id: z.string(),
  event: z.string(),
  sessionId: z.string().optional(),
  // The org's endpoint it went to.
  endpointUrl: z.string().optional(),
  status: z.string(),
  attempts: z.number(),
  lastStatusCode: z.number().optional(),
  lastError: z.string().optional(),
  lastAttemptAt: z.string().optional(),
  deliveredAt: z.string().optional(),
  createdAt: z.string(),
});

export type WebhookDelivery = z.infer<typeof webhookDeliverySchema>;

// A branding save: the text fields, and a new logo file or its removal
// (neither keeps it).
export interface ProofingBrandingInput {
  displayName: string;
  supportContact: string;
  privacyUrl: string;
  hidePoweredBy: boolean;
  showTheme: boolean;
}

// The brand a flow's sessions wear unless they name another; null is the
// org's branding.
const proofingFlowBrandSchema = z.object({
  brandId: z.string().nullable(),
});

export type ProofingFlowBrand = z.infer<typeof proofingFlowBrandSchema>;

// One of the org's brands, for a customer it white-labels for: what the person
// checked in a session wearing it sees. Empty fields fall back to the org's
// branding.
const proofingBrandSchema = z.object({
  id: z.string(),
  displayName: z.string(),
  supportContact: z.string(),
  privacyUrl: z.string(),
  primaryColor: z.string(),
  headerColor: z.string(),
  textColor: z.string(),
  surfaceColor: z.string(),
  linkColor: z.string(),
  fontFamily: z.string(),
  logoUri: z.string(),
  createdAt: z.string(),
  updatedAt: z.string(),
});

export type ProofingBrand = z.infer<typeof proofingBrandSchema>;

// The brand's fields a form sends, without its id, logo and dates.
export type ProofingBrandFields = Omit<
  ProofingBrand,
  "id" | "logoUri" | "createdAt" | "updatedAt"
>;

export const BRAND_FIELD_KEYS = [
  "displayName",
  "supportContact",
  "privacyUrl",
  "primaryColor",
  "headerColor",
  "textColor",
  "surfaceColor",
  "linkColor",
  "fontFamily",
] as const satisfies readonly (keyof ProofingBrandFields)[];

export interface ProofingBrandInput extends ProofingBrandFields {
  logo?: File;
  removeLogo?: boolean;
}

const proofingBrandListSchema = z.object({
  brands: z.array(proofingBrandSchema),
});

// Whether an org's identity proofing is paused by a platform admin, and by
// whom.
const proofingPausedBySchema = z.object({
  userId: z.string(),
  name: z.string(),
});

const proofingPauseSchema = z.object({
  organizationId: z.string(),
  paused: z.boolean(),
  platformPausedAt: z.string().optional(),
  platformPausedBy: proofingPausedBySchema.optional(),
});

export type ProofingPause = z.infer<typeof proofingPauseSchema>;

export function getProofingPause(
  slug: string,
  signal?: AbortSignal,
): Promise<ProofingPause> {
  return request(`${base(slug)}/pause`, {
    schema: proofingPauseSchema,
    signal,
  });
}

// Every paused org, for the platform admin.
export function listProofingPauses(
  signal?: AbortSignal,
): Promise<ProofingPause[]> {
  return request("/api/v1/admin/identity-proofing/pauses", {
    schema: z
      .object({ pauses: z.array(proofingPauseSchema) })
      .transform((page) => page.pauses),
    signal,
  });
}

// The platform admin's pause of one org.
export function setPlatformProofingPause(
  orgId: string,
  paused: boolean,
  signal?: AbortSignal,
): Promise<ProofingPause> {
  return request(
    `/api/v1/admin/organizations/${encodeURIComponent(orgId)}/identity-proofing/pause`,
    { schema: proofingPauseSchema, method: "PUT", body: { paused }, signal },
  );
}

function base(slug: string): string {
  return `/api/v1/orgs/${encodeURIComponent(slug)}/identity-proofing`;
}

export function getProofingFlows(
  slug: string,
  signal?: AbortSignal,
): Promise<ProofingFlow[]> {
  return request(`${base(slug)}/flows`, {
    schema: z.array(proofingFlowSchema),
    signal,
  });
}

// The org's See my data and Delete my data flows, in that order: admin-only.
// The first read creates them.
export function getDataRequestFlows(
  slug: string,
  signal?: AbortSignal,
): Promise<ProofingFlow[]> {
  return request(`${base(slug)}/data-request-flows`, {
    schema: z.array(proofingFlowSchema),
    signal,
  });
}

export function createProofingFlow(
  slug: string,
  spec: ProofingFlowSpec,
  signal?: AbortSignal,
): Promise<ProofingFlow> {
  return request(`${base(slug)}/flows`, {
    schema: proofingFlowSchema,
    method: "POST",
    body: spec,
    signal,
  });
}

function flowBase(slug: string, flowId: string): string {
  return `${base(slug)}/flows/${encodeURIComponent(flowId)}`;
}

// How a flow's hosted page behaves: whether links may be made for it, the
// languages it offers (empty: every one), how it ends, and the page its links
// go back to (empty: none).
const proofingFlowHostedSchema = z.object({
  enabled: z.boolean(),
  locales: z.array(z.string()),
  completion: z.enum(["redirect", "done"]).catch("done"),
  returnUrl: z.string(),
  // A flow that follows another for the same person: a shorter consent
  // screen.
  followUp: z.boolean(),
});

export type ProofingFlowHosted = z.infer<typeof proofingFlowHostedSchema>;

export function getProofingFlowHosted(
  slug: string,
  flowId: string,
  signal?: AbortSignal,
): Promise<ProofingFlowHosted> {
  return request(`${flowBase(slug, flowId)}/hosted`, {
    schema: proofingFlowHostedSchema,
    signal,
  });
}

export function saveProofingFlowHosted(
  slug: string,
  flowId: string,
  settings: ProofingFlowHosted,
  signal?: AbortSignal,
): Promise<ProofingFlowHosted> {
  return request(`${flowBase(slug, flowId)}/hosted`, {
    schema: proofingFlowHostedSchema,
    method: "PUT",
    body: settings,
    signal,
  });
}

const proofingFlowDiplomasSchema = z.object({
  diplomaMode: diplomaModeSchema,
});

export function saveProofingFlowDiplomas(
  slug: string,
  flowId: string,
  diplomaMode: DiplomaMode,
  signal?: AbortSignal,
): Promise<DiplomaMode> {
  return request(`${flowBase(slug, flowId)}/diplomas`, {
    schema: proofingFlowDiplomasSchema,
    method: "PUT",
    body: { diplomaMode },
    signal,
  }).then((r) => r.diplomaMode);
}

const proofingFlowAddressSchema = z.object({
  addressMode: addressModeSchema,
});

export function saveProofingFlowAddress(
  slug: string,
  flowId: string,
  addressMode: AddressMode,
  signal?: AbortSignal,
): Promise<AddressMode> {
  return request(`${flowBase(slug, flowId)}/address`, {
    schema: proofingFlowAddressSchema,
    method: "PUT",
    body: { addressMode },
    signal,
  }).then((r) => r.addressMode);
}

const proofingFlowEmploymentSchema = z.object({
  employmentMode: employmentModeSchema,
});

export function saveProofingFlowEmployment(
  slug: string,
  flowId: string,
  employmentMode: EmploymentMode,
  signal?: AbortSignal,
): Promise<EmploymentMode> {
  return request(`${flowBase(slug, flowId)}/employment`, {
    schema: proofingFlowEmploymentSchema,
    method: "PUT",
    body: { employmentMode },
    signal,
  }).then((r) => r.employmentMode);
}

const proofingFlowVogSchema = z.object({
  vogMode: vogModeSchema,
});

export function saveProofingFlowVog(
  slug: string,
  flowId: string,
  vogMode: VogMode,
  signal?: AbortSignal,
): Promise<VogMode> {
  return request(`${flowBase(slug, flowId)}/vog`, {
    schema: proofingFlowVogSchema,
    method: "PUT",
    body: { vogMode },
    signal,
  }).then((r) => r.vogMode);
}

export function getProofingFlowVersions(
  slug: string,
  flowId: string,
  signal?: AbortSignal,
): Promise<ProofingFlow[]> {
  return request(`${flowBase(slug, flowId)}/versions`, {
    schema: z.array(proofingFlowSchema),
    signal,
  });
}

// Editing a flow saves the next version, which becomes the active one.
export function createProofingFlowVersion(
  slug: string,
  flowId: string,
  spec: ProofingFlowSpec,
  signal?: AbortSignal,
): Promise<ProofingFlow> {
  return request(`${flowBase(slug, flowId)}/versions`, {
    schema: proofingFlowSchema,
    method: "POST",
    body: spec,
    signal,
  });
}

// What saving a flow would do, as the service answers it: the apps that can
// run it, or neither when the browser runs it alone.
const proofingFlowCheckSchema = z.object({
  browserOnly: z.boolean(),
  yiviApp: z.boolean(),
  idemApp: z.boolean(),
  // The document scan services the deployment has, its default first.
  documentProviders: z.array(z.string()).optional(),
});
export type ProofingFlowCheck = z.infer<typeof proofingFlowCheckSchema>;

// Runs every check saving spec would, as a new flow or (with flowId) the next
// version of one, and saves nothing; a spec saving refuses is refused alike.
export function checkProofingFlow(
  slug: string,
  flowId: string,
  spec: ProofingFlowSpec,
  signal?: AbortSignal,
): Promise<ProofingFlowCheck> {
  const path = flowId ? flowBase(slug, flowId) : `${base(slug)}/flows`;
  return request(`${path}/check`, {
    schema: proofingFlowCheckSchema,
    method: "POST",
    body: spec,
    signal,
  });
}

export function activateProofingFlowVersion(
  slug: string,
  flowId: string,
  version: number,
  signal?: AbortSignal,
): Promise<ProofingFlow> {
  return request(`${flowBase(slug, flowId)}/versions/${version}/activate`, {
    schema: proofingFlowSchema,
    method: "POST",
    body: {},
    signal,
  });
}

export function setProofingFlowSelection(
  slug: string,
  selection: ProofingFlowSelection,
  signal?: AbortSignal,
): Promise<ProofingFlow[]> {
  return request(`${base(slug)}/flow-selection`, {
    schema: z.array(proofingFlowSchema),
    method: "PUT",
    body: selection,
    signal,
  });
}

// The org's external requests of the last 30 days, counted per flow.
export function getProofingStats(
  slug: string,
  signal?: AbortSignal,
): Promise<ProofingStats> {
  return request(`${base(slug)}/stats`, {
    schema: proofingStatsSchema,
    signal,
  });
}

// MAX_LISTED_REQUESTS is the most requests one list read returns, the newest
// (maxListedRequests in backend/internal/proofing): a list that long may have
// been cut off, so a count read from it is only a lower bound.
export const MAX_LISTED_REQUESTS = 200;

// The statuses a request reads in, each one a list can be narrowed to: an
// unfinished request whose link or session lapsed reads expired.
export type ListedStatus =
  | "pending"
  | "in_progress"
  | "needs_review"
  | "approved"
  | "rejected"
  | "expired"
  | "cancelled";

// The org's requests, newest first and capped by the backend after the
// narrowing: to those sent to one member, to those sent to members or to
// external people, to those sent on one flow, to those that read in one status
// (in review: the longest in review first), or to the data requests.
export function getProofingRequests(
  slug: string,
  filter: {
    subjectUserId?: string;
    subjectKind?: "member" | "external";
    flowId?: string;
    status?: ListedStatus;
    flowKind?: "data_request";
    reviewKind?: ReviewKind;
    reviewState?: AddressReviewState;
    // Everything that waits for a reviewer, in one list.
    waiting?: true;
  },
  signal?: AbortSignal,
): Promise<ProofingRequest[]> {
  const params = new URLSearchParams();
  if (filter.subjectUserId) params.set("subjectUserId", filter.subjectUserId);
  if (filter.subjectKind) params.set("subjectKind", filter.subjectKind);
  if (filter.flowId) params.set("flowId", filter.flowId);
  if (filter.status) params.set("status", filter.status);
  if (filter.flowKind) params.set("flowKind", filter.flowKind);
  if (filter.reviewKind) params.set("reviewKind", filter.reviewKind);
  if (filter.reviewState) params.set("reviewState", filter.reviewState);
  if (filter.waiting) params.set("waiting", "true");
  const query = params.size > 0 ? `?${params.toString()}` : "";
  return request(`${base(slug)}/requests${query}`, {
    schema: z.array(proofingRequestSchema),
    signal,
  });
}

// What the Reviews page lists as closed, in one read: the sessions whose
// review is over and the data requests that ended, the latest first.
export function getClosedReviews(
  slug: string,
  signal?: AbortSignal,
): Promise<ProofingRequest[]> {
  return request(`${base(slug)}/review-items/closed`, {
    schema: z.array(proofingRequestSchema),
    signal,
  });
}

// The overview's lists in one read, counted and cut by the backend.
const proofingOverviewSchema = z.object({
  unfinished: z.number().int(),
  held: z.number().int(),
  waiting: z.array(proofingRequestSchema),
  finished: z.array(proofingRequestSchema),
});

export type ProofingOverview = z.infer<typeof proofingOverviewSchema>;

export function getProofingOverview(
  slug: string,
  signal?: AbortSignal,
): Promise<ProofingOverview> {
  return request(`${base(slug)}/overview`, {
    schema: proofingOverviewSchema,
    signal,
  });
}

// The stream that tells a hosted link's page when its session moves: a
// Server-Sent Events URL, for an EventSource.
export function hostedEventsUrl(token: string): string {
  return absoluteApiUrl(`/api/v1/proof/${encodeURIComponent(token)}/events`);
}

// language is the sender's wallet language: the mail's, and the Idem app's.
export function createProofingRequest(
  slug: string,
  input: ProofingRequestInput,
  language: Language,
  signal?: AbortSignal,
): Promise<ProofingSent> {
  return request(`${base(slug)}/requests`, {
    schema: proofingSentSchema,
    method: "POST",
    body: { ...input, language },
    signal,
  });
}

export function getProofingSettings(
  slug: string,
  signal?: AbortSignal,
): Promise<ProofingSettings> {
  return request(`${base(slug)}/settings`, {
    schema: proofingSettingsSchema,
    signal,
  });
}

export function updateProofingSettings(
  slug: string,
  update: ProofingSettingsUpdate,
  signal?: AbortSignal,
): Promise<ProofingSettings> {
  return request(`${base(slug)}/settings`, {
    schema: proofingSettingsSchema,
    method: "PATCH",
    body: update,
    signal,
  });
}

export function saveProofingBranding(
  slug: string,
  input: ProofingBrandingInput,
  signal?: AbortSignal,
): Promise<ProofingSettings> {
  const form = new FormData();
  form.set("displayName", input.displayName);
  form.set("supportContact", input.supportContact);
  form.set("privacyUrl", input.privacyUrl);
  form.set("hidePoweredBy", String(input.hidePoweredBy));
  form.set("showTheme", String(input.showTheme));
  return request(`${base(slug)}/settings/branding`, {
    schema: proofingSettingsSchema,
    method: "PUT",
    body: form,
    signal,
  });
}

// An unsaved branding form: the org's, or a brand's, and theme the unsaved
// wallet theme (none is the saved one).
export interface BrandingMailPreviewInput {
  // A brand's form; brandId the saved brand, for its logo, and brandLook the
  // colours and font the mail takes beside its primaryColor.
  brand?: boolean;
  brandId?: string;
  brandLook?: Pick<
    ProofingBrandFields,
    "textColor" | "surfaceColor" | "linkColor" | "fontFamily"
  >;
  displayName: string;
  primaryColor?: string;
  supportContact: string;
  privacyUrl: string;
  logo?: File;
  removeLogo?: boolean;
  theme?: MailPreviewTheme;
  locale: string;
}

// The unsaved theme a mail preview renders in: its mail colours and font,
// and its logo (a picked file, removed, or else the saved one).
export interface MailPreviewTheme {
  primaryColor: string;
  textColor: string;
  surfaceColor: string;
  borderColor: string;
  linkColor: string;
  fontFamily: string;
  logo?: File;
  removeLogo: boolean;
}

const brandingMailPreviewSchema = z.object({
  subject: z.string(),
  html: z.string(),
});

export type BrandingMailPreview = z.infer<typeof brandingMailPreviewSchema>;

// The backend renders the proofing mail as it is sent, so the preview cannot
// drift from it.
export function previewBrandingMail(
  slug: string,
  input: BrandingMailPreviewInput,
  signal?: AbortSignal,
): Promise<BrandingMailPreview> {
  const form = new FormData();
  if (input.brand) {
    form.set("brand", "true");
    if (input.brandId) {
      form.set("brandId", input.brandId);
    }
    for (const [key, value] of Object.entries(input.brandLook ?? {})) {
      form.set(key, value);
    }
  }
  form.set("displayName", input.displayName);
  form.set("primaryColor", input.primaryColor ?? "");
  form.set("supportContact", input.supportContact);
  form.set("privacyUrl", input.privacyUrl);
  form.set("locale", input.locale);
  setLogoFields(form, input);
  const { theme } = input;
  if (theme) {
    form.set("theme", "true");
    form.set("themePrimaryColor", theme.primaryColor);
    form.set("themeTextColor", theme.textColor);
    form.set("themeSurfaceColor", theme.surfaceColor);
    form.set("themeBorderColor", theme.borderColor);
    form.set("themeLinkColor", theme.linkColor);
    form.set("themeFontFamily", theme.fontFamily);
    if (theme.logo) {
      form.set("themeLogo", theme.logo);
    } else if (theme.removeLogo) {
      form.set("themeRemoveLogo", "true");
    }
  }
  return request(`${base(slug)}/settings/branding/mail-preview`, {
    schema: brandingMailPreviewSchema,
    method: "POST",
    body: form,
    signal,
  });
}

function setLogoFields(
  form: FormData,
  input: { logo?: File; removeLogo?: boolean },
): void {
  if (input.logo) {
    form.set("logo", input.logo);
  } else if (input.removeLogo) {
    form.set("removeLogo", "true");
  }
}

export function getProofingFlowBrand(
  slug: string,
  flowId: string,
  signal?: AbortSignal,
): Promise<ProofingFlowBrand> {
  return request(`${flowBase(slug, flowId)}/brand`, {
    schema: proofingFlowBrandSchema,
    signal,
  });
}

export function saveProofingFlowBrand(
  slug: string,
  flowId: string,
  brandId: string | null,
  signal?: AbortSignal,
): Promise<ProofingFlowBrand> {
  return request(`${flowBase(slug, flowId)}/brand`, {
    schema: proofingFlowBrandSchema,
    method: "PUT",
    body: { brandId },
    signal,
  });
}

export function getProofingBrands(
  slug: string,
  signal?: AbortSignal,
): Promise<ProofingBrand[]> {
  return request(`${base(slug)}/brands`, {
    schema: proofingBrandListSchema,
    signal,
  }).then((list) => list.brands);
}

function brandForm(input: ProofingBrandInput): FormData {
  const form = new FormData();
  for (const key of BRAND_FIELD_KEYS) {
    form.set(key, input[key]);
  }
  setLogoFields(form, input);
  return form;
}

export function createProofingBrand(
  slug: string,
  input: ProofingBrandInput,
  signal?: AbortSignal,
): Promise<ProofingBrand> {
  return request(`${base(slug)}/brands`, {
    schema: proofingBrandSchema,
    method: "POST",
    body: brandForm(input),
    signal,
  });
}

export function updateProofingBrand(
  slug: string,
  brandId: string,
  input: ProofingBrandInput,
  signal?: AbortSignal,
): Promise<ProofingBrand> {
  return request(`${base(slug)}/brands/${encodeURIComponent(brandId)}`, {
    schema: proofingBrandSchema,
    method: "PUT",
    body: brandForm(input),
    signal,
  });
}

export function deleteProofingBrand(
  slug: string,
  brandId: string,
  signal?: AbortSignal,
): Promise<void> {
  return request(`${base(slug)}/brands/${encodeURIComponent(brandId)}`, {
    schema: z.void(),
    method: "DELETE",
    signal,
  });
}

export function getProofingApiKeys(
  slug: string,
  signal?: AbortSignal,
): Promise<ProofingApiKey[]> {
  return request(`${base(slug)}/api-keys`, {
    schema: z.array(proofingApiKeySchema),
    signal,
  });
}

export function createProofingApiKey(
  slug: string,
  name: string,
  signal?: AbortSignal,
): Promise<CreatedProofingApiKey> {
  return request(`${base(slug)}/api-keys`, {
    schema: createdProofingApiKeySchema,
    method: "POST",
    body: { name },
    signal,
  });
}

// The key itself, read again; each read is audited.
export function getProofingApiKeySecret(
  slug: string,
  keyId: string,
  signal?: AbortSignal,
): Promise<string> {
  return request(`${base(slug)}/api-keys/${encodeURIComponent(keyId)}/secret`, {
    schema: z.object({ secret: z.string() }),
    signal,
  }).then((body) => body.secret);
}

export function revokeProofingApiKey(
  slug: string,
  keyId: string,
  signal?: AbortSignal,
): Promise<ProofingApiKey> {
  return request(`${base(slug)}/api-keys/${encodeURIComponent(keyId)}`, {
    schema: proofingApiKeySchema,
    method: "DELETE",
    signal,
  });
}

function webhookBase(slug: string): string {
  return `${base(slug)}/webhook`;
}

export function getProofingWebhook(
  slug: string,
  signal?: AbortSignal,
): Promise<ProofingWebhook> {
  return request(webhookBase(slug), {
    schema: proofingWebhookSchema,
    signal,
  });
}

export function saveProofingWebhook(
  slug: string,
  input: { url: string; events: string[] },
  signal?: AbortSignal,
): Promise<ProofingWebhook> {
  return request(webhookBase(slug), {
    schema: proofingWebhookSchema,
    method: "PUT",
    body: input,
    signal,
  });
}

export function removeProofingWebhook(
  slug: string,
  signal?: AbortSignal,
): Promise<void> {
  return request(webhookBase(slug), {
    schema: z.void(),
    method: "DELETE",
    signal,
  });
}

export function rotateProofingWebhookSecret(
  slug: string,
  signal?: AbortSignal,
): Promise<ProofingWebhook> {
  return request(`${webhookBase(slug)}/rotate-secret`, {
    schema: proofingWebhookSchema,
    method: "POST",
    body: {},
    signal,
  });
}

export function sendProofingWebhookTest(
  slug: string,
  signal?: AbortSignal,
): Promise<void> {
  return request(`${webhookBase(slug)}/test`, {
    schema: z.void(),
    method: "POST",
    body: {},
    signal,
  });
}

export function getProofingWebhookDeliveries(
  slug: string,
  signal?: AbortSignal,
): Promise<WebhookDelivery[]> {
  return request(`${webhookBase(slug)}/deliveries`, {
    schema: z.array(webhookDeliverySchema),
    signal,
  });
}

// A face image in a result: its bytes base64, of a type a browser renders.
const proofingImageSchema = z.object({
  mimeType: z.string(),
  data: z.string(),
});

export type ProofingImage = z.infer<typeof proofingImageSchema>;

// One request's timeline: its audit events, oldest first.
// A settled external request's result, as an admin reads it in the wallet:
// the identity, the document's photo and the selfie only for an approval.
// Every read is audited.
const proofingResultSchema = z.object({
  status: z.string(),
  assuranceLevel: z.string().optional(),
  eidasLevel: z.string().optional(),
  errorCode: z.string().optional(),
  verifiedAt: z.string().optional(),
  identity: z
    .object({
      givenName: z.string().optional(),
      familyName: z.string().optional(),
      birthDate: z.string().optional(),
      // These are absent when the flow did not ask for them, and null when it
      // asked and got nothing.
      nationality: z.string().nullable().optional(),
      // Masked unless the flow retrieves it.
      bsn: z.string().nullable().optional(),
      // The registered personal data's yes or no on being Dutch (DigiD).
      dutchNationality: z.boolean().nullable().optional(),
      // Only whether the holder is age or older, for a flow that asks it.
      ageOver: z.object({ age: z.number(), over: z.boolean() }).optional(),
    })
    .optional(),
  evidence: z.array(
    z.object({
      type: z.string(),
      documentType: z.string().optional(),
      documentKind: z.string().optional(),
      issuingState: z.string().optional(),
      expiryDate: z.string().optional(),
      // These are absent when the flow did not ask for them, and null when it
      // asked and got nothing.
      passiveAuth: z.string().nullable().optional(),
      activeAuth: z.string().nullable().optional(),
      // The score, only for a flow that asks for it; faceMatched is the outcome.
      faceMatch: z.number().nullable().optional(),
      faceMatched: z.boolean().nullable().optional(),
      liveness: z.string().nullable().optional(),
      // The document scan's result on a photographed document.
      documentCheck: z
        .object({
          verdict: z.string(),
          score: z.number().optional(),
          fields: z.string(),
          zones: z.string(),
          zonesMismatch: z.array(z.string()).optional(),
          fieldsInvalid: z.array(z.string()).optional(),
        })
        .nullable()
        .optional(),
    }),
  ),
  photo: proofingImageSchema.optional(),
  selfie: proofingImageSchema.optional(),
  // The sender's own photo the selfie was matched against, for a flow
  // without the chip read.
  referencePhoto: proofingImageSchema.optional(),
  documentImage: proofingImageSchema.optional(),
  documentImageBack: proofingImageSchema.optional(),
  // What the document scan's MRZ and printed text read of the fields that
  // differ or are invalid; the wallet's view only.
  zoneDiffs: z
    .array(
      z.object({ field: z.string(), mrz: z.string(), printed: z.string() }),
    )
    .optional(),
  // The document's fields that could not be matched to what was shared from
  // the Yivi app, while a check waits; an empty value was not read or shared.
  holderDiffs: z
    .array(
      z.object({
        field: z.string(),
        document: z.string(),
        compared: z.string(),
        comparedWith: z.string(),
      }),
    )
    .optional(),
  // Whether approving a check that waits takes the document's data from its
  // photo, not the chip or the Yivi app.
  readOffPhoto: z.boolean().optional(),
});

export type ProofingResult = z.infer<typeof proofingResultSchema>;

export function getProofingRequestResult(
  slug: string,
  requestId: string,
  signal?: AbortSignal,
): Promise<ProofingResult> {
  return request(
    `${base(slug)}/requests/${encodeURIComponent(requestId)}/result`,
    { schema: proofingResultSchema, signal },
  );
}

// A data request's matches: the org's sessions whose proofed identity is
// the person's, strong when proven with the same document, probable on name
// and date of birth alone. approved is the reviewer's choice, once decided.
const proofingDataMatchSchema = z.object({
  requestId: z.string(),
  sessionId: z.string(),
  flowName: z.string(),
  status: z.string(),
  method: z.string().optional(),
  assuranceLevel: z.string().optional(),
  eidasLevel: z.string().optional(),
  createdAt: z.string(),
  completedAt: z.string().optional(),
  purgedAt: z.string().optional(),
  // email and name: an unfinished session sent to the same address, or with
  // the person's name typed in, with no proofed identity to match on; never
  // ticked by default.
  // An unknown level reads as the weakest, never ticked by default.
  level: z.enum(["strong", "probable", "email", "name"]).catch("name"),
  approved: z.boolean().optional(),
  // When the org's legal retention lets an erasure take the session; absent
  // when none applies or it passed.
  heldUntil: z.string().optional(),
});

export type ProofingDataMatch = z.infer<typeof proofingDataMatchSchema>;

const proofingDataMatchesSchema = z.object({
  flowKind: flowKindSchema,
  matches: z.array(proofingDataMatchSchema),
});

export function getProofingDataMatches(
  slug: string,
  requestId: string,
  signal?: AbortSignal,
): Promise<ProofingDataMatch[]> {
  return request(
    `${base(slug)}/requests/${encodeURIComponent(requestId)}/data-matches`,
    { schema: proofingDataMatchesSchema, signal },
  ).then((r) => r.matches);
}

// An approved "see my data" request's data, as a JSON attachment the browser
// downloads: for an admin to hand the person, or for the person on their link.
export function proofingDataExportUrl(slug: string, requestId: string): string {
  return absoluteApiUrl(
    `${base(slug)}/requests/${encodeURIComponent(requestId)}/data-export`,
  );
}

export function hostedDataExportUrl(token: string): string {
  return absoluteApiUrl(`${verifyPath({ kind: "hosted", token })}/data-export`);
}

export function getProofingRequestEvents(
  slug: string,
  requestId: string,
  signal?: AbortSignal,
): Promise<AuditEvent[]> {
  return request(
    `${base(slug)}/requests/${encodeURIComponent(requestId)}/events`,
    {
      schema: z
        .object({ events: z.array(auditEventSchema) })
        .transform((page) => page.events),
      signal,
    },
  );
}

export function getProofingRequest(
  slug: string,
  requestId: string,
  signal?: AbortSignal,
): Promise<ProofingRequest> {
  return request(`${base(slug)}/requests/${encodeURIComponent(requestId)}`, {
    schema: proofingRequestSchema,
    signal,
  });
}

// The OpenID4VP disclosure an on-screen Yivi request asks for. walletLink is
// the openid4vp:// request the Yivi app opens.
const proofingYiviStartSchema = z.object({
  walletLink: z.string(),
  expiresAt: z.string(),
});

export type ProofingYiviStart = z.infer<typeof proofingYiviStartSchema>;

// Where a verify page's session lives: an org's request a member shows on
// screen, or a hosted link its subject opened (no login: the token is it).
export type VerifyTarget =
  | { kind: "request"; slug: string; requestId: string }
  | { kind: "hosted"; token: string };

function verifyPath(target: VerifyTarget): string {
  return target.kind === "request"
    ? `${base(target.slug)}/requests/${encodeURIComponent(target.requestId)}`
    : `/api/v1/proof/${encodeURIComponent(target.token)}`;
}

// How far a verify page's session got: the part of a request, or of a hosted
// link, the page follows. linkExpiresAt is when it can no longer go on.
export interface ProofingProgress {
  status: string;
  errorCode?: string;
  linkExpiresAt: string;
  // Until when the subject can add diploma extracts, once approved.
  diplomasUntil?: string;
  // How many of the extracts wait for a reviewer to check their seal.
  uncheckedDiplomas?: number;
  // A hosted data request's: until when approved data downloads, and how many
  // sessions an approved erasure kept.
  dataExportUntil?: string;
  dataMatchesKept?: number;
  // Until when the subject can enter their address, once approved and while
  // they have not.
  addressUntil?: string;
  // What the law kept of an erasure, on a hosted link.
  legalRetention?: HostedLegalRetention;
  // A hosted link's: whether its session was started, and the lifetime it
  // was created with.
  started?: boolean;
  sessionTtlSeconds?: number;
  // Until when the subject can upload their Verzekeringsbericht, once
  // approved and while none is kept.
  employmentUntil?: string;
  // Until when the subject can upload their VOG, once approved and while
  // none is kept.
  vogUntil?: string;
  // Whether the document photo is still to be taken in the browser; absent
  // when the flow takes none.
  documentScan?: "pending" | "done";
  // An Idem session whose app did its part: the ID scan, after it, is next.
  appDone?: boolean;
  // Where each of the flow's extra steps stands.
  steps?: ProofingStep[];
}

export function startProofingYivi(
  target: VerifyTarget,
  signal?: AbortSignal,
): Promise<ProofingYiviStart> {
  return request(`${verifyPath(target)}/yivi/start`, {
    schema: proofingYiviStartSchema,
    headers: { "X-Yivi-Browser": browserKey() },
    method: "POST",
    signal,
  });
}

// A fresh Idem app link for a running session: a new claim once the first
// lapsed, or a handover once the app that held the session left.
const proofingClaimLinkSchema = z.object({
  deepLink: z.string(),
  expiresAt: z.string(),
});

export type ProofingClaimLink = z.infer<typeof proofingClaimLinkSchema>;

// Where a running on-screen Idem request's phone is: no phone scanned yet, the
// app holds the session, or it was closed and a claim link hands it over.
const proofingAppSchema = z.object({
  app: z.enum(["waiting", "connected", "away", "finished"]).catch("waiting"),
});

export type ProofingApp = z.infer<typeof proofingAppSchema>["app"];

export function getProofingApp(
  slug: string,
  requestId: string,
  signal?: AbortSignal,
): Promise<z.infer<typeof proofingAppSchema>> {
  return request(
    `${base(slug)}/requests/${encodeURIComponent(requestId)}/app`,
    { schema: proofingAppSchema, signal },
  );
}

export function newProofingClaimLink(
  target: VerifyTarget,
  signal?: AbortSignal,
): Promise<ProofingClaimLink> {
  return request(`${verifyPath(target)}/claim-link`, {
    schema: proofingClaimLinkSchema,
    method: "POST",
    signal,
  });
}

const proofingChosenMethodSchema = z.object({
  deepLink: z.string().optional(),
  deepLinkExpiresAt: z.string().optional(),
});

export type ProofingChosenMethod = z.infer<typeof proofingChosenMethodSchema>;

// Sets the app of a session started without one; an Idem session answers
// its deep link, the QR code.
export function chooseProofingMethod(
  target: VerifyTarget,
  method: ProofingAppMethod,
  signal?: AbortSignal,
): Promise<ProofingChosenMethod> {
  return request(`${verifyPath(target)}/method`, {
    schema: proofingChosenMethodSchema,
    method: "POST",
    body: { method },
    signal,
  });
}

// done is false while the subject has not finished in the Yivi app. Once done,
// ok true approved the session, ok false rejected it and code says why.
// waitsForDocumentScan: finished in the Yivi app, and the ID scan, after it,
// decides the session.
const proofingYiviDisclosureSchema = z.object({
  done: z.boolean(),
  waitsForDocumentScan: z.boolean().optional(),
  ok: z.boolean(),
  code: z.string().optional(),
});

export type ProofingYiviDisclosure = z.infer<
  typeof proofingYiviDisclosureSchema
>;

export function getProofingYiviDisclosure(
  target: VerifyTarget,
  signal?: AbortSignal,
): Promise<ProofingYiviDisclosure> {
  return request(`${verifyPath(target)}/yivi/disclosure`, {
    schema: proofingYiviDisclosureSchema,
    headers: { "X-Yivi-Browser": browserKey() },
    signal,
  });
}

// The ID scan page a session's document photo is taken on, which the page
// embeds.
const proofingDocumentScanStartSchema = z.object({ url: z.string() });

export type ProofingDocumentScanStart = z.infer<
  typeof proofingDocumentScanStartSchema
>;

export function startProofingDocumentScan(
  target: VerifyTarget,
  input: { locale: string },
  signal?: AbortSignal,
): Promise<ProofingDocumentScanStart> {
  return request(`${verifyPath(target)}/document-scan/start`, {
    schema: proofingDocumentScanStartSchema,
    method: "POST",
    body: input,
    signal,
  });
}

// Hands the finished ID scan the embedded page posted to the backend, which
// reads its photos and adds them to the session; it answers 204. Without a
// resultId it reports a scan that ended unfinished: 204 once one out of ID
// Scan's own attempts failed the session, document_scan_failed for one the
// person may try again.
export async function finishProofingDocumentScan(
  target: VerifyTarget,
  input: { transactionId: string; resultId?: string },
  signal?: AbortSignal,
): Promise<void> {
  await request(`${verifyPath(target)}/document-scan/finish`, {
    schema: z.unknown(),
    method: "POST",
    body: input,
    signal,
  });
}

// A document scan on the wallet's own scan page (Regula DocReader), as its
// page reads it: pending while it takes photos, completed with the result the
// page hands its parent, or failed once its uploads are used up.
const ownDocumentScanSchema = z.object({
  state: z.enum(["pending", "completed", "failed"]),
  locale: z.string().optional(),
  resultId: z.string().optional(),
  // The document's other side is to be photographed, and sent with the front.
  needsOtherSide: z.boolean().optional(),
  // Why the photos were not taken ("no_document"): the person takes another.
  problem: z.string().optional(),
});
export type OwnDocumentScan = z.infer<typeof ownDocumentScanSchema>;

function ownDocumentScanPath(id: string): string {
  return `/api/v1/document-scans/${encodeURIComponent(id)}`;
}

export function getOwnDocumentScan(
  id: string,
  signal?: AbortSignal,
): Promise<OwnDocumentScan> {
  return request(ownDocumentScanPath(id), {
    schema: ownDocumentScanSchema,
    signal,
  });
}

// Has the photos read: the front, and the back once the scan asked for it,
// each a JPEG in Base64.
export function uploadOwnDocumentScan(
  id: string,
  photos: { front: string; back?: string },
  signal?: AbortSignal,
): Promise<OwnDocumentScan> {
  return request(`${ownDocumentScanPath(id)}/photos`, {
    schema: ownDocumentScanSchema,
    method: "POST",
    body: photos,
    signal,
  });
}

const hostedLegalRetentionSchema = z.object({
  // How many of the person's sessions the law holds.
  sessions: z.number(),
  until: z.string(),
  reason: z.object({ en: z.string(), nl: z.string() }),
});

export type HostedLegalRetention = z.infer<typeof hostedLegalRetentionSchema>;

// A hosted link's progress: its status and, until it settles, when the link
// (not started) or its session (started) ends.
const hostedProgressSchema = z.object({
  status: z.string(),
  errorCode: z.string().optional(),
  method: z.string().optional(),
  linkExpiresAt: z.string(),
  started: z.boolean(),
  // The lifetime the started session was created with, which the page names
  // when it ends unfinished; absent before a start, and for a session started
  // before the wallet kept it.
  sessionTtlSeconds: z.number().optional(),
  // Until when the subject can add a diploma extract; absent while they cannot.
  diplomasUntil: z.string().optional(),
  // Until when the subject can enter their address; absent while they cannot,
  // and once they did (addressGiven).
  addressUntil: z.string().optional(),
  addressGiven: z.boolean(),
  // Until when the subject can upload their Verzekeringsbericht; absent while
  // they cannot, and once one is kept or waits for a reviewer to check its
  // seal (employmentGiven).
  employmentUntil: z.string().optional(),
  employmentGiven: z.boolean(),
  // Until when the subject can upload their VOG; absent while they cannot,
  // and once one is kept (vogGiven).
  vogUntil: z.string().optional(),
  vogGiven: z.boolean().optional(),
  // How many of the subject's extracts wait for a reviewer to check their
  // seal.
  uncheckedDiplomas: z.number().optional(),
  // Whether the document photo is still to be taken in the browser; absent
  // when the flow takes none.
  documentScan: documentScanSchema,
  // An Idem session whose app did its part: the ID scan, after it, is next.
  appDone: z.boolean().optional(),
  steps: z.array(proofingStepSchema).optional(),
  // Until when an approved "see my data" request's data downloads.
  dataExportUntil: z.string().optional(),
  // How many sessions an approved erasure kept, not deleted.
  dataMatchesKept: z.number().optional(),
  // What the org's legal retention kept of a "delete my data" request: it
  // declined the request, or an approved one left those sessions. Its reason
  // in each language, and when all of it can go.
  legalRetention: hostedLegalRetentionSchema.optional(),
});

export type HostedProgress = z.infer<typeof hostedProgressSchema>;

// The hosted page: who asks, what the flow collects, the progress, and how
// the page hands its subject back once settled.
const hostedThemeSchema = z.object({
  primaryColor: z.string(),
  secondaryColor: z.string(),
  textColor: z.string(),
  surfaceColor: z.string(),
  borderColor: z.string(),
  linkColor: z.string(),
  successColor: z.string(),
  warningColor: z.string(),
  errorColor: z.string(),
  headerColor: z.string(),
  fontFamily: z.string(),
});

export type HostedTheme = z.infer<typeof hostedThemeSchema>;

const hostedProofingSchema = hostedProgressSchema.extend({
  // The API's id for the session, handed back on completion.
  sessionId: z.string(),
  // Absent shows the page's own done screen.
  redirectUrl: z.string().optional(),
  // The only origins the page posts its completion message to.
  embedOrigins: z.array(z.string()),
  // en or nl; absent leaves the browser's.
  language: z.string().optional(),
  // The languages the flow's page offers; empty is every one.
  locales: z.array(z.string()),
  // A session of an org in test mode.
  test: z.boolean().optional(),
  organization: z.object({
    name: z.string(),
    branding: proofingBrandingSchema,
    dataRetentionDays: z.number(),
  }),
  // What the person is asked for: no flow name or assurance level, which are
  // the org's internal labels.
  flow: z.object({
    requestedAttributes: z.array(z.string()),
    // Empty for a flow saved without reasons.
    attributeReasons: attributeReasonsSchema,
    yiviAvailable: z.boolean(),
    // False for a flow locked to the Yivi app.
    idemAvailable: z.boolean(),
    // The Yivi app shares the registered personal data, not a document.
    yiviPersonalData: z.boolean(),
    documentPhoto: z.boolean(),
    // The flow keeps the BSN, which the personal data shares under that
    // policy alone.
    bsn: z.boolean(),
    // The documents the document photo takes; empty is any.
    scanDocuments: z.array(z.string()).optional(),
    // The page runs every step itself: no app is chosen.
    browserOnly: z.boolean(),
    followUp: z.boolean(),
    diplomaMode: diplomaModeSchema,
    addressMode: addressModeSchema,
    employmentMode: employmentModeSchema,
    vogMode: vogModeSchema.optional(),
    kind: flowKindSchema,
    // The most days the session's data is kept, as the page tells the subject.
    retentionDays: z.number(),
  }),
  // The diploma extracts the subject added.
  diplomas: z.array(hostedDiplomaSchema),
  // The look the page takes, the one the Idem app shows the session in: the
  // org's proofing look when it has one, else its theme. "" keeps the page's
  // own.
  theme: hostedThemeSchema.optional(),
});

export type HostedProofing = z.infer<typeof hostedProofingSchema>;

const hostedStartSchema = hostedProgressSchema.extend({
  deepLink: z.string().optional(),
});

export type HostedStart = z.infer<typeof hostedStartSchema>;

export function getHostedProofing(
  token: string,
  signal?: AbortSignal,
): Promise<HostedProofing> {
  return request(verifyPath({ kind: "hosted", token }), {
    schema: hostedProofingSchema,
    signal,
  });
}

export function getHostedProofingStatus(
  token: string,
  signal?: AbortSignal,
): Promise<HostedProgress> {
  return request(`${verifyPath({ kind: "hosted", token })}/status`, {
    schema: hostedProgressSchema,
    signal,
  });
}

export function startHostedProofing(
  token: string,
  method: ProofingMethod,
  signal?: AbortSignal,
): Promise<HostedStart> {
  return request(`${verifyPath({ kind: "hosted", token })}/start`, {
    schema: hostedStartSchema,
    method: "POST",
    body: { method },
    signal,
  });
}

// The subject declined what is collected: cancels the link before it started.
export function declineHostedProofing(
  token: string,
  signal?: AbortSignal,
): Promise<HostedProgress> {
  return request(`${verifyPath({ kind: "hosted", token })}/decline`, {
    schema: hostedProgressSchema,
    method: "POST",
    signal,
  });
}

// An upload checks a signature per file and may load the EU trusted lists.
const DIPLOMA_UPLOAD_TIMEOUT_MS = 120_000;

// What became of one file of a document upload: the document its seal names,
// or a VOG, which has none (none for one the step does not take), and the
// diploma, statement or VOG kept, or why it was refused.
const documentVerdictSchema = z.object({
  fileName: z.string(),
  kind: z.enum(["diploma", "employment", "vog"]).optional().catch(undefined),
  accepted: z.boolean(),
  diploma: proofingDiplomaSchema.optional(),
  employment: proofingEmploymentSchema.optional(),
  vog: proofingVogSchema.optional(),
  reason: z.string().optional(),
  failedCheck: z.string().optional(),
});

export type DocumentVerdict = z.infer<typeof documentVerdictSchema>;

// Uploads documents on a verify page, after an approved identity: each file
// is read as the document its seal names, and checked as that one.
export function uploadProofingDocuments(
  target: VerifyTarget,
  files: File[],
  signal?: AbortSignal,
): Promise<DocumentVerdict[]> {
  const form = new FormData();
  for (const file of files) {
    form.append("file", file);
  }
  return request(`${verifyPath(target)}/documents`, {
    schema: z.array(documentVerdictSchema),
    method: "POST",
    body: form,
    timeoutMs: DIPLOMA_UPLOAD_TIMEOUT_MS,
    signal,
  });
}

// Every Dutch address at a postal code and house number typed on a verify
// page, while it takes the address. Not retried: the next keystroke asks again.
export function lookUpAddress(
  target: VerifyTarget,
  postalCode: string,
  houseNumber: string,
  signal?: AbortSignal,
): Promise<RegisterAddress[]> {
  const params = new URLSearchParams({ postalCode, houseNumber });
  return request(`${verifyPath(target)}/address/lookup?${params.toString()}`, {
    schema: z.object({ addresses: z.array(registerAddressSchema) }),
    maxRetries: 0,
    signal,
  }).then((r) => r.addresses);
}

// Keeps the postal address entered on a verify page, after an approved
// identity; the backend answers 204.
export async function submitProofingAddress(
  target: VerifyTarget,
  address: ProofingAddressInput,
  signal?: AbortSignal,
): Promise<void> {
  await request(`${verifyPath(target)}/address`, {
    schema: z.unknown(),
    method: "POST",
    body: address,
    signal,
  });
}

// An administrator's decision on a request under review; reason is required.
// errorCode names what a reviewer found wrong (REJECT_REASONS;
// MANUAL_REVIEW_REJECTED when absent).
// requestIds are a data request's matched sessions an approval takes (every
// match when absent).
export interface ProofingReviewInput {
  decision: "approve" | "reject";
  reason: string;
  errorCode?: string;
  requestIds?: string[];
}

// A reviewer's decision on an address waiting for one; reason is required. The
// session keeps its outcome.
export interface AddressReviewInput {
  decision: "confirm" | "reject";
  reason: string;
}

export function decideReviewItem(
  slug: string,
  requestId: string,
  kind: ReviewKind,
  input: AddressReviewInput,
  signal?: AbortSignal,
): Promise<ProofingRequest> {
  return request(
    `${base(slug)}/requests/${encodeURIComponent(requestId)}/review-items/${kind}`,
    {
      schema: proofingRequestSchema,
      method: "POST",
      body: input,
      signal,
    },
  );
}

// Checks again the seals of a step's files that could not be checked at
// upload, as the reviewer of its waiting item.
export function checkSealsAgain(
  slug: string,
  requestId: string,
  kind: "diplomas" | "employment",
  signal?: AbortSignal,
): Promise<ProofingRequest> {
  return request(
    `${base(slug)}/requests/${encodeURIComponent(requestId)}/review-items/${kind}/seal-check`,
    {
      schema: proofingRequestSchema,
      method: "POST",
      timeoutMs: DIPLOMA_UPLOAD_TIMEOUT_MS,
      signal,
    },
  );
}

const reviewItemCountsSchema = z.object({
  // Sessions waiting per kind: one waiting for its identity and its address
  // counts under both.
  counts: z.object({
    identity: z.number(),
    address: z.number(),
    employment: z.number(),
    diplomas: z.number(),
    data_request: z.number(),
  }),
  // The sessions that wait, and those waiting for a step, each once.
  sessions: z.number(),
  stepSessions: z.number(),
});
export type ReviewItemCounts = z.infer<typeof reviewItemCountsSchema>;

// What waits for a decision.
export function getReviewItemCounts(
  slug: string,
  signal?: AbortSignal,
): Promise<ReviewItemCounts> {
  return request(`${base(slug)}/review-items/counts`, {
    schema: reviewItemCountsSchema,
    signal,
  });
}

export function decideProofingReview(
  slug: string,
  requestId: string,
  input: ProofingReviewInput,
  signal?: AbortSignal,
): Promise<ProofingRequest> {
  return request(
    `${base(slug)}/requests/${encodeURIComponent(requestId)}/review`,
    { schema: proofingRequestSchema, method: "POST", body: input, signal },
  );
}

// Where a review page reads and decides: the org's own wallet, or a review
// link the org's software made for a reviewer outside the wallet.
export type ReviewTarget =
  { kind: "org"; slug: string } | { kind: "link"; token: string };

// What a review link's page shows: the session as the wallet's review pages
// read it, its result while its identity waits, and who the link is for.
const reviewLinkSchema = z.object({
  sessionId: z.string(),
  request: proofingRequestSchema,
  result: proofingResultSchema.optional(),
  reviewer: z.string(),
  expiresAt: z.string(),
  embedOrigins: z.array(z.string()),
  organization: z.string(),
});

export type ReviewLinkPage = z.infer<typeof reviewLinkSchema>;

function reviewLinkBase(token: string): string {
  return `/api/v1/review/${encodeURIComponent(token)}`;
}

export function getReviewLink(
  token: string,
  signal?: AbortSignal,
): Promise<ReviewLinkPage> {
  return request(reviewLinkBase(token), { schema: reviewLinkSchema, signal });
}

// A decision through a review link: confirm or reject, as the wallet's review
// items take it.
export function decideReviewLinkItem(
  token: string,
  kind: ReviewKind,
  input: AddressReviewInput & { errorCode?: string },
  signal?: AbortSignal,
): Promise<ReviewLinkPage> {
  return request(`${reviewLinkBase(token)}/items/${kind}`, {
    schema: reviewLinkSchema,
    method: "POST",
    body: input,
    signal,
  });
}

export function checkReviewLinkSeals(
  token: string,
  kind: "diplomas" | "employment",
  signal?: AbortSignal,
): Promise<ReviewLinkPage> {
  return request(`${reviewLinkBase(token)}/items/${kind}/seal-check`, {
    schema: reviewLinkSchema,
    method: "POST",
    timeoutMs: DIPLOMA_UPLOAD_TIMEOUT_MS,
    signal,
  });
}
