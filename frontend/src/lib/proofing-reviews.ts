import { EMPLOYMENT_KIND, isDataRequest } from "../api/identity-proofing";
import type { Me } from "../api/auth";
import type {
  AddressReviewState,
  ProofingRequest,
  ProofingResult,
  ProofingReviewInput,
  ReviewItemCounts,
  StepReviewKind,
} from "../api/identity-proofing";
import type { TFunction } from "i18next";
import {
  REVIEW_REASON_MAX_CHARS,
  ageOverFact,
  documentKindOf,
  requestSubject,
  zoneFieldName,
} from "./identity-proofing";
import { issuingCountryName } from "./issuing-countries";

// The Reviews page of an org, or the review page of one of its requests.
export function reviewPath(slug: string, requestId?: string): string {
  const reviews = `/${slug}/identity-proofing/reviews`;
  return requestId === undefined ? reviews : `${reviews}/${requestId}`;
}

// The person's name, or a word for one whose data was purged.
export function personName(request: ProofingRequest, t: TFunction): string {
  return (
    requestSubject(request).name || t("identityProofing.sessions.purgedSubject")
  );
}

// Who asked, and when; a purged request has no name left to say.
export function askedLine(
  request: ProofingRequest,
  when: string,
  t: TFunction,
): string {
  const { name } = requestSubject(request);
  return name === ""
    ? t("identityProofing.reviews.dataRequest.askedPurged", { date: when })
    : t("identityProofing.reviews.dataRequest.asked", { name, date: when });
}

// The Reviews page's views: what waits, narrowed to one kind, and what is
// closed.
export const REVIEW_TABS = [
  "all",
  "checks",
  "steps",
  "data",
  "closed",
] as const;
export type ReviewTab = (typeof REVIEW_TABS)[number];
export const DEFAULT_REVIEW_TAB: ReviewTab = "all";

export function reviewTabFrom(raw: string | null): ReviewTab {
  return REVIEW_TABS.find((tab) => tab === raw) ?? DEFAULT_REVIEW_TAB;
}

// The steps a reviewer decides, in the order the review walks through them:
// the Verzekeringsbericht, the diplomas, then the address.
const STEP_REVIEW_ORDER = ["employment", "diplomas", "address"] as const;

// Where a step's review stands; undefined for none.
export function reviewOfStep(
  request: ProofingRequest,
  step: StepReviewKind,
): AddressReviewState | undefined {
  switch (step) {
    case "employment":
      return request.employmentReview;
    case "diplomas":
      return request.diplomasReview;
    case "address":
      return request.addressReview;
  }
}

// When a step's review was decided or lapsed.
function stepReviewedAt(
  request: ProofingRequest,
  step: StepReviewKind,
): string | undefined {
  switch (step) {
    case "employment":
      return request.employmentReviewedAt;
    case "diplomas":
      return request.diplomasReviewedAt;
    case "address":
      return request.addressReviewedAt;
  }
}

// The step a request is reviewed for, apart from the check itself, which is
// decided: the first waiting in STEP_REVIEW_ORDER, else the first decided.
// Undefined for none.
export function stepReviewOf(
  request: ProofingRequest,
): StepReviewKind | undefined {
  if (request.flowKind !== "identity" || request.status === "needs_review") {
    return undefined;
  }
  return (
    STEP_REVIEW_ORDER.find((s) => reviewOfStep(request, s) === "pending") ??
    STEP_REVIEW_ORDER.find((s) => reviewOfStep(request, s) !== undefined)
  );
}

// What a reviewer decides on an identity check's session, in the order the
// review walks through it: the identity, then its steps (STEP_REVIEW_ORDER).
// Only what waits.
export type ReviewPart = "identity" | StepReviewKind;

export function waitingParts(request: ProofingRequest): ReviewPart[] {
  if (request.flowKind !== "identity") return [];
  return [
    ...(request.status === "needs_review" ? (["identity"] as const) : []),
    ...STEP_REVIEW_ORDER.filter((s) => reviewOfStep(request, s) === "pending"),
  ];
}

// What a reviewer decided on an identity check's session, in the same order.
export function decidedParts(request: ProofingRequest): ReviewPart[] {
  if (request.flowKind !== "identity") return [];
  const identityDecided =
    request.identityReviewedAt !== undefined &&
    request.status !== "needs_review";
  return [
    ...(identityDecided ? (["identity"] as const) : []),
    ...STEP_REVIEW_ORDER.filter((s) => {
      const state = reviewOfStep(request, s);
      return state !== undefined && state !== "pending";
    }),
  ];
}

