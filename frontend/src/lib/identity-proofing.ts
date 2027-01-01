import type { TFunction } from "i18next";
import {
  ApiError,
  ApiValidationError,
  SERVER_ERROR_MIN_STATUS,
} from "../api/http";
import {
  DATA_REQUEST_KINDS,
  EMPLOYMENT_KIND,
  MAX_LISTED_REQUESTS,
} from "../api/identity-proofing";
import type {
  AddressMode,
  AddressVerification,
  AttributeReasons,
  DataRequestKind,
  DiplomaMode,
  EmploymentMode,
  VogMode,
  FlowKind,
  ProofingChannel,
  ProofingDataMatch,
  ProofingEmployment,
  ProofingFlow,
  ProofingFlowHosted,
  ProofingFlowSelection,
  FlowChosen,
  ProofingFlowSpec,
  ProofingImage,
  ProofingAppMethod,
  ProofingMethod,
  ProofingRequest,
  RegisterAddress,
  StepReviewKind,
  WebhookDelivery,
} from "../api/identity-proofing";
import type { AuditEvent } from "../api/organization";
import { SUPPORTED_LANGUAGES } from "../i18n/language";
import type { Language } from "../i18n/language";
import { errorCode } from "./api-error";
import { auditActorLabel } from "./audit-event";
import { fullName } from "./name";

// Identity proofing request statuses as the backend reports them
// (internal/proofing). Values travel as plain strings, so an unknown one renders
// neutrally rather than breaking the page.
export type ProofingStatusTone = "default" | "green" | "amber" | "red" | "blue";

const TONES: Record<string, ProofingStatusTone> = {
  pending: "blue",
  in_progress: "blue",
  approved: "green",
  rejected: "red",
  needs_review: "amber",
  expired: "default",
};

// Statuses the recipient may still change by acting: worth polling and keeping a
// session on screen for. needs_review waits on a reviewer, not on the recipient.
const LIVE_STATUSES = new Set(["pending", "in_progress"]);

export function isProofingLive(status: string): boolean {
  return LIVE_STATUSES.has(status);
}

// Statuses a poll never recovers from: the caller may not read this session
// (403), or it is gone (404). Polling on would only repeat the refusal.
const FINAL_POLL_STATUSES: ReadonlySet<number> = new Set([403, 404]);

// Whether a verify page keeps polling its progress: until the first read, and
// while the session is live; unless a read was refused for good.
export function progressPollContinues(
  progress: { status: string } | undefined,
  error: Error | null,
): boolean {
  if (refusedForGood(error)) {
    return false;
  }
  return progress === undefined || isProofingLive(progress.status);
}

// Whether an approved session's Verzekeringsbericht can still be given: its
// window is open and none was kept. The step's outcome is its own, so the
// session's never waits on it.
export function employmentOwed(
  progress: { status: string; employmentUntil?: string },
  now: number = Date.now(),
): boolean {
  return (
    progress.status === "approved" &&
    progress.employmentUntil !== undefined &&
    Date.parse(progress.employmentUntil) > now
  );
}

// Whether a verify page keeps re-reading a session in review, slowly: a
// person decides it, or the org's erasure setting seconds after it got
// there, while the subject may still be watching.
export function reviewPollContinues(
  progress: { status: string } | undefined,
  error: Error | null,
): boolean {
  return !refusedForGood(error) && progress?.status === "needs_review";
}

// 4xx statuses that pass: a timeout, a rate limit (the hosted page's).
const TRANSIENT_CLIENT_STATUSES: ReadonlySet<number> = new Set([408, 429]);

// Whether a failed poll ends what it polls: a 4xx answer, or one the page
// cannot read. A network error or 5xx leaves the next poll to try again.
export function pollFailedForGood(error: Error | null): boolean {
  if (error instanceof ApiError) {
    return (
      error.status < SERVER_ERROR_MIN_STATUS &&
      !TRANSIENT_CLIENT_STATUSES.has(error.status)
    );
  }
  return error instanceof ApiValidationError;
}

function refusedForGood(error: Error | null): boolean {
  return error instanceof ApiError && FINAL_POLL_STATUSES.has(error.status);
}

export function proofingStatusTone(status: string): ProofingStatusTone {
  return TONES[status] ?? "default";
}

export function proofingStatusLabel(status: string, t: TFunction): string {
  switch (status) {
    case "pending":
      return t("identityProofing.status.pending");
    case "in_progress":
      return t("identityProofing.status.inProgress");
    case "approved":
      return t("identityProofing.status.approved");
    case "rejected":
      return t("identityProofing.status.rejected");
    case "needs_review":
      return t("identityProofing.status.needsReview");
    case "expired":
      return t("identityProofing.status.expired");
    case "cancelled":
      return t("identityProofing.status.cancelled");
    default:
      return status;
  }
}

// The flow editor follows the engine's flow validation (flow.Validate), so it
// can only build a flow the engine accepts:
//
//   - Steps: document_capture (the document scan: vcmrtd reads the MRZ with the
//     camera to derive the chip access key) and nfc_read (the NFC chip read) are
//     always submitted together, so they toggle as a pair; document_photo (a
//     photo of the document's printed page) stands on its own and is taken in
//     the browser, with the ID scan, before the app runs the rest;
//     face_verification is one step covering selfie, liveness and face match.
//   - Checks: nfc.passive_auth is mandatory with nfc_read and face.match with
//     face_verification, so those are locked on; nfc.chip_auth and face.liveness
//     are optional; a check without its step is unavailable. A threshold exists
//     only for face.match, on a slider from 0 to 1 that Substantial floors.
//   - Requested data: each item is available only when the step that produces
//     it is in the flow, and cleared otherwise; none is forced on.
//   - Assurance (flow.LevelRequirements): low needs nfc.passive_auth;
//     substantial also nfc.chip_auth, face.match (at a threshold of at least
//     SUBSTANTIAL_FACE_MATCH_FLOOR) and face.liveness with Regula.
//     Picking a level ticks what it needs and locks it (withAssuranceLevel);
//     a draft that still cannot reach its level is refused. High is never
//     reachable. The engine explains a refusal.
export const STEP_DOCUMENT_CAPTURE = "document_capture";
export const STEP_NFC_READ = "nfc_read";
export const STEP_DOCUMENT_PHOTO = "document_photo";
export const STEP_FACE_VERIFICATION = "face_verification";
export const CHECK_PASSIVE_AUTH = "nfc.passive_auth";
export const CHECK_CHIP_AUTH = "nfc.chip_auth";
export const CHECK_FACE_MATCH = "face.match";
export const CHECK_LIVENESS = "face.liveness";

// The face match threshold is a similarity from 0 to 1, in steps of 0.01.
export const FACE_MATCH_MIN = 0;
export const FACE_MATCH_MAX = 1;
export const FACE_MATCH_STEP = 0.01;
// Regula's default (regula.DefaultMatchThreshold): what a flow with no
// threshold gets, and the lowest one recommended.
export const FACE_MATCH_RECOMMENDED = 0.75;
// What a selfie in the browser is held to instead (idScanFaceMatchThreshold).
export const FACE_MATCH_ID_SCAN = 0.9;
// The lowest threshold a flow requiring Substantial may set
// (flow.SubstantialMinFaceMatch).
export const SUBSTANTIAL_FACE_MATCH_FLOOR = 0.75;

// The requested data the service's admin page offers, in the order the editor
// lists them, and the steps that produce each: the document scan or the
// document photo gives the document and holder (dg1) and the age check, the
// chip read the age check too, its extras, photo and check results, the face
// step its selfie and biometrics. With no MRZ or chip read, the engine takes
// the document photo's read fields as the document (finishSession).
export const REQUESTED_ATTRIBUTES = [
  { value: "dg1", steps: [STEP_DOCUMENT_CAPTURE, STEP_DOCUMENT_PHOTO] },
  { value: "age_over", steps: [STEP_NFC_READ, STEP_DOCUMENT_PHOTO] },
  { value: "chip_checks", steps: [STEP_NFC_READ] },
  { value: "biometrics", steps: [STEP_FACE_VERIFICATION] },
  { value: "dg11", steps: [STEP_NFC_READ] },
  { value: "dg2", steps: [STEP_NFC_READ] },
  { value: "selfie", steps: [STEP_FACE_VERIFICATION] },
  { value: "document_image", steps: [STEP_DOCUMENT_PHOTO] },
] as const;

// The requested data of a flow that releases nothing but the outcome
// (proofingengine.attrOutcomeOnly): an empty list releases everything the
// steps collect, so a flow with no data ticked sends this instead.
export const OUTCOME_ONLY = "outcome_only";

// The longest reason a flow gives for an item, in each language
// (maxAttributeReasonLength).
export const MAX_ATTRIBUTE_REASON_CHARS = 300;

// The eIDAS levels the proofing engine can claim (flow.LevelRequirements);
// high is not among them.
export const ASSURANCE_LEVELS = ["low", "substantial"] as const;
export type AssuranceLevel = (typeof ASSURANCE_LEVELS)[number];

function isAssuranceLevel(value: string): value is AssuranceLevel {
  return (ASSURANCE_LEVELS as readonly string[]).includes(value);
}

// An eIDAS level in words; one the wallet does not know is shown as is.
export function assuranceLevelLabel(level: string, t: TFunction): string {
  return isAssuranceLevel(level)
    ? t(`identityProofingFlows.assuranceLevels.${level}`)
    : level;
}

// In the order the editor offers them, the one that keeps least first.
export const BSN_POLICIES = ["omit", "mask", "retrieve"] as const;
type BsnPolicy = (typeof BSN_POLICIES)[number];

// A new flow leaves the BSN out. A stored flow without a policy is shown as
// what the proofing engine does with it (an unset policy leaves the BSN out,
// privacy.DefaultBSNPolicy), so the editor says what the engine does.
export const BSN_POLICY_OMIT: BsnPolicy = "omit";
export const BSN_POLICY_FULL: BsnPolicy = "retrieve";
// What a flow that asks for the BSN keeps until the organisation picks.
export const BSN_POLICY_ASKED: BsnPolicy = "mask";
const NEW_FLOW_BSN_POLICY: BsnPolicy = BSN_POLICY_OMIT;
const UNSET_BSN_POLICY: BsnPolicy = "omit";

// The kinds of document the editor lets a flow accept, saved as the proofing
// engine names them (flow.DocumentKindPassport, DocumentKindIdentityCard,
// DocumentKindResidencePermit and DocumentTypeDrivingLicence;
// identity-proofing.test.ts holds the two together). The engine tells a
// document's kind from its code, issuing state and holder's nationality
// (flow.DocumentKindOf), and the Yivi app's from its credential, so a
// residence permit coded ID is not taken for an identity card, and a
// diplomatic passport (PD) is a passport.
export const DOCUMENT_KINDS = [
  "passport",
  "identity_card",
  "residence_permit",
  "drivers_license",
] as const;
export type DocumentKind = (typeof DOCUMENT_KINDS)[number];

// The ICAO 9303 document codes earlier editors saved for a kind: "P" for a
// passport, "I" and "ID" for an identity card. A stored one reads as its
// kind; any other stored code is kept as it is.
const DOCUMENT_KIND_CODES: Record<DocumentKind, readonly string[]> = {
  passport: ["P"],
  identity_card: ["I", "ID"],
  residence_permit: [],
  drivers_license: [],
};

// The kind a stored document type, or a chip's document code, reads as: a
// kind by its name in any case (the old editor uppercased them) or one of
// DOCUMENT_KIND_CODES; undefined for another code.
export function documentKindOf(type: string): DocumentKind | undefined {
  const upper = type.toUpperCase();
  return DOCUMENT_KINDS.find(
    (kind) =>
      kind.toUpperCase() === upper || DOCUMENT_KIND_CODES[kind].includes(upper),
  );
}

// The kinds a stored list of document types reads as: every kind for an
// empty one, which accepts any document.
function storedDocumentKinds(
  types: readonly string[],
): ReadonlySet<DocumentKind> {
  return new Set(
    DOCUMENT_KINDS.filter(
      (kind) =>
        types.length === 0 ||
        types.some((type) => documentKindOf(type) === kind),
    ),
  );
}

type CountryScope = "any" | "only";

// What verifies the face step; a new flow starts on the first, Regula in the
// Idem app. ID Scan checks the face in the browser, right after the document
// photo. The wallet runs no face engine of its own, so there is no "engine",
// and Iris is not offered.
export const FACE_PROVIDERS = ["regula", "idscan"] as const;
export type FaceProvider = (typeof FACE_PROVIDERS)[number];
export const FACE_PROVIDER_ID_SCAN: FaceProvider = "idscan";

// The services that take the document photo. "" on a draft is the
// deployment's default: the first one it has.
export const DOCUMENT_PROVIDERS = ["idscan", "regula"] as const;
export type DocumentProvider = (typeof DOCUMENT_PROVIDERS)[number];
// Regula DocReader reads the document only: the face is checked in the scan
// by ID Scan alone.
export const DOCUMENT_PROVIDER_REGULA: DocumentProvider = "regula";

// The service a draft's document photo is taken through, among the ones the
// deployment has (its default first; every one while it is not known).
export function draftDocumentProvider(
  draft: Pick<ProofingFlowDraft, "documentProvider">,
  available: readonly string[] | undefined,
): DocumentProvider {
  if (draft.documentProvider !== "") return draft.documentProvider;
  return oneOf(DOCUMENT_PROVIDERS, available?.[0]) || DOCUMENT_PROVIDERS[0];
}

// Whether the draft checks the face in the document scan: ID Scan's liveness
// check and match, which only run with the document photo.
export function scansFace(draft: ProofingFlowDraft): boolean {
  return (
    draft.faceVerification &&
    draft.documentPhoto &&
    draft.faceProvider === FACE_PROVIDER_ID_SCAN
  );
}