// A session's review as steps: what a reviewer decided, then what waits, and
// the index of the one the page shows (past the end once nothing waits).
export function reviewSteps(request: ProofingRequest): {
  parts: ReviewPart[];
  current: number;
} {
  const decided = decidedParts(request);
  return {
    parts: [...decided, ...waitingParts(request)],
    current: decided.length,
  };
}

// Whether a session's review is over: something was decided and nothing waits.
export function isClosedSession(request: ProofingRequest): boolean {
  return waitingParts(request).length === 0 && decidedParts(request).length > 0;
}

// The label of each part, as the Reviews page names it.
export const REVIEW_PART_KEYS = {
  identity: "identityProofing.reviews.identityCheck",
  employment: "identityProofing.reviews.employmentCheck",
  diplomas: "identityProofing.reviews.diplomasCheck",
  address: "identityProofing.reviews.addressCheck",
} as const satisfies Record<ReviewPart, string>;

// The part the review goes on with once decided was decided, if any.
export function nextPart(
  request: ProofingRequest,
  decided: ReviewPart,
): ReviewPart | undefined {
  return waitingParts(request).find((part) => part !== decided);
}

// Whether the request waits for a decision on its self-declared address
// alone: the check itself is decided.
export function isAddressReview(request: ProofingRequest): boolean {
  return stepReviewOf(request) === "address";
}

// Where the step's review a request is reviewed for stands.
export function stepReviewState(
  request: ProofingRequest,
): AddressReviewState | undefined {
  const step = stepReviewOf(request);
  return step === undefined ? undefined : reviewOfStep(request, step);
}

// Whether the check itself waits for a decision. A purged one has no person
// left to decide on.
function isInReview(request: ProofingRequest): boolean {
  return request.status === "needs_review" && request.purgedAt === undefined;
}

// Whether the request waits for a decision: in review, or one of its steps is.
function isWaiting(request: ProofingRequest): boolean {
  return (
    isInReview(request) ||
    (STEP_REVIEW_ORDER.some((s) => reviewOfStep(request, s) === "pending") &&
      request.purgedAt === undefined)
  );
}

// When it went to review: the person was proven, or the check ended its steps.
export function waitingSince(request: ProofingRequest): string {
  return request.completedAt ?? request.createdAt;
}

// When a data request was asked, as its page says: while it waits, when it
// reached review, the moment its month to answer runs from (answerBy). A
// decision overwrites that moment, so a closed one says when it was made.
export function askedAt(request: ProofingRequest): string {
  return isWaiting(request) ? waitingSince(request) : request.createdAt;
}

function sinceMillis(request: ProofingRequest): number {
  return Date.parse(waitingSince(request));
}

// What waits, the longest first.
export function waitingOldestFirst(
  requests: readonly ProofingRequest[],
): ProofingRequest[] {
  return requests
    .filter(isWaiting)
    .sort((a, b) => sinceMillis(a) - sinceMillis(b));
}

interface ReviewCounts {
  all: number;
  checks: number;
  steps: number;
  data: number;
}

// The tabs' counts: every session once, those whose identity waits, those
// with a step waiting (a session with both is in each), and data requests.
export function reviewCounts(waiting: ReviewItemCounts): ReviewCounts {
  return {
    all: waiting.sessions,
    checks: waiting.counts.identity,
    steps: waiting.stepSessions,
    data: waiting.counts.data_request,
  };
}

// How many items wait, of every kind.
export function waitingCount(waiting: ReviewItemCounts): number {
  return reviewCounts(waiting).all;
}

// The requests a tab lists; Closed has its own list, so no waiting ones.
export function waitingOfTab(
  tab: ReviewTab,
  waiting: readonly ProofingRequest[],
): ProofingRequest[] {
  switch (tab) {
    case "all":
      return [...waiting];
    case "checks":
      return waiting.filter((r) => waitingParts(r).includes("identity"));
    case "steps":
      return waiting.filter((r) =>
        waitingParts(r).some((part) => part !== "identity"),
      );
    case "data":
      return waiting.filter((r) => isDataRequest(r.flowKind));
    case "closed":
      return [];
  }
}