// Whether the Yivi app can run a flow, as the service answers it on the
// flow (yiviApp): its rules live there alone.
export function yiviAppAvailable(flow: { yiviApp?: boolean }): boolean {
  return flow.yiviApp === true;
}

// The apps a flow may lock its sessions to (proofing.appIdem, appYivi).
export const APP_IDEM = "idem";
export const APP_YIVI = "yivi";

// Whether a flow may run in app: every app when it names none.
export function allowsApp(
  flow: { apps?: readonly string[] },
  app: string,
): boolean {
  return !flow.apps?.length || flow.apps.includes(app);
}

// Whether the Idem app can run a flow, as the service answers it on the
// flow (idemApp).
export function idemAppAvailable(flow: { idemApp?: boolean }): boolean {
  return flow.idemApp === true;
}

// The registered personal data (BRP, loaded in the Yivi app with DigiD),
// accepted next to the documents (flow.DocumentKindPersonalData): the Yivi
// app offers the person any one of what the flow accepts.
export const PERSONAL_DATA = "personal_data";

function isPersonalData(type: string): boolean {
  return type.toLowerCase() === PERSONAL_DATA;
}

// Whether a draft may accept the personal data: only the Yivi app shares it,
// so only a flow the Yivi app runs (flow.validateApps). An Idem session reads
// one of the flow's documents instead.
export function personalDataAllowed(draft: ProofingFlowDraft): boolean {
  return draft.yiviApp;
}

// Whether a draft runs in neither app: the browser runs it alone.
export function noApp(draft: ProofingFlowDraft): boolean {
  return !draft.idemApp && !draft.yiviApp;
}

// draft with no app ticked, and without what only an app does: the chip read,
// the personal data, and a face check outside the document scan, which moves
// into the scan or, without the document photo, goes.
export function withoutApps(draft: ProofingFlowDraft): ProofingFlowDraft {
  const next = {
    ...draft,
    idemApp: false,
    yiviApp: false,
    personalData: false,
    documentAndChip: false,
  };
  if (!next.faceVerification || scansFace(next)) return next;
  return next.documentPhoto
    ? { ...next, faceProvider: FACE_PROVIDER_ID_SCAN }
    : { ...next, faceVerification: false };
}

// Whether a draft may run in the Idem app: not when the personal data is the
// only document it accepts, as the Idem app shares none.
export function idemAppAllowed(draft: ProofingFlowDraft): boolean {
  return !draft.personalData || !listsNoDocument(draft);
}

// Whether a flow accepts the registered personal data, which the Yivi app
// shares (proofing.acceptsPersonalData).
export function acceptsPersonalData(flow: {
  acceptedDocumentTypes?: readonly string[];
}): boolean {
  return (flow.acceptedDocumentTypes ?? []).some(isPersonalData);
}

// The documents a flow's document photo takes, the personal data aside; empty
// is any (proofing.scanDocuments).
export function scanDocuments(flow: {
  acceptedDocumentTypes?: readonly string[];
}): string[] {
  return (flow.acceptedDocumentTypes ?? []).filter((t) => !isPersonalData(t));
}

// The documents the document photo's text names: the flow's known kinds, or
// every kind when it takes any.
export function scanDocumentKinds(
  documents: readonly string[],
): DocumentKind[] {
  const kinds = DOCUMENT_KINDS.filter((kind) =>
    documents.some((type) => documentKindOf(type) === kind),
  );
  return kinds.length === 0 ? [...DOCUMENT_KINDS] : kinds;
}

// "" is no requirement.
export type Inherit<T extends string> = "" | T;

// A flow's retention or session lifetime of 0 sets none: the org's applies.
export const FOLLOW_ORG = 0;

export interface ProofingFlowDraft {
  name: string;
  // document_capture and nfc_read, always together.
  documentAndChip: boolean;
  documentPhoto: boolean;
  faceVerification: boolean;
  chipAuthentication: boolean;
  liveness: boolean;
  faceProvider: FaceProvider;
  // The service the document photo is taken through; "" the deployment's.
  documentProvider: Inherit<DocumentProvider>;
  // The apps a session may run in. Neither is a flow the browser runs alone;
  // the Idem app's steps (the chip read, the face in the app) need it ticked.
  idemApp: boolean;
  yiviApp: boolean;
  // The registered personal data is accepted, next to documentKinds.
  personalData: boolean;
  // The face match threshold, 0..1; null sets none, so the deployment's applies.
  faceMatchThreshold: number | null;
  requestedAttributes: ReadonlySet<string>;
  // Whole years as typed, the age the age check answers for.
  ageOver: string;
  // Why each item is collected. An unticked item keeps what was typed, so
  // ticking it again brings it back; only the collected ones are saved.
  attributeReasons: AttributeReasons;
  // Every kind ticked accepts any document.
  documentKinds: ReadonlySet<DocumentKind>;
  // Document codes of a stored version that no kind covers, kept as stored.
  otherDocumentTypes: readonly string[];
  // The document types of the version being edited, as stored: sent as they
  // are while the kinds ticked are the ones they read as. Null for a new flow.
  storedDocumentTypes: readonly string[] | null;
  countryScope: CountryScope;
  // ICAO codes in the order picked; only sent with the scope "only".
  issuingCountries: readonly string[];
  assuranceLevel: Inherit<AssuranceLevel>;
  bsnPolicy: BsnPolicy;
  blackOutBsn: boolean;
  // The printed portrait on the document photos.
  blackOutPortrait: boolean;
  keepFacePhotos: boolean;
  // A session the checks would approve waits for a reviewer instead.
  alwaysReview: boolean;
  // Whole seconds the flow keeps its finished sessions; 0 follows the org's.
  retentionSeconds: number;
  // How long a session of the flow runs; 0 follows the org's.
  sessionTtlSeconds: number;
  // What the maker picked themselves; undefined for a version saved without.
  chosen?: FlowChosen;
  // Settings the service's editor does not show, carried over unchanged from
  // the version being edited.
  carried: Pick<
    ProofingFlowSpec,
    "legalBasis" | "processingPurpose" | "assuranceTiers"
  >;
}

// The steps a draft sends, in the order the Idem app runs them: the document
// photo with the document scan, before the chip read.
export function draftSteps(draft: ProofingFlowDraft): string[] {
  const steps: string[] = [];
  if (draft.documentAndChip) {
    steps.push(STEP_DOCUMENT_CAPTURE);
  }
  if (draft.documentPhoto) {
    steps.push(STEP_DOCUMENT_PHOTO);
  }
  if (draft.documentAndChip) {
    steps.push(STEP_NFC_READ);
  }
  if (draft.faceVerification) {
    steps.push(STEP_FACE_VERIFICATION);
  }
  return steps;
}

// The draft settings a level needs, as the proofing engine requires them
// (flow.LevelRequirements): low a chip read whose data verifies; substantial
// also the copy check and a live face matched by Regula against the chip photo.
export type LevelRequirement = Partial<
  Pick<
    ProofingFlowDraft,
    | "documentAndChip"
    | "chipAuthentication"
    | "faceVerification"
    | "liveness"
    | "faceProvider"
  >
>;

const LEVEL_REQUIREMENTS: Record<AssuranceLevel, LevelRequirement> = {
  low: { documentAndChip: true },
  substantial: {
    documentAndChip: true,
    chipAuthentication: true,
    faceVerification: true,
    liveness: true,
    faceProvider: "regula",
  },
};

// What a draft's assurance level needs; nothing without a level.
export function levelRequirement(
  level: Inherit<AssuranceLevel>,
): LevelRequirement {
  return level === "" ? {} : LEVEL_REQUIREMENTS[level];
}

// The lowest face match threshold a level allows; only Substantial floors it.
export function faceMatchFloor(level: Inherit<AssuranceLevel>): number {
  return level === "substantial"
    ? SUBSTANTIAL_FACE_MATCH_FLOOR
    : FACE_MATCH_MIN;
}

// The recommended threshold: the default of the service that matches the face.
export function faceMatchRecommended(draft: ProofingFlowDraft): number {
  return scansFace(draft) ? FACE_MATCH_ID_SCAN : FACE_MATCH_RECOMMENDED;
}

// The threshold a flow matches at: the draft's, else the recommended one.
export function faceMatchValue(draft: ProofingFlowDraft): number {
  return draft.faceMatchThreshold ?? faceMatchRecommended(draft);
}

const faceMatchFormats = new Map<string, Intl.NumberFormat>();

// A face match threshold as the editor writes it: two decimals in the reader's
// locale, and a bare 0 for the start of the scale.
export function formatFaceMatch(value: number, locale: string): string {
  if (value === FACE_MATCH_MIN) {
    return "0";
  }
  let format = faceMatchFormats.get(locale);
  if (format === undefined) {
    format = new Intl.NumberFormat(locale, {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    });
    faceMatchFormats.set(locale, format);
  }
  return format.format(value);
}

// The draft at a level, with what the level needs ticked. The rest stays as it
// was, so a setting a lower level leaves free keeps its value; a threshold
// under the level's floor is lifted to it.
export function withAssuranceLevel(
  draft: ProofingFlowDraft,
  level: Inherit<AssuranceLevel>,
): ProofingFlowDraft {
  const { faceMatchThreshold } = draft;
  // Every level needs the chip read, which an app runs.
  const apps =
    level !== "" && noApp(draft) ? { idemApp: true, yiviApp: true } : {};
  return {
    ...draft,
    ...apps,
    ...levelRequirement(level),
    assuranceLevel: level,
    faceMatchThreshold:
      faceMatchThreshold === null
        ? null
        : Math.max(faceMatchThreshold, faceMatchFloor(level)),
  };
}

// Whether the draft's level needs a setting on, which locks it.
export function lockedByLevel(
  draft: ProofingFlowDraft,
  setting: keyof LevelRequirement,
): boolean {
  return levelRequirement(draft.assuranceLevel)[setting] !== undefined;
}

// Whether the draft's own settings can reach its required level. Picking a
// level ticks what it needs (withAssuranceLevel); a draft that still cannot
// reach it is not saved.
export function reachesAssuranceLevel(draft: ProofingFlowDraft): boolean {
  return Object.entries(levelRequirement(draft.assuranceLevel)).every(
    ([setting, value]) => draft[setting as keyof LevelRequirement] === value,
  );
}

// Whether a requested-data item's step is in the draft.
export function attributeAvailable(
  draft: ProofingFlowDraft,
  value: string,
): boolean {
  const attr = REQUESTED_ATTRIBUTES.find((a) => a.value === value);
  if (attr === undefined) {
    return false;
  }
  const steps: readonly string[] = attr.steps;
  return draftSteps(draft).some((step) => steps.includes(step));
}

// Whether a draft keeps the face photos but releases no selfie: keeping it
// alone does not hand it out, "selfie" must be ticked too.
export function keepsSelfieUnreleased(draft: ProofingFlowDraft): boolean {
  return (
    draft.keepFacePhotos &&
    attributeAvailable(draft, ATTRIBUTE_SELFIE) &&
    !draft.requestedAttributes.has(ATTRIBUTE_SELFIE)
  );
}

const ATTRIBUTE_SELFIE = "selfie";

// The requested data a draft collects: ticked, with its step in the draft.
export function collectedAttributes(draft: ProofingFlowDraft): string[] {
  return REQUESTED_ATTRIBUTES.map((a) => a.value).filter(
    (value) =>
      draft.requestedAttributes.has(value) && attributeAvailable(draft, value),
  );
}

// The reason a draft gives for an item in a language; "" when there is none.
export function draftReason(
  draft: ProofingFlowDraft,
  attribute: string,
  locale: string,
): string {
  return (draft.attributeReasons[attribute]?.[locale] ?? "").trim();
}

// The languages of locales a draft gives an item no reason in: the fields the
// editor marks, each saying which language is missing.
export function missingReasonLocales<L extends string>(
  draft: ProofingFlowDraft,
  attribute: string,
  locales: readonly L[],
): L[] {
  return locales.filter(
    (locale) => draftReason(draft, attribute, locale) === "",
  );
}

// The languages of locales (every supported one when empty) a hosted page
// cannot offer yet: a flow's active version gives an item it collects no
// reason in them (proofing.hostedOffersReasons). None for a version saved
// before reasons existed: it gives none at all and may offer any language.
export function localesWithoutReasons(
  flow: {
    requestedAttributes?: readonly string[];
    attributeReasons?: AttributeReasons;
  },
  locales: readonly string[],
): Language[] {
  const reasons = flow.attributeReasons ?? {};
  if (Object.keys(reasons).length === 0) {
    return [];
  }
  return SUPPORTED_LANGUAGES.filter(
    (locale) =>
      (locales.length === 0 || locales.includes(locale)) &&
      (flow.requestedAttributes ?? []).some(
        (attribute) =>
          attribute !== OUTCOME_ONLY &&
          (reasons[attribute]?.[locale] ?? "").trim() === "",
      ),
  );
}

// A new flow starts with every step the Idem app runs on and the mandatory
// checks on, and receives nothing but the outcome until an item is ticked
// (data minimisation; required diplomas tick Name and document details,
// identityRequired), so it asks no reason yet. The document photo starts off:
// the app cannot take it yet. It accepts any document, leaves the BSN out,
// blacks it out on document photos and keeps no face photos.
export function emptyFlowDraft(): ProofingFlowDraft {
  return {
    name: "",
    documentAndChip: true,
    documentPhoto: false,
    faceVerification: true,
    chipAuthentication: false,
    liveness: false,
    faceProvider: FACE_PROVIDERS[0],
    documentProvider: "",
    idemApp: true,
    yiviApp: true,
    personalData: false,
    faceMatchThreshold: null,
    requestedAttributes: new Set(),
    ageOver: String(DEFAULT_AGE_OVER),
    attributeReasons: {},
    documentKinds: new Set(DOCUMENT_KINDS),
    otherDocumentTypes: [],
    storedDocumentTypes: null,
    countryScope: "any",
    issuingCountries: [],
    assuranceLevel: "",
    bsnPolicy: NEW_FLOW_BSN_POLICY,
    blackOutBsn: true,
    blackOutPortrait: true,
    keepFacePhotos: false,
    alwaysReview: false,
    retentionSeconds: FOLLOW_ORG,
    sessionTtlSeconds: FOLLOW_ORG,
    carried: {},
  };
}

function oneOf<T extends string>(
  values: readonly T[],
  value: string | undefined,
): Inherit<T> {
  return values.includes(value as T) ? (value as T) : "";
}

// A flow as any list returns it, without the list's own selection flags: what
// the editor needs to seed a new version.
export type EditableFlow = Omit<ProofingFlow, "allowed" | "default">;

// The editor state for a new version of an existing flow, as stored, with what
// its level needs ticked.
export function draftFromFlow(flow: EditableFlow): ProofingFlowDraft {
  const checks = new Set(flow.requiredChecks ?? []);
  const storedPersonalData = (flow.acceptedDocumentTypes ?? []).some(
    isPersonalData,
  );
  const storedTypes = (flow.acceptedDocumentTypes ?? []).filter(
    (type) => !isPersonalData(type),
  );
  const storedCountries = flow.acceptedIssuingCountries ?? [];
  const draft: ProofingFlowDraft = {
    name: flow.name,
    documentAndChip:
      flow.steps.includes(STEP_DOCUMENT_CAPTURE) ||
      flow.steps.includes(STEP_NFC_READ),
    documentPhoto: flow.steps.includes(STEP_DOCUMENT_PHOTO),
    faceVerification: flow.steps.includes(STEP_FACE_VERIFICATION),
    chipAuthentication: checks.has(CHECK_CHIP_AUTH),
    liveness: checks.has(CHECK_LIVENESS),
    faceProvider: oneOf(FACE_PROVIDERS, flow.faceProvider) || FACE_PROVIDERS[0],
    documentProvider: oneOf(DOCUMENT_PROVIDERS, flow.documentProvider),
    // A flow naming no app runs in either, or in none when the browser runs
    // it alone.
    idemApp: flow.apps?.length
      ? flow.apps.includes(APP_IDEM)
      : !flow.browserOnly,
    yiviApp: flow.apps?.length
      ? flow.apps.includes(APP_YIVI)
      : !flow.browserOnly,
    personalData: storedPersonalData,
    faceMatchThreshold: flow.checkThresholds?.[CHECK_FACE_MATCH] ?? null,
    requestedAttributes: new Set(flow.requestedAttributes ?? []),
    ageOver: String(flow.ageOver ?? DEFAULT_AGE_OVER),
    attributeReasons: flow.attributeReasons ?? {},
    // Personal data alone accepts no document from the Yivi app.
    documentKinds:
      storedPersonalData && storedTypes.length === 0
        ? new Set()
        : storedDocumentKinds(storedTypes),
    otherDocumentTypes: storedTypes.filter(
      (type) => documentKindOf(type) === undefined,
    ),
    storedDocumentTypes: storedTypes,
    countryScope: storedCountries.length === 0 ? "any" : "only",
    issuingCountries: storedCountries,
    assuranceLevel: oneOf(ASSURANCE_LEVELS, flow.requiredAssuranceLevel),
    bsnPolicy: oneOf(BSN_POLICIES, flow.bsnPolicy) || UNSET_BSN_POLICY,
    blackOutBsn: flow.blurBsn ?? false,
    // As the backend reads a flow that does not say.
    blackOutPortrait: flow.blurPortrait ?? !flow.keepFacePhotos,
    keepFacePhotos: flow.keepFacePhotos ?? false,
    alwaysReview: flow.alwaysReview ?? false,
    retentionSeconds: flow.retentionOverrideSeconds ?? FOLLOW_ORG,
    sessionTtlSeconds: flow.sessionTtlSeconds ?? FOLLOW_ORG,
    chosen: flow.chosen,
    carried: {
      legalBasis: flow.legalBasis,
      processingPurpose: flow.processingPurpose,
      assuranceTiers: flow.assuranceTiers,
    },
  };
  return withAssuranceLevel(draft, draft.assuranceLevel);
}

// A draft the editor cannot send, with the field to fix; null when valid. The
// proofing service checks the rest and explains its own refusal.
export type FlowDraftError =
  | "name"
  | "steps"
  | "identity"
  | "assuranceLevel"
  | "documentTypes"
  | "issuingCountries"
  | "faceMatchThreshold"
  | "ageOver"
  | "apps"
  | "appsNeeded"
  | "personalDataYivi"
  | "personalDataDocument"
  | "personalDataAge"
  | "reasons";

// requiresIdentity is identityRequired for the flow's kind and diplomas.
// locales are the ones the flow's hosted page offers: every item the draft
// collects needs a reason in each. A page that names none offers every
// supported language.
export function flowDraftError(
  draft: ProofingFlowDraft,
  requiresIdentity = false,
  locales: readonly string[] = SUPPORTED_LANGUAGES,
): FlowDraftError | null {
  if (draft.name.trim() === "") {
    return "name";
  }
  if (draftSteps(draft).length === 0) {
    return "steps";
  }
  if (requiresIdentity && !draftReadsIdentity(draft)) {
    return "identity";
  }
  if (!reachesAssuranceLevel(draft)) {
    return "assuranceLevel";
  }
  if (listsNoDocument(draft) && !draft.personalData) {
    return "documentTypes";
  }
  if (draft.countryScope === "only" && draft.issuingCountries.length === 0) {
    return "issuingCountries";
  }
  if (faceMatchThresholdInvalid(draft)) {
    return "faceMatchThreshold";
  }
  if (ageOverInvalid(draft)) {
    return "ageOver";
  }
  const apps = appsDraftError(draft);
  if (apps) {
    return apps;
  }

  const unexplained = collectedAttributes(draft).some(
    (attribute) => missingReasonLocales(draft, attribute, locales).length > 0,
  );
  return unexplained ? "reasons" : null;
}

// Whether draft sets a face match threshold outside what its level allows.
function faceMatchThresholdInvalid(draft: ProofingFlowDraft): boolean {
  const value = draft.faceMatchThreshold;
  return (
    draft.faceVerification &&
    value !== null &&
    (!Number.isFinite(value) ||
      value < faceMatchFloor(draft.assuranceLevel) ||
      value > FACE_MATCH_MAX)
  );
}

// What is wrong with draft's apps, or with the personal data they share.
function appsDraftError(draft: ProofingFlowDraft): FlowDraftError | null {
  if (draft.idemApp && !draftHasAppStep(draft)) {
    return "apps";
  }
  if (!draft.idemApp && !draft.yiviApp && draftHasAppStep(draft)) {
    return "appsNeeded";
  }
  if (!draft.personalData) {
    return null;
  }
  if (!personalDataAllowed(draft)) {
    return "personalDataYivi";
  }
  if (draft.idemApp && !idemAppAllowed(draft)) {
    return "personalDataDocument";
  }
  return draft.documentPhoto && asksAge(draft) ? "personalDataAge" : null;
}

function listsNoDocument(draft: ProofingFlowDraft): boolean {
  return (
    draft.documentKinds.size === 0 && draft.otherDocumentTypes.length === 0
  );
}

// Whether an app runs a step of draft: the chip read, or the face step
// outside the document scan (flow.Location). The Idem app has nothing to do
// without one; the Yivi app takes their place with its disclosure.
function draftHasAppStep(draft: ProofingFlowDraft): boolean {
  return draft.documentAndChip || (draft.faceVerification && !scansFace(draft));
}

// Whether draft's age check asks an age the service refuses
// (flow.validateAgeOver).
function ageOverInvalid(draft: ProofingFlowDraft): boolean {
  if (!asksAge(draft)) return false;
  const age = Number(draft.ageOver);
  return !Number.isInteger(age) || age < MIN_AGE_OVER || age > MAX_AGE_OVER;
}

// The document types a draft accepts: as stored while the kinds ticked are
// the ones the stored list reads as, so an unchanged save sends what the
// version had; else the kinds ticked and any stored code no kind covers.
// Every kind ticked and no other code is any document, which an empty list
// says: a flow listing all four kinds would refuse a document whose kind the
// engine cannot tell (flow.DocumentKindOf: a foreigner's card coded ID is a
// residence permit in Belgium, an identity card in Estonia), though it is
// one of them. The Yivi app's credentials always have a kind, so it accepts
// either list.
function acceptedDocumentTypes(draft: ProofingFlowDraft): string[] {
  const documents = acceptedDocuments(draft);
  if (!draft.personalData) {
    return documents;
  }
  // Next to the personal data, an empty list would ask the Yivi app for the
  // personal data alone: every kind ticked is named, which the engine still
  // reads as any document.
  const ticked = DOCUMENT_KINDS.filter((kind) => draft.documentKinds.has(kind));
  const named =
    documents.length === 0
      ? [...ticked, ...draft.otherDocumentTypes]
      : documents;
  return [...named, PERSONAL_DATA];
}

function acceptedDocuments(draft: ProofingFlowDraft): string[] {
  const ticked = DOCUMENT_KINDS.filter((kind) => draft.documentKinds.has(kind));
  const stored = draft.storedDocumentTypes;
  if (stored !== null) {
    const storedKinds = storedDocumentKinds(stored);
    if (
      ticked.length === storedKinds.size &&
      ticked.every((kind) => storedKinds.has(kind))
    ) {
      return [...stored];
    }
  }
  if (
    ticked.length === DOCUMENT_KINDS.length &&
    draft.otherDocumentTypes.length === 0
  ) {
    return [];
  }
  return [...ticked, ...draft.otherDocumentTypes];
}

// The request body for a draft, as the service's editor builds it. Call only
// on a draft flowDraftError accepts.
export function flowSpecFromDraft(
  draft: ProofingFlowDraft,
  askedSteps: readonly StepReason[] = [],
): ProofingFlowSpec {
  const requiredChecks = draftRequiredChecks(draft);
  const requestedAttributes = collectedAttributes(draft);
  const spec: ProofingFlowSpec = {
    ...draft.carried,
    name: draft.name.trim(),
    steps: draftSteps(draft),
    requiredChecks,
    requestedAttributes:
      requestedAttributes.length > 0 ? requestedAttributes : [OUTCOME_ONLY],
    acceptedDocumentTypes: acceptedDocumentTypes(draft),
    acceptedIssuingCountries:
      draft.countryScope === "only"
        ? draft.issuingCountries.map((country) => country.toUpperCase())
        : [],
    bsnPolicy: draft.bsnPolicy,
    blurBsn: draft.blackOutBsn,
    blurPortrait: draft.blackOutPortrait,
    keepFacePhotos: draft.keepFacePhotos,
    alwaysReview: draft.alwaysReview,
    chosen: draft.chosen,
  };
  applyDraftOverrides(spec, draft, [...requestedAttributes, ...askedSteps]);
  return spec;
}

// Sets the spec's fields a draft only sends when it sets them; reasons only
// for what it collects.
function applyDraftOverrides(
  spec: ProofingFlowSpec,
  draft: ProofingFlowDraft,
  collected: readonly string[],
): void {
  if (draft.faceVerification) {
    spec.faceProvider = scansFace(draft)
      ? FACE_PROVIDER_ID_SCAN
      : FACE_PROVIDERS[0];
  }
  if (draft.documentPhoto && draft.documentProvider !== "") {
    spec.documentProvider = draft.documentProvider;
  }
  // Both apps, or none for a flow the browser runs alone, name no app.
  if (draft.idemApp !== draft.yiviApp) {
    spec.apps = [draft.idemApp ? APP_IDEM : APP_YIVI];
  }

  if (draft.faceVerification && draft.faceMatchThreshold !== null) {
    spec.checkThresholds = { [CHECK_FACE_MATCH]: draft.faceMatchThreshold };
  }

  const reasons = savedReasons(draft, collected);
  if (Object.keys(reasons).length > 0) {
    spec.attributeReasons = reasons;
  }

  if (draft.assuranceLevel !== "") {
    spec.requiredAssuranceLevel = draft.assuranceLevel;
  }
  if (draft.retentionSeconds > 0) {
    spec.retentionOverrideSeconds = draft.retentionSeconds;
  }
  if (draft.sessionTtlSeconds > 0) {
    spec.sessionTtlSeconds = draft.sessionTtlSeconds;
  }
  if (asksAge(draft)) {
    spec.ageOver = Number(draft.ageOver);
  }
}

// The checks a draft requires: the chip's passive authentication, and chip
// authentication on top, with the document and chip; the face match, and
// liveness on top, with the face check.
function draftRequiredChecks(draft: ProofingFlowDraft): string[] {
  const requiredChecks: string[] = [];
  if (draft.documentAndChip) {
    requiredChecks.push(CHECK_PASSIVE_AUTH);
    if (draft.chipAuthentication) {
      requiredChecks.push(CHECK_CHIP_AUTH);
    }
  }
  if (draft.faceVerification) {
    requiredChecks.push(CHECK_FACE_MATCH);
    // ID Scan matches only a face its liveness check passed.
    if (draft.liveness || scansFace(draft)) {
      requiredChecks.push(CHECK_LIVENESS);
    }
  }
  return requiredChecks;
}