// The key, under a step's review texts, of what became of its decided review.
export const STEP_DECIDED_KEYS = {
  confirmed: "confirmed",
  rejected: "rejected",
  lapsed: "lapsed",
} as const;

// Whether a reviewer confirmed or rejected the step the request is reviewed
// for (its address, its Verzekeringsbericht), or nobody did in time.
export function isDecidedStep(request: ProofingRequest): boolean {
  const state = stepReviewState(request);
  return state !== undefined && state !== "pending";
}

// When a closed request closed: its last part was decided or lapsed, or it
// ended.
export function closedAt(request: ProofingRequest): string {
  const decided = decidedParts(request)
    .map((part) =>
      part === "identity"
        ? request.identityReviewedAt
        : stepReviewedAt(request, part),
    )
    .filter((when): when is string => when !== undefined)
    .sort((a, b) => Date.parse(b) - Date.parse(a));
  return decided[0] ?? request.completedAt ?? request.createdAt;
}

// What was closed, the latest first: the sessions whose review is over (its
// identity, its steps, each decided), and the data requests that ended,
// whoever ended them: a reviewer, or no one (the engine rejected the person,
// the review lapsed, the org paused, the law keeps the data). A data request
// carries no mark of which, so the page claims no decision and shows each
// one's error code.
export function closedRequests(
  requests: readonly ProofingRequest[],
): ProofingRequest[] {
  return requests
    .filter(
      (r) =>
        isClosedSession(r) ||
        (isDataRequest(r.flowKind) &&
          (r.status === "approved" || r.status === "rejected")),
    )
    .sort((a, b) => Date.parse(closedAt(b)) - Date.parse(closedAt(a)));
}

// Until when a data request in review can be answered: its review lapses then
// (REVIEW_LAPSED, purge_at), a calendar month after it went there (askedAt).
// A step review lapses at its own due time. Absent for an identity check, or
// once decided.
export function answerBy(request: ProofingRequest): string | undefined {
  if (isDataRequest(request.flowKind)) {
    return isWaiting(request) ? request.purgeAt : undefined;
  }
  return stepReviewOf(request) === undefined
    ? undefined
    : request.stepReviewDueAt;
}

// What a reviewer may find wrong with a check, and the error code the
// rejection carries: the reviewer's own codes (reviewerRejectCodes in
// backend/internal/proofing/review.go), never one the wallet sets for another
// reason, which a later data request would skip or the person misread.
// "other" sends none: the service then uses MANUAL_REVIEW_REJECTED.
export const REJECT_REASONS = [
  { key: "someoneElse", errorCode: "REVIEW_NOT_HOLDER" },
  { key: "altered", errorCode: "REVIEW_ALTERED" },
  { key: "notAsked", errorCode: "EVIDENCE_NOT_AS_REQUESTED" },
  { key: "other", errorCode: undefined },
] as const;
export type RejectReasonKey = (typeof REJECT_REASONS)[number]["key"];
export const DEFAULT_REJECT_REASON: RejectReasonKey = "someoneElse";

// Why a kept Verzekeringsbericht went to review
// (proofing.ReviewNoCurrentEmployment, ReviewCurrentBenefit,
// ReviewCurrentOtherIncome): it lists no current job, or a current UWV
// benefit or other income beside one.
export const WALLET_REVIEW_REASONS = [
  "no_current_employment",
  "current_benefit",
  "current_other_income",
] as const;
export type WalletReviewReason = (typeof WALLET_REVIEW_REASONS)[number];

export function walletReviewReason(
  request: Pick<ProofingRequest, "reviewReason">,
): WalletReviewReason | undefined {
  return WALLET_REVIEW_REASONS.find(
    (reason) => reason === request.reviewReason,
  );
}

// Every reason an address waits: it differs from the registered address (BRP),
// or no register confirms it, then its flow reviewing every address.
export function addressReviewWhys(
  request: Pick<ProofingRequest, "address"> &
    Partial<Pick<ProofingRequest, "addressMode">>,
): ("addressMismatch" | "address" | "addressAlways")[] {
  const verification = request.address?.verification;
  if (verification === "registered") return ["addressAlways"];
  const why =
    verification === "registered_mismatch" ? "addressMismatch" : "address";
  return request.addressMode === "always_review"
    ? [why, "addressAlways"]
    : [why];
}