// Whether the draft releases the name and date of birth (readsIdentity): the
// document data, without the age check, which withholds the date.
function draftReadsIdentity(draft: ProofingFlowDraft): boolean {
  return (
    draft.requestedAttributes.has(ATTRIBUTE_DOCUMENT) &&
    attributeAvailable(draft, ATTRIBUTE_DOCUMENT) &&
    !asksAge(draft)
  );
}

// The draft of a flow that must read the identity (identityRequired): the
// document data ticked, and the age check, which withholds the date of birth
// that flow needs, unticked.
export function withIdentity(draft: ProofingFlowDraft): ProofingFlowDraft {
  const requestedAttributes = new Set(draft.requestedAttributes);
  requestedAttributes.add(ATTRIBUTE_DOCUMENT);
  requestedAttributes.delete(ATTRIBUTE_AGE_OVER);
  return { ...draft, requestedAttributes };
}

// Whether the draft releases the age check, which needs an age.
export function asksAge(draft: ProofingFlowDraft): boolean {
  return (
    draft.requestedAttributes.has(ATTRIBUTE_AGE_OVER) &&
    attributeAvailable(draft, ATTRIBUTE_AGE_OVER)
  );
}

// The reasons a draft saves: those it gave for the items it collects, in every
// language it holds, trimmed.
function savedReasons(
  draft: ProofingFlowDraft,
  collected: readonly string[],
): AttributeReasons {
  const saved: AttributeReasons = {};
  for (const attribute of collected) {
    const given = Object.keys(draft.attributeReasons[attribute] ?? {}).flatMap(
      (locale) => {
        const text = draftReason(draft, attribute, locale);
        return text === "" ? [] : [[locale, text] as const];
      },
    );
    if (given.length === 0) {
      continue;
    }

    saved[attribute] = Object.fromEntries(given);
  }
  return saved;
}

// The flows a member may send a request on, and the one the form starts on:
// the admin's default, else the first available (a default the proofing
// service no longer lists is simply absent).
export function sendableFlows<T extends { allowed: boolean; default: boolean }>(
  flows: readonly T[],
): { sendable: T[]; initial: T | undefined } {
  return withInitial(flows.filter((flow) => flow.allowed));
}

// The flows an external person can be sent from the app, and the one the form
// starts on: the org's default, else the first. The list holds every flow for
// an admin and only the ones members may use for a member; one that needs the
// sender's own photo is not completable here (the API sends those).
export function externalFlows<
  T extends { completable: boolean; default: boolean },
>(flows: readonly T[]): { sendable: T[]; initial: T | undefined } {
  return withInitial(flows.filter((flow) => flow.completable));
}

function withInitial<T extends { default: boolean }>(
  sendable: T[],
): { sendable: T[]; initial: T | undefined } {
  return {
    sendable,
    initial: sendable.find((flow) => flow.default) ?? sendable[0],
  };
}

// The selection an admin edited: the ticked flows members may use, and the
// default, which is not one of them by necessity. Dirty when it differs from
// the saved one.
export function editedFlowSelection(
  flows: readonly { id: string }[],
  ticked: ReadonlySet<string>,
  defaultId: string,
  saved: ProofingFlowSelection,
): { selection: ProofingFlowSelection; dirty: boolean } {
  const flowIds = flows.filter((f) => ticked.has(f.id)).map((f) => f.id);
  const defaultFlowId = flows.some((f) => f.id === defaultId) ? defaultId : "";
  const dirty =
    saved.flowIds.length !== flowIds.length ||
    saved.flowIds.some((id) => !ticked.has(id)) ||
    saved.defaultFlowId !== defaultFlowId;
  return { selection: { flowIds, defaultFlowId }, dirty };
}

export function requestSubject(request: {
  subjectName: string;
  subjectEmail: string;
  proofedName?: string;
}): { name: string; verifiedAs: string | undefined } {
  const given = request.subjectName.trim();
  const proofed = request.proofedName?.trim() ?? "";
  const name = given || proofed || request.subjectEmail;
  return {
    name,
    verifiedAs: proofed !== "" && proofed !== name ? proofed : undefined,
  };
}

// Who sent the check: the API token that created it, else the member.
export function requestedBy(
  request: { apiKeyName?: string; requestedByName: string },
  t: TFunction,
): string {
  return request.apiKeyName
    ? t("identityProofing.sessions.viaApiKey", { name: request.apiKeyName })
    : request.requestedByName;
}

// The engine's bound on a reviewer's reason, in characters (code points, as
// the backend counts them): an emoji is one, not the two UTF-16 units a
// textarea's maxLength would count.
export const REVIEW_REASON_MAX_CHARS = 500;

export function reviewReasonTooLong(reason: string): boolean {
  return [...reason.trim()].length > REVIEW_REASON_MAX_CHARS;
}

// What submitting a data request's decision does next. Approving an erasure
// cannot be undone, so it first asks the reviewer to confirm how many sessions
// it erases; submitting from that confirmation then decides.
export type ReviewSubmitStep = "confirm" | "decide";

export function reviewSubmitStep({
  decision,
  kind,
  confirming,
}: {
  decision: "approve" | "reject";
  kind: FlowKind;
  confirming: boolean;
}): ReviewSubmitStep {
  return decision === "approve" && kind === "data_erasure" && !confirming
    ? "confirm"
    : "decide";
}

// Whether a match of level starts ticked on a data request of kind, as
// proofing.approvedMatches takes it without a tick: for an erasure, a session
// whose name and date of birth were read off a verified chip (the same
// document or another); for "see my data", only one proven with the same
// document. The reviewer ticks any other that is the person's.
export function matchTickedByDefault(kind: FlowKind, level: string): boolean {
  return (
    level === "strong" || (kind === "data_erasure" && level === "probable")
  );
}

// The sure matches an automatic erasure deleted already: with any, a refusal
// keeps the rest instead (proofing.refusesPartlyErased).
export function erasedSureMatches(
  kind: FlowKind,
  matches: readonly ProofingDataMatch[],
): number {
  if (kind !== "data_erasure") return 0;
  return matches.filter(
    (m) => m.purgedAt !== undefined && matchTickedByDefault(kind, m.level),
  ).length;
}

// The backend's own message for an error whose text is meant for the reader:
// invalid input, or the proofing service's explanation of why it refused a flow.
function serverMessage(error: unknown): string | null {
  if (
    error instanceof ApiError &&
    typeof error.body === "object" &&
    error.body !== null &&
    "error" in error.body &&
    typeof error.body.error === "string"
  ) {
    return error.body.error;
  }
  return null;
}

// A Dutch postal code: four digits, the first not a zero, and two letters, as
// the backend's addresslookup reads it.
const DUTCH_POSTAL_CODE = /^([1-9]\d{3}) ?([A-Za-z]{2})$/;
// The number a house number starts with, before any letter or addition.
const HOUSE_NUMBER = /^(\d+)/;

// What a Dutch address is looked up by: the compact postal code and the
// number the house number starts with.
export type AddressLookup = { postalCode: string; houseNumber: string };

// The lookup the typed postal code and house number make, or null while they
// are not yet a Dutch postal code and a house number.
export function addressLookup(
  postalCode: string,
  houseNumber: string,
): AddressLookup | null {
  const code = DUTCH_POSTAL_CODE.exec(postalCode.trim());
  const number = HOUSE_NUMBER.exec(houseNumber.trim());
  if (code === null || number === null) return null;
  return {
    postalCode: `${code[1]}${code[2].toUpperCase()}`,
    houseNumber: number[1],
  };
}

// A house number as compared with the register's: case, spaces and
// punctuation left out, as the backend compares them.
function houseNumberKey(houseNumber: string): string {
  return houseNumber.toLowerCase().replaceAll(/[^\p{L}\p{N}]/gu, "");
}

// The register's address the typed house number is, letter and addition
// included, or undefined when it is none of them.
export function matchingAddress(
  found: readonly RegisterAddress[],
  houseNumber: string,
): RegisterAddress | undefined {
  const key = houseNumberKey(houseNumber);
  return found.find((a) => houseNumberKey(a.houseNumber) === key);
}

// How a kept address was checked, under it in a session's detail; one kept
// before addresses were checked reads as declared.
export function addressVerificationNote(
  verification: AddressVerification | undefined,
  t: TFunction,
): string {
  switch (verification) {
    case "verified":
      return t("identityProofing.sessions.address.verified");
    case "unchecked":
      return t("identityProofing.sessions.address.unchecked");
    case "unsupported":
      return t("identityProofing.sessions.address.unsupported");
    case "registered":
      return t("identityProofing.sessions.address.registered");
    case "registered_mismatch":
      return t("identityProofing.sessions.address.registeredMismatch");
    case undefined:
      return t("identityProofing.sessions.address.declared");
  }
}

// The rejection code for a check that fell short of its flow's level.
const ASSURANCE_NOT_MET: ProofingRejectionCode = "ASSURANCE_NOT_MET";

// Why a request was rejected. Falling short of the flow's level names the
// level it needed and the one the check reached.
export function requestRejectionReason(
  request: {
    errorCode?: string;
    eidasLevel?: string;
    requiredAssuranceLevel?: string;
  },
  t: TFunction,
): string {
  const code = request.errorCode ?? "";
  const required = request.requiredAssuranceLevel ?? "";
  if (code !== ASSURANCE_NOT_MET || required === "") {
    return proofingRejectionReason(code, t);
  }
  const key = "identityProofing.rejectionReasons" as const;
  const needs = assuranceLevelLabel(required, t);
  return request.eidasLevel
    ? t(`${key}.assuranceNotMetReached`, {
        required: needs,
        reached: assuranceLevelLabel(request.eidasLevel, t),
      })
    : t(`${key}.assuranceNotMetNone`, { required: needs });
}

// Why the proofing service did not approve a session, from its errorCode. An
// unknown code is shown as is, so a new one still says something.
export function proofingRejectionReason(code: string, t: TFunction): string {
  const key = REJECTION_REASON_KEYS[code as ProofingRejectionCode];
  return key === undefined
    ? t("identityProofing.rejectionReasons.unknown", { code })
    : t(`identityProofing.rejectionReasons.${key}`);
}

// The copy of every code a session is rejected with: the engine's failed
// checks, the wallet's own decisions (a lapse, a pause, a legal duty) and what
// a reviewer found wrong. The person reads it too. The test holds it to the
// backend's codes, both ways.
const REJECTION_REASON_KEYS = {
  DOCUMENT_TYPE_NOT_ACCEPTED: "documentTypeNotAccepted",
  DOCUMENT_COUNTRY_NOT_ACCEPTED: "documentCountryNotAccepted",
  FACE_STEP_NOT_COMPLETED: "faceStepNotCompleted",
  FACE_NO_MATCH: "faceNoMatch",
  AGE_NOT_DISCLOSED: "ageNotDisclosed",
  LIVENESS_FAILED: "livenessFailed",
  DOC_TAMPERED: "docTampered",
  CHIP_CLONE_DETECTED: "chipCloneDetected",
  DOC_EXPIRED: "docExpired",
  DOC_NOT_AUTHENTIC: "docNotAuthentic",
  DOC_FIELDS_INVALID: "docFieldsInvalid",
  DOCUMENT_SCAN_FAILED: "docScanFailed",
  DOCUMENT_MISMATCH: "documentMismatch",
  ASSURANCE_NOT_MET: "assuranceNotMet",
  IDENTITY_MISMATCH: "identityMismatch",
  MANUAL_REVIEW_REJECTED: "manualReviewRejected",
  REVIEW_NOT_HOLDER: "reviewNotHolder",
  REVIEW_ALTERED: "reviewAltered",
  EVIDENCE_NOT_AS_REQUESTED: "evidenceNotAsRequested",
  REVIEW_LAPSED: "reviewLapsed",
  LEGAL_RETENTION: "legalRetention",
  ORG_PAUSED: "orgPaused",
  EMPLOYMENT_NOT_PROVIDED: "employmentNotProvided",
} as const;

export type ProofingRejectionCode = keyof typeof REJECTION_REASON_KEYS;

export const PROOFING_REJECTION_CODES = Object.keys(
  REJECTION_REASON_KEYS,
) as ProofingRejectionCode[];

// Why a data request whose subject did prove who they are was refused: a
// reviewer refused it, nobody answered it, proofing was paused, or the
// org must keep the data. The subject's page then says the request was
// refused, not that they were not verified.
export type DataRequestRefusal = "reviewer" | "lapsed" | "paused" | "law";

const DATA_REQUEST_REFUSALS: Partial<
  Record<ProofingRejectionCode, DataRequestRefusal>
> = {
  MANUAL_REVIEW_REJECTED: "reviewer",
  REVIEW_NOT_HOLDER: "reviewer",
  REVIEW_ALTERED: "reviewer",
  EVIDENCE_NOT_AS_REQUESTED: "reviewer",
  REVIEW_LAPSED: "lapsed",
  ORG_PAUSED: "paused",
  LEGAL_RETENTION: "law",
};

// The refusal a data request's error code stands for; undefined for a failed
// identity check, which the outcome explains itself.
export function dataRequestRefusal(
  errorCode: string | undefined,
): DataRequestRefusal | undefined {
  return errorCode === undefined
    ? undefined
    : DATA_REQUEST_REFUSALS[errorCode as ProofingRejectionCode];
}

// The stages a verify page's stepper shows: what is collected, the document
// photo, the app, its session, then the address, the diploma upload and the
// Verzekeringsbericht (when the flow has those steps).
export type VerifyStage =
  "overview" | "document" | "method" | "session" | "address" | "documents";

export function verifyStages({
  app = true,
  session = true,
  document = false,
  address = false,
  documents,
}: {
  // False for a flow the browser runs alone: there is no app to choose.
  app?: boolean;
  // False for a flow the browser runs alone: there is no QR code to scan.
  session?: boolean;
  // A flow that photographs the document, after the app's part.
  document?: boolean;
  address?: boolean;
  // A flow that asks for diplomas or the Verzekeringsbericht.
  documents: boolean;
}): VerifyStage[] {
  return [
    "overview",
    ...(app ? (["method"] as const) : []),
    ...(session ? (["session"] as const) : []),
    ...(document ? (["document"] as const) : []),
    ...(address ? (["address"] as const) : []),
    ...(documents ? (["documents"] as const) : []),
  ];
}

// The apps a verify page's app step offers: both when the Yivi app can run
// the flow, else the Idem app alone, or the Yivi app alone for a flow locked
// to it. The step shows even with one app.
export function methodChoices(
  yiviAvailable: boolean,
  idemAvailable = true,
): ProofingAppMethod[] {
  if (!idemAvailable) {
    return yiviAvailable ? ["yivi_app"] : [];
  }
  return yiviAvailable ? ["yivi_app", "idem_app"] : ["idem_app"];
}

// The method a verify page starts its session with: the browser for a flow
// with no app, the one app a flow allows (no app step), else pending, the app
// then picked in the session.
export function firstMethod(
  browserOnly: boolean,
  methods: readonly ProofingAppMethod[],
): ProofingMethod {
  if (browserOnly) return "browser";
  return methods.length === 1 ? methods[0] : "pending";
}

// Where a verify page's stepper stands: at stage, or past the last one once
// the session's outcome shows ("done").
export function stageIndex(
  stages: VerifyStage[],
  stage: VerifyStage | "done",
): number {
  return stage === "done" ? stages.length : stages.indexOf(stage);
}

// The stage a verify page is at: the address or document step while it is
// open, else the page's own step.
export function currentStage({
  step,
  inAddress,
  inDocuments,
}: {
  step: VerifyStage | "done";
  inAddress: boolean;
  inDocuments: boolean;
}): VerifyStage | "done" {
  if (inAddress) {
    return "address";
  }
  if (inDocuments) {
    return "documents";
  }
  return step;
}

// What a verify page's running session shows: once its identity check
// finished (approved, or in review) and it asks for them, the address step
// and then the document step until the subject is done with each, else the
// outcome once settled, the expiry once an unstarted session's link ran out,
// or the session itself. The document step stays while the backend still
// owes the statement (employmentOwed): the outcome it hands back is only ever
// the one read after it.
export type SessionView =
  "address" | "documents" | "outcome" | "expired" | "running";

export function sessionView({
  status,
  addressMode,
  addressUntil,
  addressDone,
  diplomaMode,
  diplomasUntil,
  employmentMode,
  employmentUntil,
  vogMode = "off",
  vogUntil,
  documentsDone,
  employmentOwed = false,
  secondsLeft,
}: {
  status: string;
  addressMode: AddressMode;
  addressUntil: string | undefined;
  addressDone: boolean;
  diplomaMode: DiplomaMode;
  diplomasUntil: string | undefined;
  employmentMode: EmploymentMode;
  employmentUntil: string | undefined;
  vogMode?: VogMode;
  vogUntil?: string;
  documentsDone: boolean;
  employmentOwed?: boolean;
  secondsLeft: number;
}): SessionView {
  if (!isProofingLive(status)) {
    if (addressMode !== "off" && addressUntil !== undefined && !addressDone) {
      return "address";
    }
    const diplomasOpen = diplomaMode !== "off" && diplomasUntil !== undefined;
    const statementOpen =
      employmentMode !== "off" && employmentUntil !== undefined;
    const vogOpen = vogMode !== "off" && vogUntil !== undefined;
    const open = diplomasOpen || statementOpen || vogOpen;
    return open && (!documentsDone || (statementOpen && employmentOwed))
      ? "documents"
      : "outcome";
  }
  return secondsLeft === 0 && status === "pending" ? "expired" : "running";
}

// The one thing a verify page's session shows, each state named: the steps
// after the identity check, the end of a session whose link ran out, the
// outcome, and what a running session is at. A running one first has its app
// chosen, then shows the ID scan when it is this page's turn, else waits for
// the photo's verdict (no app) or shows the app's own session.
export type SessionStep =
  | "address"
  | "documents"
  | "ended"
  | "outcome"
  | "method"
  | "scan"
  | "finishing"
  | "app";

export function sessionStep({
  view,
  status,
  method,
  scanning,
}: {
  view: SessionView;
  status: string;
  method: ProofingMethod;
  scanning: boolean;
}): SessionStep {
  if (view === "address" || view === "documents") {
    return view;
  }
  // An expired session ends the page before any outcome shows.
  if (status === "expired" || view === "expired") {
    return "ended";
  }
  if (view === "outcome") {
    return "outcome";
  }
  if (method === "pending") {
    return "method";
  }
  if (scanning) {
    return "scan";
  }
  return method === "browser" ? "finishing" : "app";
}

// Where a verify page's session stands, for its stepper: done once it shows
// the outcome or ended, the app's choice while pending, the document while the
// ID scan shows or with no app (browser), else the app's session.
export type SessionStage = "document" | "method" | "session" | "done";

export function sessionStage({
  ended,
  method,
  scanning,
}: {
  ended: boolean;
  method: ProofingMethod;
  scanning: boolean;
}): SessionStage {
  if (ended) {
    return "done";
  }
  if (method === "pending") {
    return "method";
  }
  return scanning || method === "browser" ? "document" : "session";
}

// How CM.com's embedded ID scan page ended, as it posts its parent page
// (DocumentScanStep): finished with a result to hand the backend, or left
// without one (cancelled, failed), which the backend is told too: a scan out
// of CM's own attempts fails the session.
export type DocumentScanMessage =
  | { kind: "finished"; transactionId: string; resultId: string }
  | { kind: "unfinished"; transactionId: string };

// The state the ID scan page posts once its tasks are done.
const DOCUMENT_SCAN_COMPLETED = "completed";

// What a window message says of the embedded ID scan, or undefined when it is
// not the scan's: it must come from the frame showing scanUrl (source) and
// from scanUrl's origin, and carry a transaction id.
export function documentScanMessage(
  event: { origin: string; source: unknown; data: unknown },
  scanUrl: string,
  frame: unknown,
): DocumentScanMessage | undefined {
  if (frame === null || event.source !== frame) return undefined;
  if (event.origin !== new URL(scanUrl).origin) return undefined;
  const data = event.data as
    | { transactionId?: unknown; state?: unknown; resultId?: unknown }
    | null
    | undefined;
  if (typeof data?.transactionId !== "string" || data.transactionId === "") {
    return undefined;
  }
  return data.state === DOCUMENT_SCAN_COMPLETED &&
    typeof data.resultId === "string" &&
    data.resultId !== ""
    ? {
        kind: "finished",
        transactionId: data.transactionId,
        resultId: data.resultId,
      }
    : { kind: "unfinished", transactionId: data.transactionId };
}

// Whether a request on flow can be mailed (proofing.ErrDiplomasNeedPage,
// ErrAddressNeedsPage, ErrEmploymentNeedsPage, ErrDocumentScanNeedsPage): a
// flow that asks for diplomas, the address or the Verzekeringsbericht has them
// given on the page that runs the session, and one that photographs the
// document takes the photo there, with the ID scan. No flow picked yet is
// mailable.
export function sendableByMail(
  flow:
    | {
        steps?: readonly string[];
        diplomaMode?: DiplomaMode;
        addressMode?: AddressMode;
        employmentMode?: EmploymentMode;
        vogMode?: VogMode;
      }
    | undefined,
): boolean {
  return (
    !(flow?.steps ?? []).includes(STEP_DOCUMENT_PHOTO) &&
    (flow?.diplomaMode ?? "off") === "off" &&
    (flow?.addressMode ?? "off") === "off" &&
    (flow?.employmentMode ?? "off") === "off" &&
    (flow?.vogMode ?? "off") === "off"
  );
}

// The document data a flow releases: the holder's name and date of birth.
export const ATTRIBUTE_DOCUMENT = "dg1";

// The age check: only whether the holder is the flow's age or older, derived
// from the chip's date of birth (flow.AttributeAgeOver).
export const ATTRIBUTE_AGE_OVER = "age_over";
// The age a new age check answers for, and the lowest and highest the service
// takes (flow.minAgeOver, flow.maxAgeOver).
const DEFAULT_AGE_OVER = 18;
const MIN_AGE_OVER = 1;
const MAX_AGE_OVER = 120;
// The ages the editor offers: the usual legal limits, as ISO mDL and the EUDI
// PID name them (age_over_NN), and the ones the Yivi passport and id-card
// answer (overNN, openid4vpverifier.AgeClaim).
export const AGE_OVER_CHOICES = [12, 16, 18, 21, 65];

// The ages to choose from for a draft: AGE_OVER_CHOICES, plus the draft's own
// age when a flow was saved with another, so editing it keeps it.
export function ageOverChoices(draft: ProofingFlowDraft): number[] {
  const current = Number(draft.ageOver);
  if (!Number.isInteger(current) || AGE_OVER_CHOICES.includes(current)) {
    return AGE_OVER_CHOICES;
  }
  return [...AGE_OVER_CHOICES, current].sort((a, b) => a - b);
}

// The age check's answer as a result's identity shows it ("18 or older":
// Yes or No); none for a flow without the age check.
export function ageOverFact(
  identity: { ageOver?: { age: number; over: boolean } } | undefined,
  t: TFunction,
): { label: string; value: string } | undefined {
  const answer = identity?.ageOver;
  if (answer === undefined) {
    return undefined;
  }
  return {
    label: t("identityProofing.sessions.identity.ageOver", { age: answer.age }),
    value: answer.over
      ? t("identityProofing.sessions.identity.ageOverYes")
      : t("identityProofing.sessions.identity.ageOverNo"),
  };
}

// DigiD's yes or no on being Dutch, for a result without a document's
// nationality; undefined when it has neither.
export function dutchNationalityLabel(
  identity: { dutchNationality?: boolean | null } | undefined,
  t: TFunction,
): string | undefined {
  if (
    identity?.dutchNationality === undefined ||
    identity.dutchNationality === null
  ) {
    return undefined;
  }
  return identity.dutchNationality
    ? t("identityProofing.sessions.identity.dutch")
    : t("identityProofing.sessions.identity.notDutch");
}

// The BSN row, for a flow that asked for it: empty when it got none.
export function registeredFacts(
  identity: { bsn?: string | null } | undefined,
  t: TFunction,
): { label: string; value: string }[] {
  if (identity?.bsn === undefined) {
    return [];
  }
  return [
    {
      label: t("identityProofing.sessions.identity.bsn"),
      value: identity.bsn ?? "—",
    },
  ];
}

// Whether a result has a nationality row: its flow asked for the nationality
// or DigiD's yes or no on being Dutch.
export function asksNationality(
  identity:
    | { nationality?: string | null; dutchNationality?: boolean | null }
    | undefined,
): boolean {
  return (
    identity?.nationality !== undefined ||
    identity?.dutchNationality !== undefined
  );
}

// Whether flow's result carries the holder's name and date of birth (the
// document data, dg1, without the age check, which withholds the date), which
// a request for one known person is matched against (proofing.readsIdentity).
// The service hands a flow back listing what it releases.
export function readsIdentity(
  flow: { requestedAttributes?: string[] } | undefined,
): boolean {
  const attributes = flow?.requestedAttributes ?? [];
  return (
    attributes.includes(ATTRIBUTE_DOCUMENT) &&
    !attributes.includes(ATTRIBUTE_AGE_OVER)
  );
}

// Whether a flow with diplomas, employment or a VOG must read the name and
// date of birth (proofing.identityRequired): a required diploma's,
// Verzekeringsbericht's or VOG's holder is checked against them.
export function identityRequired(
  diplomas: DiplomaMode,
  employment: EmploymentMode = "off",
  vog: VogMode = "off",
): boolean {
  return diplomas !== "off" || employment !== "off" || vog !== "off";
}

// What the Verify a person form sends: an identity check on a flow, or one of
// the data requests every org offers, on the org's own flow of that kind.
export type SendKind = "identity" | DataRequestKind;

export const SEND_KINDS: readonly SendKind[] = [
  "identity",
  ...DATA_REQUEST_KINDS,
];

// The send form's flows for kind: the identity flows an external person can be
// sent from the app (externalFlows), or the org's own flow of a data request
// kind, none while they load.
export function sendKindFlows<
  T extends { completable: boolean; default: boolean; kind?: string },
>(
  kind: SendKind,
  identityFlows: readonly T[],
  dataRequestFlows: readonly T[] | undefined,
): { sendable: T[]; initial: T | undefined } {
  if (kind === "identity") {
    return externalFlows(identityFlows);
  }
  return withInitial(
    (dataRequestFlows ?? []).filter((flow) => flow.kind === kind),
  );
}

// What a request names: its flow, or a data request's kind.
export function requestTarget(
  kind: SendKind,
  flowId: string,
): { flowId: string } | { flowKind: DataRequestKind } {
  return kind === "identity" ? { flowId } : { flowKind: kind };
}

// The on-screen page's query: the flow it runs, or the data request kind,
// whose flow it reads itself.
export function verifySearch(kind: SendKind, flowId: string): string {
  const params: Record<string, string> =
    kind === "identity" ? { flow: flowId } : { kind };
  return new URLSearchParams(params).toString();
}

// The data request kind a query names, if it names one.
export function dataRequestKindOf(
  value: string | null,
): DataRequestKind | undefined {
  return DATA_REQUEST_KINDS.find((kind) => kind === value);
}