// Every reason diplomas wait: a seal that could not be checked at upload, then
// their flow reviewing them all.
export function diplomasReviewWhys(
  request: Pick<ProofingRequest, "uncheckedDiplomas" | "sealChecks"> &
    Partial<Pick<ProofingRequest, "diplomaMode">>,
): ("sealUnchecked" | "diplomasAlways")[] {
  if (!sealWasUnchecked(request, "diplomas")) return ["diplomasAlways"];
  return request.diplomaMode === "always_review"
    ? ["sealUnchecked", "diplomasAlways"]
    : ["sealUnchecked"];
}

function sealWasUnchecked(
  request: Pick<
    ProofingRequest,
    "uncheckedDiplomas" | "uncheckedEmployment" | "sealChecks"
  >,
  kind: "diplomas" | "employment",
): boolean {
  return (
    uncheckedSeals(request, kind) > 0 || sealChecksOf(request, kind).length > 0
  );
}

// How many of a step's files wait for a reviewer to check their seal again:
// it could not be checked at upload, and the step cannot be confirmed before.
export function uncheckedSeals(
  request: Pick<ProofingRequest, "uncheckedDiplomas" | "uncheckedEmployment">,
  kind: "diplomas" | "employment",
): number {
  if (kind === "diplomas") return request.uncheckedDiplomas ?? 0;
  return request.uncheckedEmployment === true ? 1 : 0;
}

export type SealCheckFile = NonNullable<ProofingRequest["sealChecks"]>[number];

export { SEAL_REFUSAL_KEYS } from "./identity-proofing";

// The files of a step that went to a reviewer as their seal could not be
// checked at upload, oldest first.
export function sealChecksOf(
  request: Pick<ProofingRequest, "sealChecks">,
  kind: "diplomas" | "employment",
): SealCheckFile[] {
  return (request.sealChecks ?? []).filter((c) => c.kind === kind);
}

// Where one such file stands: its seal still waits, it was kept, refused,
// or its step's review closed before anyone checked it.
export function sealCheckState(
  outcome: string,
): "waiting" | "kept" | "refused" | "notChecked" {
  switch (outcome) {
    case "":
      return "waiting";
    case "kept":
      return "kept";
    case "not_checked":
      return "notChecked";
    default:
      return "refused";
  }
}

export type EmploymentReviewWhy =
  WalletReviewReason | "sealUnchecked" | "employmentAlways";

// Every reason a Verzekeringsbericht waits: a seal that could not be checked at
// upload, what it lists, then its flow reviewing every statement.
export function employmentReviewWhys(
  request: Pick<
    ProofingRequest,
    | "reviewReason"
    | "employmentMode"
    | "employment"
    | "uncheckedEmployment"
    | "sealChecks"
  >,
): EmploymentReviewWhy[] {
  const { employment } = request;
  const lists = (kind: string): boolean =>
    employment?.relations.some((r) => r.kind === kind) ?? false;
  const listed: Record<WalletReviewReason, boolean> = {
    no_current_employment: employment?.employed === false,
    current_benefit: lists(EMPLOYMENT_KIND.benefit),
    current_other_income: lists(EMPLOYMENT_KIND.otherIncome),
  };
  const told = walletReviewReason(request);
  const whys: EmploymentReviewWhy[] = WALLET_REVIEW_REASONS.filter(
    (reason) => reason === told || listed[reason],
  );
  if (sealWasUnchecked(request, "employment")) whys.unshift("sealUnchecked");
  if (request.employmentMode === "always_review") whys.push("employmentAlways");
  return whys.length > 0 ? whys : ["no_current_employment"];
}

// Why an identity check waits, by the engine's codes.
export const CHECK_REVIEW_CODES = [
  "document_doubtful",
  "document_unchecked",
  "document_fields_invalid",
  "document_zones_mismatch",
  "document_holder_unread",
  "personal_data_mismatch",
  "flow_always_review",
] as const;
type CheckReviewCode = (typeof CHECK_REVIEW_CODES)[number];

export type CheckReviewReason = NonNullable<
  ProofingRequest["checkReviewReasons"]
>[number] & { code: CheckReviewCode };

function isKnownReason(
  reason: NonNullable<ProofingRequest["checkReviewReasons"]>[number],
): reason is CheckReviewReason {
  return (CHECK_REVIEW_CODES as readonly string[]).includes(reason.code);
}