interface SendFields {
  email: string;
  name: string;
  birthDate: string | undefined;
  // Only this person may pass: set by its switch, on a flow that reads identity.
  passing: boolean;
  // Passing is matched on the name too, so it asks for one whatever the name
  // switch says.
  nameShown: boolean;
  missing: { email: boolean; name: boolean; birthDate: boolean };
}

// What the Verify a person form sends, and what it still lacks. A field whose
// switch is off, or whose channel does not use it, sends nothing even if it
// was filled before; only a mail carries an address.
export function sendRequestFields(input: {
  delivery: ProofingChannel;
  matchable: boolean;
  nameOn: boolean;
  passOn: boolean;
  email: string;
  name: string;
  birthDate: string;
}): SendFields {
  const passing = input.passOn && input.matchable;
  const nameShown = input.nameOn || passing;
  const mailed = input.delivery === "email";
  const email = mailed ? input.email.trim() : "";
  const name = nameShown ? input.name.trim() : "";
  const birthDate = passing ? input.birthDate : undefined;

  return {
    email,
    name,
    birthDate,
    passing,
    nameShown,
    missing: {
      email: mailed && !email.includes("@"),
      name: nameShown && name === "",
      birthDate: passing && input.birthDate === "",
    },
  };
}

// Why an uploaded diploma extract was not kept, from its verdict's reason.
// An unknown reason is shown as is.
export function diplomaRejectionReason(reason: string, t: TFunction): string {
  switch (reason) {
    case "not_a_diploma":
      return t("identityProofing.diplomas.reasons.notADiploma");
    case "signature_invalid":
      return t("identityProofing.diplomas.reasons.signatureInvalid");
    case "holder_mismatch":
      return t("identityProofing.diplomas.reasons.holderMismatch");
    case "duplicate":
      return t("identityProofing.diplomas.reasons.duplicate");
    default:
      return reason;
  }
}

// Whether the document step can end: every document the flow asks for has a
// kept file, or the time to add them is up.
export function documentStepDone({
  diplomasAsked,
  diplomasHeld,
  statementAsked,
  statementKept,
  vogAsked = false,
  vogKept = false,
  secondsLeft,
}: {
  diplomasAsked: boolean;
  diplomasHeld: number;
  statementAsked: boolean;
  statementKept: boolean;
  vogAsked?: boolean;
  vogKept?: boolean;
  secondsLeft: number;
}): boolean {
  if (secondsLeft === 0) return true;
  return (
    (!diplomasAsked || diplomasHeld > 0) &&
    (!statementAsked || statementKept) &&
    (!vogAsked || vogKept)
  );
}

// Why an uploaded document was not kept, from its verdict: what the step
// refuses before a check, else that document's own reason.
export function documentRejectionReason(
  verdict: { kind?: string; reason?: string },
  t: TFunction,
): string {
  const reason = verdict.reason ?? "";
  switch (reason) {
    case "not_supported":
      return t("identityProofing.documents.reasons.notSupported");
    case "not_asked":
      return t("identityProofing.documents.reasons.notAsked");
    case "too_many":
      return t("identityProofing.documents.reasons.tooMany");
    case "check_failed":
      return t("identityProofing.documents.reasons.checkFailed");
  }
  if (verdict.kind === "employment") {
    return reason === "duplicate"
      ? t("identityProofing.employment.reasons.duplicate")
      : employmentRejectionReason(reason, t);
  }
  if (verdict.kind === "vog") {
    return vogRejectionReason(reason, t);
  }
  return diplomaRejectionReason(reason, t);
}

// The reason of a file whose seal could not be checked at upload: not
// refused but kept for a reviewer, so the subject has given it.
export const SEAL_CHECK_PENDING = "seal_check_pending";

// What one document upload decided: the files a reviewer checks the seal of,
// and those refused.
export function splitVerdicts<
  V extends { accepted: boolean; kind?: string; reason?: string },
>(
  verdicts: V[],
): {
  uncheckedDiplomas: number;
  statementUnchecked: boolean;
  unchecked: V[];
  refused: V[];
} {
  const unchecked = verdicts.filter((v) => v.reason === SEAL_CHECK_PENDING);
  return {
    uncheckedDiplomas: unchecked.filter((v) => v.kind === "diploma").length,
    statementUnchecked: unchecked.some((v) => v.kind === "employment"),
    unchecked,
    refused: verdicts.filter(
      (v) => !v.accepted && v.reason !== SEAL_CHECK_PENDING,
    ),
  };
}

// Why an uploaded Verzekeringsbericht was not kept, from its verdict's
// reason. An unknown reason is shown as is.
export function employmentRejectionReason(
  reason: string,
  t: TFunction,
): string {
  switch (reason) {
    case "not_a_statement":
      return t("identityProofing.employment.reasons.notAStatement");
    case "signature_invalid":
      return t("identityProofing.employment.reasons.signatureInvalid");
    case "holder_mismatch":
      return t("identityProofing.employment.reasons.holderMismatch");
    case "stale":
      return t("identityProofing.employment.reasons.stale");
    default:
      return reason;
  }
}

// Why an uploaded VOG was not kept, from its verdict's reason. An unknown
// reason is shown as is.
export function vogRejectionReason(reason: string, t: TFunction): string {
  switch (reason) {
    case "unreadable":
      return t("identityProofing.vog.reasons.unreadable");
    case "not_authentic":
      return t("identityProofing.vog.reasons.notAuthentic");
    case "holder_mismatch":
      return t("identityProofing.vog.reasons.holderMismatch");
    case "duplicate":
      return t("identityProofing.vog.reasons.duplicate");
    default:
      return reason;
  }
}

// Why a kept statement sends the session to review, as the wallet decides it:
// no current job, or a current UWV benefit or other income beside one.
// undefined for none.
export function employmentReview(
  kept: ProofingEmployment,
): "noJob" | "benefit" | "otherIncome" | undefined {
  if (!kept.employed) return "noJob";
  if (kept.relations.some((r) => r.kind === EMPLOYMENT_KIND.benefit))
    return "benefit";
  if (kept.relations.some((r) => r.kind === EMPLOYMENT_KIND.otherIncome)) {
    return "otherIncome";
  }
  return undefined;
}

// The copy an identity proofing API error shows, keyed on its stable code.
const PROOFING_ERROR_KEYS = {
  no_encryption_key: "identityProofing.errors.noEncryptionKey",
  flow_not_found: "identityProofing.errors.flowNotFound",
  flow_not_completable: "identityProofing.errors.flowNotCompletable",
  flow_not_allowed: "identityProofing.errors.flowNotAllowed",
  member_not_found: "identityProofing.errors.memberNotFound",
  no_default_flow: "identityProofing.errors.noDefaultFlow",
  proofing_paused: "identityProofing.errors.proofingPaused",
  api_key_not_found: "identityProofing.errors.apiKeyNotFound",
  api_key_not_revealable: "identityProofing.errors.apiKeyNotRevealable",
  session_not_found: "identityProofing.errors.sessionNotFound",
  not_under_review: "identityProofing.errors.notUnderReview",
  address_not_under_review: "identityProofing.errors.addressNotUnderReview",
  own_review: "identityProofing.errors.ownReview",
  reference_photo_required: "identityProofing.errors.referencePhotoRequired",
  organization_not_found: "identityProofing.errors.organizationNotFound",
  webhook_not_found: "identityProofing.errors.webhookNotFound",
  link_started: "identityProofing.errors.linkStarted",
  session_over: "identityProofing.errors.sessionOver",
  yivi_elsewhere: "identityProofing.errors.yiviElsewhere",
  device_active: "identityProofing.errors.deviceActive",
  app_finished: "identityProofing.errors.appFinished",
  diplomas_need_page: "identityProofing.errors.diplomasNeedPage",
  hosted_disabled: "identityProofing.errors.hostedDisabled",
  redirect_not_allowed: "identityProofing.errors.redirectNotAllowed",
  redirect_origin_in_use: "identityProofing.errors.redirectOriginInUse",
  data_request_flow: "identityProofing.errors.dataRequestFlow",
  diplomas_closed: "identityProofing.errors.diplomasClosed",
  diplomas_not_asked: "identityProofing.errors.diplomasNotAsked",
  address_needs_page: "identityProofing.errors.addressNeedsPage",
  address_closed: "identityProofing.errors.addressClosed",
  address_not_asked: "identityProofing.errors.addressNotAsked",
  address_not_found: "identityProofing.errors.addressNotFound",
  employment_needs_page: "identityProofing.errors.employmentNeedsPage",
  document_scan_needs_page: "identityProofing.errors.documentScanNeedsPage",
  document_scan_failed: "identityProofing.errors.documentScanFailed",
  document_scan_mismatch: "identityProofing.errors.documentScanMismatch",
  document_scan_unavailable: "identityProofing.errors.documentScanUnavailable",
  document_scan_done: "identityProofing.errors.documentScanDone",
  document_scan_pending: "identityProofing.errors.documentScanPending",
  no_document_scanner: "identityProofing.errors.noDocumentScanner",
  employment_closed: "identityProofing.errors.employmentClosed",
  employment_not_asked: "identityProofing.errors.employmentNotAsked",
  no_employment_checker: "identityProofing.errors.noEmploymentChecker",
  vog_needs_page: "identityProofing.errors.vogNeedsPage",
  vog_closed: "identityProofing.errors.vogClosed",
  vog_not_asked: "identityProofing.errors.vogNotAsked",
  no_vog_checker: "identityProofing.errors.noVogChecker",
  no_diploma_checker: "identityProofing.errors.noDiplomaChecker",
  seal_check_unavailable: "identityProofing.errors.sealCheckUnavailable",
  seal_unchecked: "identityProofing.errors.sealUnchecked",
  flow_no_identity: "identityProofing.errors.flowNoIdentity",
  data_flow_for_member: "identityProofing.errors.dataFlowForMember",
  export_unavailable: "identityProofing.errors.exportUnavailable",
  reasons_missing: "identityProofing.errors.reasonsMissing",
  // An admin by role whose mandate was withdrawn: the backend refuses every
  // admin call, though the role still shows the admin's tabs.
  mandate_withdrawn: "identityProofing.errors.mandateWithdrawn",
  wallet_not_active: "toasts.walletNotActive",
  legal_retention: "identityProofing.errors.legalRetention",
  // too_large is a diploma or Verzekeringsbericht upload's,
  // payload_too_large a branding logo's.
  too_large: "identityProofing.errors.tooLarge",
  payload_too_large: "identityProofing.errors.tooLarge",
} as const;

const SERVER_MESSAGE_CODES = new Set([
  "too_many_files",
  "invalid_input",
  "rejected_by_provider",
]);

export function proofingErrorMessage(error: unknown, t: TFunction): string {
  const code = errorCode(error);
  if (code !== null && Object.hasOwn(PROOFING_ERROR_KEYS, code)) {
    return t(PROOFING_ERROR_KEYS[code as keyof typeof PROOFING_ERROR_KEYS]);
  }
  if (code !== null && SERVER_MESSAGE_CODES.has(code)) {
    return serverMessage(error) ?? t("identityProofing.errors.generic");
  }
  return t("identityProofing.errors.generic");
}

// What a hosted link's subject is told when a call fails. The wallet's copy
// speaks to its members ("an admin can resume it", "pick another flow"), so
// whatever the subject cannot act on reads as the link not working for now.
export function hostedErrorMessage(error: unknown, t: TFunction): string {
  switch (errorCode(error)) {
    case null:
    case "rate_limited":
      return t("identityProofing.errors.generic");
    case "link_started":
    case "device_active":
    case "yivi_elsewhere":
    case "app_finished":
    case "diplomas_closed":
    case "employment_closed":
    case "vog_closed":
    case "document_scan_failed":
    case "document_scan_mismatch":
    case "document_scan_unavailable":
    case "document_scan_done":
    case "document_scan_pending":
    case "seal_check_unavailable":
    case "export_unavailable":
    case "too_large":
    case "payload_too_large":
    case "too_many_files":
    case "invalid_input":
    case "rejected_by_provider":
      return proofingErrorMessage(error, t);
    case "session_over":
      return t("proofLink.errors.sessionOver");
    default:
      return t("proofLink.errors.unavailable");
  }
}

// The error message a verify page shows: the subject's copy on a hosted link,
// the members' on the on-screen page.
export function verifyErrorMessage(
  target: { kind: "request" | "hosted" },
  error: unknown,
  t: TFunction,
): string {
  return target.kind === "hosted"
    ? hostedErrorMessage(error, t)
    : proofingErrorMessage(error, t);
}

// The worker makes a due delivery's first send within seconds; a failing one
// retries with backoff for about a day.
const DELIVERY_FIRST_SEND_POLL_MS = 5_000;
const DELIVERY_RETRY_POLL_MS = 60_000;

// How often the org's webhook deliveries are re-read: soon while one waits
// for its first send, slowly while one retries, not at all once none is
// pending.
export function deliveriesPollInterval(
  deliveries: readonly { status: string; attempts: number }[] | undefined,
): number | false {
  const pending = (deliveries ?? []).filter((d) => d.status === "pending");
  if (pending.length === 0) return false;
  return pending.some((d) => d.attempts === 0)
    ? DELIVERY_FIRST_SEND_POLL_MS
    : DELIVERY_RETRY_POLL_MS;
}

// The outcome counts of a set of stats rows, summed.
export interface ProofingTotals {
  sessions: number;
  approved: number;
  rejected: number;
  needsReview: number;
  expired: number;
  cancelled: number;
}

const NO_SESSIONS: ProofingTotals = {
  sessions: 0,
  approved: 0,
  rejected: 0,
  needsReview: 0,
  expired: 0,
  cancelled: 0,
};

export function sumProofingStats(
  rows: readonly ProofingTotals[],
): ProofingTotals {
  return rows.reduce(
    (sum, row) => ({
      sessions: sum.sessions + row.sessions,
      approved: sum.approved + row.approved,
      rejected: sum.rejected + row.rejected,
      needsReview: sum.needsReview + row.needsReview,
      expired: sum.expired + row.expired,
      cancelled: sum.cancelled + row.cancelled,
    }),
    NO_SESSIONS,
  );
}

// Stats rows summed per key: per flow.
export function proofingStatsBy<T extends ProofingTotals>(
  rows: readonly T[],
  key: (row: T) => string,
): Map<string, ProofingTotals> {
  const groups = new Map<string, T[]>();
  for (const row of rows) {
    const k = key(row);
    groups.set(k, [...(groups.get(k) ?? []), row]);
  }
  return new Map([...groups].map(([k, group]) => [k, sumProofingStats(group)]));
}

// A requested-data value the wallet has copy for; the backend may add others.
export type RequestedAttribute = (typeof REQUESTED_ATTRIBUTES)[number]["value"];

export function isRequestedAttribute(
  value: string,
): value is RequestedAttribute {
  return REQUESTED_ATTRIBUTES.some((a) => a.value === value);
}

// A flow step the wallet has copy for.
export type ProofingStep =
  | typeof STEP_DOCUMENT_CAPTURE
  | typeof STEP_NFC_READ
  | typeof STEP_DOCUMENT_PHOTO
  | typeof STEP_FACE_VERIFICATION;

const PROOFING_STEPS: ReadonlySet<string> = new Set([
  STEP_DOCUMENT_CAPTURE,
  STEP_NFC_READ,
  STEP_DOCUMENT_PHOTO,
  STEP_FACE_VERIFICATION,
]);

export function isProofingStep(value: string): value is ProofingStep {
  return PROOFING_STEPS.has(value);
}

// Whether a flow asks for a step of its own: required, or always reviewed.
// EmploymentMode and DiplomaMode have the same values.
export function stepAsked(mode: AddressMode | undefined): boolean {
  return mode !== undefined && mode !== "off";
}

// The steps after the identity check whose reason, optional, a flow keeps in
// attributeReasons beside the requested items.
export const STEP_REASONS = [
  "address",
  "diplomas",
  "employment",
  "vog",
] as const;
export type StepReason = (typeof STEP_REASONS)[number];

// The steps of STEP_REASONS a flow asks.
export function askedStepReasons(modes: {
  address: AddressMode;
  diplomas: DiplomaMode;
  employment: EmploymentMode;
  vog: VogMode;
}): StepReason[] {
  return STEP_REASONS.filter((step) => modes[step] !== "off");
}

// A flow version's steps in words, in the order the app runs them; a step the
// wallet has no copy for shows as it is.
export function flowStepLabels(
  flow: {
    steps: readonly string[];
    diplomaMode?: DiplomaMode;
    addressMode?: AddressMode;
    employmentMode?: EmploymentMode;
    vogMode?: VogMode;
  },
  t: TFunction,
): string[] {
  const labels = flow.steps.map((step) =>
    isProofingStep(step) ? t(`identityProofingFlows.steps.${step}`) : step,
  );
  // The wallet's own steps, after the app's: given in the browser.
  if (stepAsked(flow.addressMode)) {
    labels.push(t("identityProofingFlows.steps.address"));
  }
  const documents = [
    ...(stepAsked(flow.diplomaMode)
      ? [t("identityProofingFlows.documents.diploma")]
      : []),
    ...(stepAsked(flow.employmentMode)
      ? [t("identityProofingFlows.documents.employment")]
      : []),
    ...(stepAsked(flow.vogMode)
      ? [t("identityProofingFlows.documents.vog")]
      : []),
  ];
  if (documents.length > 0) {
    labels.push(
      t("identityProofingFlows.steps.documents", {
        documents: documents.join(", "),
      }),
    );
  }
  return labels;
}

// The people lists' filters: every session, or one outcome; "review" is the
// review queue and "in_progress" a session its subject has not finished.
// Cancelled sessions show under "all" only.
export const SESSION_FILTERS = [
  "all",
  "in_progress",
  "review",
  "verified",
  "failed",
  "expired",
] as const;
export type SessionFilter = (typeof SESSION_FILTERS)[number];

const FILTER_STATUSES: Record<
  Exclude<SessionFilter, "all">,
  readonly string[]
> = {
  in_progress: ["pending", "in_progress"],
  review: ["needs_review"],
  verified: ["approved"],
  failed: ["rejected"],
  expired: ["expired"],
};

export function matchesSessionFilter(
  status: string,
  filter: SessionFilter,
): boolean {
  return filter === "all" || FILTER_STATUSES[filter].includes(status);
}

export function sessionFilterCounts(
  requests: readonly { status: string }[],
): Record<SessionFilter, number> {
  const count = (filter: SessionFilter): number =>
    requests.filter((r) => matchesSessionFilter(r.status, filter)).length;
  return {
    all: requests.length,
    in_progress: count("in_progress"),
    review: count("review"),
    verified: count("verified"),
    failed: count("failed"),
    expired: count("expired"),
  };
}

// Whether a request list is as long as one list read returns: it may then have
// been cut off, so a count read from it is only a lower bound.
export function requestListCapped(requests: readonly unknown[]): boolean {
  return requests.length >= MAX_LISTED_REQUESTS;
}

// A count read from a request list, for display: the number, or the number
// with a "+" when the list may have been cut off, as "200+" for all of them.
export function listedCount(
  count: number,
  capped: boolean,
  t: TFunction,
): string {
  return capped
    ? t("identityProofing.requests.atLeast", { count })
    : String(count);
}

// Whose retention a people list states: the org's across every flow, the one
// flow's it is narrowed to, or none for a flow the caller cannot read (a
// member's, on a flow no longer offered to members), rather than the org's,
// which may not be that flow's.
export type RetentionOf<F> =
  { kind: "org" } | { kind: "flow"; flow: F } | { kind: "unknown" };

export function peopleRetentionOf<F extends { id: string }>(
  flowId: string,
  flows: readonly F[] | undefined,
): RetentionOf<F> {
  if (flowId === "") return { kind: "org" };
  const flow = flows?.find((f) => f.id === flowId);
  return flow ? { kind: "flow", flow } : { kind: "unknown" };
}

// The flows requests were sent on, by name: what a flow filter offers. The
// requests are newest first and each keeps the name its flow had when it was
// sent, so the first one seen names the flow as it is now.
export function requestFlows(
  requests: readonly { flowId: string; flowName: string }[],
): { id: string; name: string }[] {
  const names = new Map<string, string>();
  for (const r of requests) {
    if (!names.has(r.flowId)) {
      names.set(r.flowId, r.flowName);
    }
  }

  return [...names]
    .map(([id, name]) => ({ id, name }))
    .sort((a, b) => a.name.localeCompare(b.name));
}

const SECONDS_PER_DAY = 86_400;

// How many days after a check ends a flow's personal data is purged: the flow's
// own retention when it sets one, else the org's.
export function flowPurgeDays(
  flow: { retentionOverrideSeconds?: number },
  settings: { dataRetentionDays: number },
): number {
  const override = flow.retentionOverrideSeconds ?? 0;
  return override > 0
    ? Math.ceil(override / SECONDS_PER_DAY)
    : settings.dataRetentionDays;
}

// The days a flow may keep its finished sessions, besides following the org's
// retention (0).
const FLOW_RETENTION_DAYS = [1, 30, 90] as const;

// The retentions a flow's picker offers, in seconds. A flow whose own is none
// of the offered days keeps it as a choice, so opening it changes nothing.
export function retentionChoices(current: number): number[] {
  const offered = FLOW_RETENTION_DAYS.map((days) => days * SECONDS_PER_DAY);
  const own = current > 0 && !offered.includes(current) ? [current] : [];
  return [FOLLOW_ORG, ...[...offered, ...own].sort((a, b) => a - b)];
}

// Seconds as whole days; undefined for a part of a day.
export function wholeDays(seconds: number): number | undefined {
  return seconds % SECONDS_PER_DAY === 0
    ? seconds / SECONDS_PER_DAY
    : undefined;
}

const MS_PER_SECOND = 1000;
const SECONDS_PER_MINUTE = 60;
const SECONDS_PAD = 2;

// How long a finished session ran, in whole seconds: from the send to its
// outcome, or to its expiry for one nobody finished. Undefined while it runs.
export function sessionDurationSeconds(request: {
  status: string;
  createdAt: string;
  completedAt?: string;
  linkExpiresAt: string;
}): number | undefined {
  const end =
    request.completedAt ??
    (request.status === "expired" ? request.linkExpiresAt : undefined);
  if (end === undefined) {
    return undefined;
  }
  const ms = Date.parse(end) - Date.parse(request.createdAt);
  return Number.isFinite(ms)
    ? Math.max(0, Math.round(ms / MS_PER_SECOND))
    : undefined;
}

// "m:ss", as a stopwatch reads.
export function formatDuration(seconds: number): string {
  const minutes = Math.floor(seconds / SECONDS_PER_MINUTE);
  const rest = String(seconds % SECONDS_PER_MINUTE).padStart(SECONDS_PAD, "0");
  return `${minutes}:${rest}`;
}

// Whole seconds from now until expiresAt, never below zero: what an on-screen
// session's countdown shows.
export function secondsUntil(expiresAt: string, nowMs: number): number {
  const ms = Date.parse(expiresAt) - nowMs;
  return Number.isFinite(ms) ? Math.max(0, Math.ceil(ms / MS_PER_SECOND)) : 0;
}

// The short form of a request id shown in tables: enough to tell rows apart
// and to find the full id in the audit log.
const SHORT_ID_LENGTH = 8;

export function shortRequestId(id: string): string {
  return id.replaceAll("-", "").slice(0, SHORT_ID_LENGTH);
}

// The session lifetimes a flow may set, mirroring SessionTTLOptions in
// backend/internal/proofing (identity-proofing.test.ts holds the two
// together).
export const SESSION_TTL_OPTIONS_SECONDS = [120, 300, 600] as const;

const SECONDS_IN_MINUTE = 60;

export function ttlMinutes(seconds: number): number {
  return Math.round(seconds / SECONDS_IN_MINUTE);
}

const MAIL_ADDRESS = /^[^\s@]+@[^\s@]+$/;
const MAILTO_SCHEME = "mailto:";
const WEB_PROTOCOLS: ReadonlySet<string> = new Set(["http:", "https:"]);

interface SupportLink {
  href: string;
  kind: "mail" | "web";
}

// Where a support contact leads: a mail address opens the mail app and a web
// address its page. Anything else (a phone number, opening hours) is text.
export function supportContactLink(contact: string): SupportLink | undefined {
  const value = contact.trim();

  // Not URL.canParse: Safari 16 lacks it.
  let url: URL | undefined;
  try {
    url = new URL(value);
  } catch {
    url = undefined;
  }

  // Before the mail test: a /@handle path or user@host matches MAIL_ADDRESS.
  if (url && WEB_PROTOCOLS.has(url.protocol)) {
    return { href: url.href, kind: "web" };
  }

  const address = value.toLowerCase().startsWith(MAILTO_SCHEME)
    ? value.slice(MAILTO_SCHEME.length)
    : value;

  return MAIL_ADDRESS.test(address)
    ? { href: `${MAILTO_SCHEME}${address}`, kind: "mail" }
    : undefined;
}

// How long a mailed session runs on a flow: its own lifetime, else the
// organisation's, which is unknown until the settings are read.
export function mailLifetimeMinutes(
  flow: Pick<ProofingFlow, "sessionTtlSeconds"> | undefined,
  orgSeconds: number | undefined,
): number | undefined {
  const own = flow?.sessionTtlSeconds ?? FOLLOW_ORG;
  const seconds = own === FOLLOW_ORG ? orgSeconds : own;

  return seconds === undefined ? undefined : ttlMinutes(seconds);
}

// A delivery answered 2xx.
const HTTP_SUCCESS_CLASS = 2;
const HTTP_STATUS_CLASS_DIVISOR = 100;

export function isSuccessStatus(code: number): boolean {
  return Math.floor(code / HTTP_STATUS_CLASS_DIVISOR) === HTTP_SUCCESS_CLASS;
}

// The deliveries to the org's own endpoint. Those to the wallet's default
// endpoint carry no endpointUrl and are the wallet's, not the org's software.
export function ownEndpointDeliveries(
  deliveries: readonly WebhookDelivery[],
): WebhookDelivery[] {
  return deliveries.filter((d) => d.endpointUrl !== undefined);
}

// The languages a hosted page form shows ticked: none saved is every one.
export function selectedLocales(saved: readonly string[]): string[] {
  return saved.length === 0 ? [...SUPPORTED_LANGUAGES] : [...saved];
}

// Every language ticked is saved as none, so a language added later is offered
// too.
export function savedLocales(selected: readonly string[]): string[] {
  return selected.length === SUPPORTED_LANGUAGES.length ? [] : [...selected];
}

// The return page a Hosted page form saves: trimmed, and none on a flow that
// always ends on its thank-you page.
export function savedReturnUrl(draft: ProofingFlowHosted): string {
  return draft.completion === "redirect" ? draft.returnUrl.trim() : "";
}

// What a Hosted page form saves.
export function hostedToSave(draft: ProofingFlowHosted): ProofingFlowHosted {
  return {
    ...draft,
    locales: savedLocales(draft.locales),
    returnUrl: savedReturnUrl(draft),
  };
}