// Every reason an identity check waits, the check's doubts before its flow's
// rule; none when none is known.
export function checkReviewReasons(
  request: Pick<ProofingRequest, "flowAlwaysReview" | "checkReviewReasons">,
): CheckReviewReason[] {
  const reasons = request.checkReviewReasons?.filter(isKnownReason) ?? [];
  const told = reasons.some((reason) => reason.code === "flow_always_review");
  return request.flowAlwaysReview === true && !told
    ? [...reasons, { code: "flow_always_review" }]
    : reasons;
}

// What approving takes as field's value where the document photo is its only
// source; undefined where the chip or the Yivi app gave it, or nothing is
// released.
export function valueOnceApproved(
  field: string,
  result: Pick<ProofingResult, "identity" | "readOffPhoto"> & {
    evidence: Pick<Evidence, "type" | "expiryDate">[];
  },
  t: TFunction,
): string | undefined {
  if (result.readOffPhoto !== true) return undefined;
  const evidence = result.evidence.at(0);
  const { identity } = result;
  switch (field) {
    case "surname":
      return identity?.familyName || undefined;
    case "given_names":
      return identity?.givenName || undefined;
    case "surname_and_given_names":
      return (
        [identity?.givenName, identity?.familyName].filter(Boolean).join(" ") ||
        undefined
      );
    case "nationality_code":
      return identity?.nationality || undefined;
    case "date_of_expiry":
      return evidence?.expiryDate || undefined;
    case "date_of_birth": {
      const age = ageOverFact(identity, t);
      // The registered data answers the age, not the photo.
      if (age && evidence?.type === "yivi_disclosure") return undefined;
      return age
        ? `${age.label}: ${age.value}`
        : identity?.birthDate || undefined;
    }
    default:
      return undefined;
  }
}

// The score from which ID Scan finds a document authentic
// (idscan.scoreAuthentic).
const SCAN_SCORE_AUTHENTIC = 0.9;

function percent(value: number, locale: string): string {
  return new Intl.NumberFormat(locale, {
    style: "percent",
    maximumFractionDigits: 1,
  }).format(value);
}

// A reason in words, with the score, fields and comparison it is about.
export function checkReviewText(
  reason: CheckReviewReason,
  locale: string,
  t: TFunction,
): string {
  const fields = new Intl.ListFormat(locale, { type: "conjunction" }).format(
    (reason.fields ?? []).map((field) => zoneFieldName(field, t)),
  );
  switch (reason.code) {
    case "document_doubtful":
      return reason.score === undefined
        ? t("identityProofing.reviews.why.document_unchecked")
        : t("identityProofing.reviews.why.document_doubtful", {
            score: percent(reason.score, locale),
            needed: percent(SCAN_SCORE_AUTHENTIC, locale),
          });
    case "document_fields_invalid":
      return t("identityProofing.reviews.why.document_fields_invalid", {
        fields,
      });
    case "document_zones_mismatch":
      return fields === ""
        ? t("identityProofing.reviews.why.zonesDiffer")
        : t("identityProofing.reviews.why.document_zones_mismatch", { fields });
    case "document_holder_unread":
      return reason.comparedWith === "personal_data"
        ? t("identityProofing.reviews.why.unreadRegistered", { fields })
        : t("identityProofing.reviews.why.unreadShared", { fields });
    case "personal_data_mismatch":
    case "document_unchecked":
      return t(`identityProofing.reviews.why.${reason.code}`);
    case "flow_always_review":
      return t("identityProofing.reviews.why.alwaysReview");
  }
}

type ZoneReading = NonNullable<ProofingResult["zoneDiffs"]>[number];

// What the scan read of each field its reasons name, once each; read is
// undefined for one whose values the wallet does not get, such as the BSN.
export function reviewReadings(
  reasons: CheckReviewReason[],
  diffs: ProofingResult["zoneDiffs"] = [],
): { field: string; read: ZoneReading | undefined }[] {
  return namedFields(reasons, false).map((field) => ({
    field,
    read: diffs.find((diff) => diff.field === field),
  }));
}

// How the MRZ's reading of a value relates to the printed one, case, accents
// and punctuation aside, and the words the shorter of the two misses.
export function compareReadings(
  mrz: string,
  printed: string,
): {
  relation: "same" | "mrzShorter" | "printedShorter" | "different";
  missing: string;
} {
  const [a, b] = [plainText(mrz), plainText(printed)];
  if (a === "" || b === "") return { relation: "different", missing: "" };
  if (a === b) return { relation: "same", missing: "" };
  if (b.includes(a)) {
    return { relation: "mrzShorter", missing: wordsMissing(printed, mrz) };
  }
  if (a.includes(b)) {
    return { relation: "printedShorter", missing: wordsMissing(mrz, printed) };
  }
  return { relation: "different", missing: "" };
}

function plainText(value: string): string {
  return value
    .normalize("NFD")
    .toUpperCase()
    .replaceAll(/[^\p{L}\p{N}]/gu, "");
}

// The words of longer that shorter does not have, or has only a part of.
function wordsMissing(longer: string, shorter: string): string {
  const known = plainText(shorter);
  return longer
    .split(/[\s,<]+/)
    .filter((word) => !known.includes(plainText(word)))
    .join(" ");
}

type HolderReading = NonNullable<ProofingResult["holderDiffs"]>[number];

// The document's and the shared value of each field its reasons hold against
// the BRP or the Yivi app; read is undefined for one the wallet does not get.
export function reviewComparisons(
  reasons: CheckReviewReason[],
  diffs: ProofingResult["holderDiffs"] = [],
): { field: string; read: HolderReading | undefined }[] {
  return namedFields(reasons, true).map((field) => ({
    field,
    read: diffs.find((diff) => diff.field === field),
  }));
}

// The fields reasons name, once each: those held against shared data, or
// those read on the document alone.
function namedFields(reasons: CheckReviewReason[], shared: boolean): string[] {
  const fields = reasons
    .filter((reason) => (reason.comparedWith !== undefined) === shared)
    .flatMap((reason) => reason.fields ?? []);
  return [...new Set(fields)];
}

// Why the reader may not decide an identity check: they sent it, or it is
// about them. Another reviewer decides it (the backend's ownReview, 403
// own_review), unless the backend lets the reader (reviewsOwn: a platform
// admin on a dev stack). A data request is the person's own ask: whoever sent
// its link may decide it.
export type OwnReview = "sent" | "subject";

export function ownReview(
  request: Pick<
    ProofingRequest,
    "flowKind" | "requestedById" | "subjectUserId"
  >,
  reader: Pick<Me, "id" | "reviewsOwn"> | null | undefined,
): OwnReview | undefined {
  if (reader == null || reader.reviewsOwn || isDataRequest(request.flowKind)) {
    return undefined;
  }
  if (request.requestedById === reader.id) return "sent";
  if (request.subjectUserId === reader.id) return "subject";
  return undefined;
}

export interface CheckDecisionDraft {
  choice: ProofingReviewInput["decision"] | undefined;
  rejectReason: RejectReasonKey;
  reason: string;
}

type ReasonProblem = "reason" | "reasonTooLong";
type CheckDecisionProblem = "choice" | ReasonProblem;

// What keeps a decision's reason from being sent: none, or too long.
export function reasonProblem(reason: string): ReasonProblem | undefined {
  const trimmed = reason.trim();
  if (trimmed === "") return "reason";
  if ([...trimmed].length > REVIEW_REASON_MAX_CHARS) return "reasonTooLong";
  return undefined;
}

// What keeps a decision from being sent yet, in the order the form shows it.
export function checkDecisionProblems(
  draft: CheckDecisionDraft,
): CheckDecisionProblem[] {
  const problems: CheckDecisionProblem[] = [];
  if (draft.choice === undefined) problems.push("choice");
  const reason = reasonProblem(draft.reason);
  if (reason !== undefined) problems.push(reason);
  return problems;
}

// The body of a decision with no problems: a rejection names why, an
// approval has no code.
export function checkDecisionInput(
  draft: CheckDecisionDraft & { choice: ProofingReviewInput["decision"] },
): ProofingReviewInput {
  const input: ProofingReviewInput = {
    decision: draft.choice,
    reason: draft.reason.trim(),
  };
  if (draft.choice !== "reject") return input;

  const code = REJECT_REASONS.find(
    (reason) => reason.key === draft.rejectReason,
  )?.errorCode;
  if (code !== undefined) input.errorCode = code;
  return input;
}

// The result of one automatic check, as the review page lists it.
type AutomaticOutcome = "passed" | "doubtful" | "failed" | "notPerformed";