// A flow's Hosted page form as saved: Cancel goes back to it.
export function hostedDraft(saved: ProofingFlowHosted): ProofingFlowHosted {
  return { ...saved, locales: selectedLocales(saved.locales) };
}

// Whether the Hosted page form holds a change from what is saved.
export function hostedDraftDirty(
  draft: ProofingFlowHosted,
  saved: ProofingFlowHosted,
): boolean {
  const seed = hostedDraft(saved);
  return (
    draft.enabled !== seed.enabled ||
    draft.completion !== seed.completion ||
    savedReturnUrl(draft) !== seed.returnUrl ||
    draft.followUp !== seed.followUp ||
    draft.locales.join() !== seed.locales.join()
  );
}

// The reason an item is collected, in the language the person reads: "nl-NL"
// reads Dutch. None when the flow gives none in it, so the page says nothing
// rather than something in a language the person may not read.
export function reasonIn(
  reasons: Readonly<Record<string, string>> | undefined,
  language: string,
): string | undefined {
  const text = reasons?.[language.split("-")[0].toLowerCase()]?.trim();
  return text === "" ? undefined : text;
}

// The text colour readable on a #rrggbb fill (WCAG relative luminance): the
// branding preview mirrors what the mail shell does to its button label.
const LUMINANCE_THRESHOLD = 0.179;
const HEX_COLOR = /^#[0-9a-fA-F]{6}$/;
const CHANNEL_MAX = 255;
const SRGB_LINEAR_LIMIT = 0.03928;
const SRGB_LINEAR_DIVISOR = 12.92;
const SRGB_OFFSET = 0.055;
const SRGB_SCALE = 1.055;
const SRGB_GAMMA = 2.4;
const LUMINANCE_WEIGHTS = [0.2126, 0.7152, 0.0722] as const;
const HEX_RADIX = 16;
const HEX_PAIR = 2;

export function isHexColor(value: string): boolean {
  return HEX_COLOR.test(value);
}

// A colour field that holds something and not a #rrggbb; empty falls back.
export function isInvalidColor(value: string): boolean {
  return value !== "" && !isHexColor(value);
}

export function readableTextOn(hex: string): "#ffffff" | "#000000" {
  if (!isHexColor(hex)) {
    return "#ffffff";
  }
  const luminance = LUMINANCE_WEIGHTS.reduce((sum, weight, i) => {
    const start = 1 + i * HEX_PAIR;
    const c =
      Number.parseInt(hex.slice(start, start + HEX_PAIR), HEX_RADIX) /
      CHANNEL_MAX;
    const linear =
      c <= SRGB_LINEAR_LIMIT
        ? c / SRGB_LINEAR_DIVISOR
        : ((c + SRGB_OFFSET) / SRGB_SCALE) ** SRGB_GAMMA;
    return sum + weight * linear;
  }, 0);
  return luminance > LUMINANCE_THRESHOLD ? "#000000" : "#ffffff";
}

// The app a subject proofed with, as the backend reports it (proofingprovider
// Method). No method is a session nobody opened; an unknown one shows as is.
export function proofingMethodLabel(
  method: string | undefined,
  t: TFunction,
): string {
  switch (method) {
    case "idem_app":
      return t("identityProofing.methods.idemApp");
    case "yivi_app":
      return t("identityProofing.methods.yiviApp");
    case "browser":
      return t("identityProofing.methods.browser");
    case undefined:
    case "":
      return "—";
    default:
      return method;
  }
}

// What a session timeline shows under an event: the app used, the assurance
// reached and why it failed, read from the event's "after" snapshot. The
// status change itself is the event's own label.
export function sessionEventDetail(
  metadata: Record<string, unknown>,
  t: TFunction,
): string[] {
  const after = metadata.after;
  if (typeof after !== "object" || after === null) {
    return [];
  }
  const fields = after as Record<string, unknown>;
  const parts: string[] = [];
  if (typeof fields.method === "string" && fields.method !== "") {
    parts.push(proofingMethodLabel(fields.method, t));
  }
  if (typeof fields.eidasLevel === "string" && fields.eidasLevel !== "") {
    parts.push(t("identityProofing.flows.eidas", { level: fields.eidasLevel }));
  }
  if (typeof fields.errorCode === "string" && fields.errorCode !== "") {
    parts.push(proofingRejectionReason(fields.errorCode, t));
  }
  if (typeof fields.flowVersion === "number") {
    parts.push(
      t("identityProofingFlows.versionShort", { version: fields.flowVersion }),
    );
  }
  return [
    ...parts,
    ...documentEventDetail(fields, t),
    ...decisionEventDetail(fields, t),
  ];
}

// What an uploaded document's event adds: which document went to a reviewer
// as its seal could not be checked, that a refusal or keep came from a
// reviewer checking that seal again, and the file.
function documentEventDetail(
  fields: Record<string, unknown>,
  t: TFunction,
): string[] {
  const parts: string[] = [];
  if (
    fields.sealUnchecked === true &&
    (fields.kind === "diplomas" || fields.kind === "employment")
  ) {
    parts.push(t(`identityProofing.documents.kinds.${fields.kind}`));
  }
  if (fields.sealCheckedAgain === true) {
    parts.push(t("identityProofing.sessions.sealCheckedAgain"));
  }
  if (typeof fields.fileName === "string" && fields.fileName !== "") {
    parts.push(fields.fileName);
  }
  return parts;
}

// The reviewer's copy for why a diploma or Verzekeringsbericht was refused; undefined for a
// reason it does not know, shown as is.
export const SEAL_REFUSAL_KEYS: Record<
  string,
  `identityProofing.reviews.seal.reasons.${
    | "signatureInvalid"
    | "holderMismatch"
    | "notADocument"
    | "stale"
    | "duplicate"}`
> = {
  signature_invalid: "identityProofing.reviews.seal.reasons.signatureInvalid",
  holder_mismatch: "identityProofing.reviews.seal.reasons.holderMismatch",
  not_a_diploma: "identityProofing.reviews.seal.reasons.notADocument",
  not_a_statement: "identityProofing.reviews.seal.reasons.notADocument",
  stale: "identityProofing.reviews.seal.reasons.stale",
  duplicate: "identityProofing.reviews.seal.reasons.duplicate",
};

// What an employment or diplomas review's decision reads as, per state.
const STEP_OUTCOME_KEYS = {
  employment: {
    confirmed: "employmentConfirmed",
    rejected: "employmentRejected",
    lapsed: "employmentLapsed",
  },
  diplomas: {
    confirmed: "diplomasConfirmed",
    rejected: "diplomasRejected",
    lapsed: "diplomasLapsed",
  },
} as const;

// What a review or address event adds: that an entered address goes to a
// reviewer, what a reviewer decided, and why. The backend leaves the reason
// out for a reader who may not see it.
function decisionEventDetail(
  fields: Record<string, unknown>,
  t: TFunction,
): string[] {
  const parts: string[] = [];
  if (
    typeof fields.verification === "string" &&
    fields.verification !== "registered"
  ) {
    parts.push(t("identityProofing.sessions.address.toReview"));
  }
  if (fields.decision === "approved" || fields.decision === "rejected") {
    parts.push(t(`identityProofing.reviews.outcome.${fields.decision}`));
  }
  if (
    fields.addressReview === "confirmed" ||
    fields.addressReview === "rejected"
  ) {
    parts.push(
      t(`identityProofing.sessions.address.tag.${fields.addressReview}`),
    );
  }
  if (
    (fields.kind === "address" ||
      fields.kind === "employment" ||
      fields.kind === "diplomas") &&
    (fields.state === "confirmed" ||
      fields.state === "rejected" ||
      fields.state === "lapsed")
  ) {
    parts.push(
      fields.kind === "address"
        ? t(`identityProofing.sessions.address.tag.${fields.state}`)
        : t(
            `identityProofing.reviews.outcome.${STEP_OUTCOME_KEYS[fields.kind][fields.state]}`,
          ),
    );
  }
  if (typeof fields.reason === "string" && fields.reason !== "") {
    // A check's own refusal, not a reviewer's free text.
    const refusal =
      fields.state === undefined && fields.decision === undefined
        ? SEAL_REFUSAL_KEYS[fields.reason]
        : undefined;
    parts.push(
      refusal === undefined
        ? t("identityProofing.reviews.decided.reason", {
            reason: fields.reason,
          })
        : t(refusal),
    );
  }
  return parts;
}

// What the send form does with the flow and channel it is given: the flow it
// sends (a pick no longer sendable falls back to the default), how (a flow that
// asks for diplomas, the address, employment or a VOG cannot be mailed, so it runs on
// screen; one whose "Allow sending this flow as a link" switch is off is
// neither mailed nor a link, so it runs on screen too) and whether it can
// check for one person (a
// flow reading name and date of birth). sendRequestFields has what the fields
// send and lack.
export function sendFormDecision<
  F extends {
    id: string;
    diplomaMode?: DiplomaMode;
    addressMode?: AddressMode;
    employmentMode?: EmploymentMode;
    vogMode?: VogMode;
    requestedAttributes?: string[];
    hostedEnabled?: boolean;
  },
>(input: {
  sendable: readonly F[];
  initial: F | undefined;
  picked: string;
  channel: ProofingChannel;
}): {
  flowId: string;
  linkable: boolean;
  mailable: boolean;
  matchable: boolean;
  delivery: ProofingChannel;
} {
  const flowId = input.sendable.some((f) => f.id === input.picked)
    ? input.picked
    : (input.initial?.id ?? "");
  const flow = input.sendable.find((f) => f.id === flowId);
  const linkable = flow?.hostedEnabled ?? true;
  const mailable = sendableByMail(flow);
  const matchable = readsIdentity(flow);
  const delivery: ProofingChannel =
    !linkable || (input.channel === "email" && !mailable)
      ? "on_screen"
      : input.channel;
  return { flowId, linkable, mailable, matchable, delivery };
}

// Whether a session's row shows its verified identity to this reader: an
// admin's, for a session with an outcome (one in review shows the reviewer
// who it is), never once it is purged.
export function showsSessionIdentity(
  request: Pick<ProofingRequest, "status" | "purgedAt">,
  isAdmin: boolean,
): boolean {
  return (
    isAdmin &&
    request.purgedAt === undefined &&
    (request.status === "approved" ||
      request.status === "rejected" ||
      request.status === "needs_review")
  );
}

// The outcomes a chip or face check reports.
// A document scan's verdicts on a photographed document.
export const DOCUMENT_VERDICTS = ["authentic", "doubtful", "fake"] as const;

export function isDocumentVerdict(
  value: string,
): value is (typeof DOCUMENT_VERDICTS)[number] {
  return (DOCUMENT_VERDICTS as readonly string[]).includes(value);
}

// The fields a document scan compares between the MRZ and the printed text,
// as the scan service names them.
export const ZONE_FIELDS = [
  "surname",
  "given_names",
  "surname_and_given_names",
  "document_number",
  "date_of_birth",
  "date_of_expiry",
  "sex",
  "nationality_code",
  "issuing_state_code",
  "personal_number",
] as const;

export function isZoneField(
  value: string,
): value is (typeof ZONE_FIELDS)[number] {
  return (ZONE_FIELDS as readonly string[]).includes(value);
}

// A compared field in words; an unknown one shows its name.
export function zoneFieldName(field: string, t: TFunction): string {
  return isZoneField(field)
    ? t(`identityProofing.sessions.identity.zoneFields.${field}`)
    : field.replaceAll("_", " ");
}

export const CHECK_OUTCOMES = [
  "valid",
  "invalid",
  "not_performed",
  "passed",
  "failed",
] as const;

export function isCheckOutcome(
  value: string,
): value is (typeof CHECK_OUTCOMES)[number] {
  return (CHECK_OUTCOMES as readonly string[]).includes(value);
}

// An identity image as an <img> source.
export function imageSource(image: ProofingImage): string {
  return `data:${image.mimeType};base64,${image.data}`;
}

// Who a session timeline event names as its actor: the member, the API key for
// a request it created, a non-user actor's label, or the system; null when the
// event's detail already says who.
export function timelineActor(
  event: AuditEvent,
  request: Pick<ProofingRequest, "apiKeyName">,
  t: TFunction,
  detail: readonly string[],
): string | null {
  if (event.actor) {
    return fullName(event.actor);
  }
  if (event.action === "identity_proofing.requested" && request.apiKeyName) {
    return t("identityProofing.sessions.viaApiKey", {
      name: request.apiKeyName,
    });
  }
  const label = auditActorLabel(event.actorLabel, t);
  if (label) return label;
  return detail.length > 0 ? null : t("auditLog.system");
}

// The last decision on a session's step (its address, its Verzekeringsbericht)
// in its timeline: who decided, when and why (absent for a reader the backend
// leaves the reason out for).
export interface StepReviewDecision {
  by: string | null;
  at: string;
  reason?: string;
}

export function latestStepDecision(
  events: readonly AuditEvent[],
  kind: StepReviewKind,
): StepReviewDecision | undefined {
  const event = events.findLast(
    (e) =>
      (e.action === "identity_proofing.review_item_decided" &&
        typeof e.metadata.after === "object" &&
        e.metadata.after !== null &&
        "kind" in e.metadata.after &&
        e.metadata.after.kind === kind) ||
      // An address decided before review items.
      (kind === "address" && e.action === "identity_proofing.address_reviewed"),
  );
  if (event === undefined) {
    return undefined;
  }
  const after = event.metadata.after;
  const reason =
    typeof after === "object" &&
    after !== null &&
    "reason" in after &&
    typeof after.reason === "string" &&
    after.reason !== ""
      ? after.reason
      : undefined;
  return {
    by: event.actor ? fullName(event.actor) : null,
    at: event.occurredAt,
    reason,
  };
}