export interface AutomaticCheck {
  key:
    | "documentGenuine"
    | "documentFields"
    | "documentZones"
    | "chipGenuine"
    | "chipNotCopy"
    | "livePerson"
    | "faceMatch";
  outcome: AutomaticOutcome | undefined;
  // The face match's score, 0 to 1.
  score?: number;
}

type Evidence = ProofingResult["evidence"][number];

// The service's words for a check's outcome; one it does not know has no
// outcome here and is left out rather than guessed. Null is a check the flow
// asked for and did not get.
function automaticOutcome(
  value: string | null | undefined,
): AutomaticOutcome | undefined {
  if (value === null) return "notPerformed";
  switch (value) {
    case "valid":
    case "passed":
      return "passed";
    case "invalid":
    case "failed":
      return "failed";
    case "not_performed":
      return "notPerformed";
    default:
      return undefined;
  }
}

// The document scan's checks; none for a flow without one.
function documentChecks(check: Evidence["documentCheck"]): AutomaticCheck[] {
  if (check === undefined) return [];
  if (check === null) {
    return [{ key: "documentGenuine", outcome: "notPerformed" }];
  }
  const verdicts: Partial<Record<string, AutomaticOutcome>> = {
    authentic: "passed",
    doubtful: "doubtful",
    fake: "failed",
  };
  return [
    {
      key: "documentGenuine",
      outcome: verdicts[check.verdict] ?? "notPerformed",
    },
    { key: "documentFields", outcome: automaticOutcome(check.fields) },
    { key: "documentZones", outcome: automaticOutcome(check.zones) },
  ];
}

// Whether the face matched; undefined for a flow that checks no face.
function matchOutcome(evidence: Evidence): AutomaticOutcome | undefined {
  const { faceMatch, faceMatched } = evidence;
  if (faceMatched == null) {
    return faceMatched === null || faceMatch === null
      ? "notPerformed"
      : undefined;
  }
  return faceMatched ? "passed" : "failed";
}

// The checks the engine ran on the document and the face, those it reported.
// The face match carries its score where the flow asks for it, else its
// outcome.
export function automaticChecks(
  evidence: Evidence | undefined,
): AutomaticCheck[] {
  if (!evidence) return [];
  const reported: AutomaticCheck[] = [
    ...documentChecks(evidence.documentCheck),
    { key: "chipGenuine", outcome: automaticOutcome(evidence.passiveAuth) },
    { key: "chipNotCopy", outcome: automaticOutcome(evidence.activeAuth) },
    { key: "livePerson", outcome: automaticOutcome(evidence.liveness) },
  ];
  const checks = reported.filter((check) => check.outcome !== undefined);

  if (evidence.faceMatch == null) {
    const outcome = matchOutcome(evidence);
    if (outcome !== undefined) checks.push({ key: "faceMatch", outcome });
  } else {
    checks.push({
      key: "faceMatch",
      outcome: undefined,
      score: evidence.faceMatch,
    });
  }
  return checks;
}

// How a person was proven, beyond the document: the chip read, and a live
// face match.
type ProvenWithPart = "chip" | "faceMatch";

export function provenWithParts(
  evidence: Evidence | undefined,
): ProvenWithPart[] {
  if (!evidence) return [];
  const parts: ProvenWithPart[] = [];
  // Null is a part the flow asked for and did not get.
  if (evidence.passiveAuth != null) parts.push("chip");
  if (evidence.faceMatch != null || evidence.faceMatched != null) {
    parts.push("faceMatch");
  }
  return parts;
}

// The document a result was proven with, as "Passport, Netherlands"; a result
// without one says so, and one the wallet cannot name shows its raw code.
export function evidenceDocumentLabel(
  evidence: ProofingResult["evidence"][number] | undefined,
  locale: string,
  t: TFunction,
): string | undefined {
  if (evidence === undefined) return undefined;
  if (evidence.type === "reference_photo") {
    return t("identityProofing.sessions.identity.noDocument");
  }

  const kind = evidence.documentType
    ? documentKindOf(evidence.documentType)
    : undefined;
  const label = [
    kind
      ? t(`identityProofingFlows.editor.documents.${kind}`)
      : evidence.documentType,
    evidence.issuingState
      ? issuingCountryName(evidence.issuingState, locale, t)
      : undefined,
  ]
    .filter(Boolean)
    .join(", ");

  return label === "" ? undefined : label;
}
