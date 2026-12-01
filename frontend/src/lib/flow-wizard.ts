import type {
  AddressMode,
  DiplomaMode,
  EmploymentMode,
  ProofingFlowCheck,
} from "../api/identity-proofing";
import {
  AGE_OVER_CHOICES,
  FACE_PROVIDERS,
  FACE_PROVIDER_ID_SCAN,
  emptyFlowDraft,
  faceMatchFloor,
  flowDraftError,
  identityRequired,
  missingReasonLocales,
  scansFace,
  stepAsked,
} from "./identity-proofing";
import type {
  AssuranceLevel,
  FlowDraftError,
  Inherit,
  ProofingFlowDraft,
  StepReason,
} from "./identity-proofing";

// The new flow wizard asks what the organisation needs to know and how strong
// the check must be; the steps, apps and checks follow from that. It builds the
// same ProofingFlowDraft the service's editor saves, so saving is unchanged.

export const WIZARD_STEPS = [
  "start",
  "level",
  "needs",
  "explain",
  "review",
] as const;
export type WizardStep = (typeof WIZARD_STEPS)[number];

// The parts of the review that open in place instead of as a step.
export const REVIEW_SECTIONS = [
  "how",
  "documents",
  "privacy",
  "sending",
] as const;
export type ReviewSection = (typeof REVIEW_SECTIONS)[number];

export const NEEDS = [
  "age",
  "details",
  "holder",
  "bsn",
  "address",
  "diploma",
  "employment",
  "chipChecks",
  "faceScores",
  "chipPhoto",
  "selfie",
  "docImages",
] as const;
export type Need = (typeof NEEDS)[number];

// The first need of each group the Needs step heads.
export const NEED_GROUP_STARTS: Partial<Record<Need, "person" | "records">> = {
  age: "person",
  chipChecks: "records",
};

// The requested item each need releases; holder releases only the outcome.
const NEED_ATTRIBUTES: Partial<Record<Need, string>> = {
  age: "age_over",
  details: "dg1",
  bsn: "dg11",
  chipChecks: "chip_checks",
  faceScores: "biometrics",
  chipPhoto: "dg2",
  selfie: "selfie",
  docImages: "document_image",
};

const NEED_STEPS: Partial<Record<Need, StepReason>> = {
  address: "address",
  diploma: "diplomas",
  employment: "employment",
};

// Where a need's reason is kept in attributeReasons; none for holder.
export function needReasonKey(need: Need): string | undefined {
  return NEED_ATTRIBUTES[need] ?? NEED_STEPS[need];
}

// Whether a need's reason must be given in each offered language: the
// requested items' are, the steps' are optional.
export function needReasonRequired(need: Need): boolean {
  return NEED_ATTRIBUTES[need] !== undefined;
}

// Needs only the chip read gives.
const CHIP_NEEDS: readonly Need[] = ["bsn", "chipChecks", "chipPhoto"];

export const DOC_FORKS = ["chip", "photo", "both", "none"] as const;
// How the person shows their document; none compares a selfie with a photo
// the sender sends.
export type DocFork = (typeof DOC_FORKS)[number];
export type FaceWhere = "app" | "browser";

export const FLOW_TEMPLATES = [
  "age",
  "kyc",
  "employee",
  "address",
  "browser",
  "empty",
] as const;
export type FlowTemplate = (typeof FLOW_TEMPLATES)[number];

export interface WizardChoices {
  needs: ReadonlySet<Need>;
  level: Inherit<AssuranceLevel>;
  docFork: DocFork;
  faceWhere: FaceWhere;
  yivi: boolean;
  idem: boolean;
  extraFace: boolean;
  chipAuth: boolean;
  reviewAddress: boolean;
  reviewDiploma: boolean;
  reviewEmployment: boolean;
  // A stored flow that photographs the document and matches an app selfie
  // against a photo the sender sends. The wizard keeps it; it offers it to no
  // new flow.
  photoReference: boolean;
}

export interface WizardState {
  // The example picked on Start; null when editing.
  template: FlowTemplate | null;
  choices: WizardChoices;
  // Everything the choices do not set: name, reasons, age, documents,
  // countries, privacy, lifetime, threshold and the identity review.
  draft: ProofingFlowDraft;
}

const BASE_CHOICES: WizardChoices = {
  needs: new Set(),
  level: "",
  docFork: "chip",
  faceWhere: "app",
  yivi: true,
  idem: true,
  extraFace: false,
  chipAuth: false,
  reviewAddress: false,
  reviewDiploma: false,
  reviewEmployment: false,
  photoReference: false,
};

const TEMPLATE_CHOICES: Record<FlowTemplate, Partial<WizardChoices>> = {
  age: { level: "low", needs: new Set(["age"]) },
  kyc: { level: "substantial", needs: new Set(["details", "holder"]) },
  employee: {
    level: "substantial",
    needs: new Set(["details", "holder", "diploma", "employment"]),
  },
  address: { level: "low", needs: new Set(["details", "address"]) },
  browser: {
    needs: new Set(["details", "holder"]),
    docFork: "photo",
    faceWhere: "browser",
    yivi: false,
  },
  empty: {},
};

export const DEFAULT_TEMPLATE: FlowTemplate = "kyc";

export function templateChoices(template: FlowTemplate): WizardChoices {
  return { ...BASE_CHOICES, ...TEMPLATE_CHOICES[template] };
}

// A new flow from an example. A face check in a new flow also checks the
// person is live.
export function newWizardState(
  template: FlowTemplate = DEFAULT_TEMPLATE,
): WizardState {
  return {
    template,
    choices: templateChoices(template),
    draft: { ...emptyFlowDraft(), liveness: true },
  };
}

// state with another example picked: the typed name and reasons stay.
export function withTemplate(
  state: WizardState,
  template: FlowTemplate,
): WizardState {
  return { ...state, template, choices: templateChoices(template) };
}

export interface FlowModes {
  address: AddressMode;
  diplomas: DiplomaMode;
  employment: EmploymentMode;
}

// The wizard for a stored flow: what it needs, read back from its steps and
// the items it releases.
export function wizardStateFromDraft(
  draft: ProofingFlowDraft,
  modes: FlowModes,
): WizardState {
  const needs = new Set<Need>(
    NEEDS.filter((need) => {
      const attribute = NEED_ATTRIBUTES[need];
      return (
        attribute !== undefined && draft.requestedAttributes.has(attribute)
      );
    }),
  );
  if (stepAsked(modes.address)) needs.add("address");
  if (stepAsked(modes.diplomas)) needs.add("diploma");
  if (stepAsked(modes.employment)) needs.add("employment");
  const hasDocument = draft.documentAndChip || draft.documentPhoto;
  if (draft.faceVerification && hasDocument) needs.add("holder");
  let docFork: DocFork = "none";
  if (draft.documentAndChip) {
    docFork = draft.documentPhoto ? "both" : "chip";
  } else if (draft.documentPhoto) {
    docFork = "photo";
  }
  return {
    template: null,
    draft,
    choices: {
      needs,
      level: draft.assuranceLevel,
      docFork,
      faceWhere: scansFace(draft) ? "browser" : "app",
      yivi: draft.yiviApp,
      idem: draft.idemApp,
      extraFace: false,
      chipAuth: draft.chipAuthentication,
      reviewAddress: modes.address === "always_review",
      reviewDiploma: modes.diplomas === "always_review",
      reviewEmployment: modes.employment === "always_review",
      photoReference:
        draft.documentPhoto &&
        !draft.documentAndChip &&
        draft.faceVerification &&
        !scansFace(draft),
    },
  };
}

// Why the chip is read: the level, a chip-only item, or the sender's choice.
export type ChipReason = "level" | "items" | "chosen";
// Why the Yivi app cannot run the flow.
// appStep: the Yivi app does its own chip and face checks but shares no proof
// of them, so a Yivi session is approved without checks the flow asks for.
export type YiviBlock = "level" | "reference" | "age" | "appStep";
// Why the Idem app cannot run the flow.
export type IdemBlock = "noStep" | "personalData";

export interface ResolvedFlow {
  // The needs as the flow takes them: diplomas and statements are matched on
  // the name and date of birth, which an age check withholds.
  needs: ReadonlySet<Need>;
  uploads: boolean;
  chipForced: boolean;
  photoForced: boolean;
  docDataNeeded: boolean;
  chipReason: ChipReason;
  docFork: DocFork;
  chip: boolean;
  photo: boolean;
  refOnly: boolean;
  // The face is matched against a photo the sender sends: no document is read
  // (refOnly), or only photographed with the selfie in the app.
  reference: boolean;
  faceNeeded: boolean;
  face: boolean;
  faceWhere: FaceWhere;
  chipAuth: boolean;
  yiviBlock: YiviBlock | null;
  idemBlock: IdemBlock | null;
  yivi: boolean;
  idem: boolean;
  // A step only an app runs: the chip read, or the selfie in the app.
  nativeStep: boolean;
  browserOnly: boolean;
  // A step only an app runs, and neither app can run this flow.
  noApp: boolean;
  personalData: boolean;
}

function firstBlock<T>(blocks: readonly (readonly [boolean, T])[]): T | null {
  return blocks.find(([blocked]) => blocked)?.[1] ?? null;
}

// The document fork after what the needs and the level force.
function forcedDocFork(
  chosen: DocFork,
  chipForced: boolean,
  photoForced: boolean,
  docDataNeeded: boolean,
): DocFork {
  let docFork = chosen;
  if (docFork === "none" && (chipForced || photoForced || docDataNeeded)) {
    docFork = !chipForced && photoForced ? "photo" : "chip";
  }
  if (chipForced && docFork === "photo") docFork = "chip";
  if (photoForced && docFork === "chip") docFork = "both";
  return docFork;
}

const FACE_NEEDS: readonly Need[] = ["holder", "faceScores", "selfie"];

// Where the selfie is taken: in the browser without the chip (in the app only
// for a stored flow that matches it against the sender's photo), or when chosen
// next to the document photo; in the app otherwise, and always when movable is
// false (Substantial, or no document at all).
function selfieWhere(
  movable: boolean,
  {
    chip,
    photo,
    chosen,
    photoReference,
  }: {
    chip: boolean;
    photo: boolean;
    chosen: FaceWhere;
    photoReference: boolean;
  },
): FaceWhere {
  if (!movable) return "app";
  if (!chip) return photoReference && chosen === "app" ? "app" : "browser";
  return photo && chosen === "browser" ? "browser" : "app";
}

// The apps the flow runs in: the chosen ones that can, and one that can when
// a step needs an app and none was chosen. Without such a step only the
// personal data needs the Yivi app; a chosen app adds nothing. The service's
// check (withCheck) has the last word.
function pickApps(
  choices: WizardChoices,
  nativeStep: boolean,
  personalData: boolean,
  yiviBlock: YiviBlock | null,
  idemBlock: IdemBlock | null,
): { yivi: boolean; idem: boolean } {
  if (!nativeStep) return { yivi: personalData, idem: false };
  const yivi = yiviBlock === null && choices.yivi;
  const idem = idemBlock === null && choices.idem;
  if (!nativeStep || yivi || idem) return { yivi, idem };
  if (idemBlock === null) return { yivi, idem: true };
  return { yivi: yiviBlock === null, idem };
}

export function resolveFlow(state: WizardState): ResolvedFlow {
  const { choices, draft } = state;
  const uploads =
    choices.needs.has("diploma") || choices.needs.has("employment");
  const needs = new Set(choices.needs);
  if (uploads) {
    needs.add("details");
    needs.delete("age");
  }
  const levelSet = choices.level !== "";
  const substantial = choices.level === "substantial";
  const chipItems = CHIP_NEEDS.some((need) => needs.has(need));
  const chipForced = levelSet || chipItems;
  const photoForced = needs.has("docImages");
  const docDataNeeded = needs.has("details") || needs.has("age");
  const docFork = forcedDocFork(
    choices.docFork,
    chipForced,
    photoForced,
    docDataNeeded,
  );
  const refOnly = docFork === "none";
  const chip = docFork === "chip" || docFork === "both";
  const photo = docFork === "photo" || docFork === "both";

  const faceNeeded =
    substantial || refOnly || FACE_NEEDS.some((need) => needs.has(need));
  const face = faceNeeded || choices.extraFace;
  const faceWhere = selfieWhere(face && !substantial && !refOnly, {
    chip,
    photo,
    chosen: choices.faceWhere,
    photoReference: choices.photoReference,
  });
  const reference = refOnly || (face && !chip && faceWhere === "app");

  const ageForYivi =
    !needs.has("age") || AGE_OVER_CHOICES.includes(Number(draft.ageOver));
  const yiviBlock = firstBlock<YiviBlock>([
    [substantial, "level"],
    [reference, "reference"],
    [!ageForYivi, "age"],
    [(face && faceWhere === "app") || chipItems, "appStep"],
  ]);
  const physical =
    draft.documentKinds.size > 0 || draft.otherDocumentTypes.length > 0;
  const personalData = draft.personalData && yiviBlock === null;
  const nativeStep = chip || (face && faceWhere === "app");
  const idemBlock = firstBlock<IdemBlock>([
    [!nativeStep, "noStep"],
    [personalData && !physical, "personalData"],
  ]);
  const { yivi, idem } = pickApps(
    choices,
    nativeStep,
    personalData,
    yiviBlock,
    idemBlock,
  );
  let chipReason: ChipReason = "chosen";
  if (levelSet) chipReason = "level";
  else if (chipItems) chipReason = "items";

  return {
    needs,
    uploads,
    chipForced,
    photoForced,
    docDataNeeded,
    chipReason,
    docFork,
    chip,
    photo,
    refOnly,
    reference,
    faceNeeded,
    face,
    faceWhere,
    chipAuth: chip && (substantial || choices.chipAuth),
    yiviBlock,
    idemBlock,
    yivi,
    idem,
    nativeStep,
    browserOnly: !nativeStep && !personalData,
    noApp: nativeStep && !yivi && !idem,
    personalData,
  };
}

// resolved with the service's answer on its apps (useProofingFlowCheckQuery):
// what saving would do wins over the wizard's own reading.
export function withCheck(
  resolved: ResolvedFlow,
  check: ProofingFlowCheck | undefined,
): ResolvedFlow {
  if (check === undefined) return resolved;
  return {
    ...resolved,
    browserOnly: check.browserOnly,
    yivi: check.yiviApp,
    idem: check.idemApp,
    noApp: !check.browserOnly && !check.yiviApp && !check.idemApp,
  };
}

// The draft the wizard saves.
export function wizardDraft(
  state: WizardState,
  resolved: ResolvedFlow = resolveFlow(state),
): ProofingFlowDraft {
  const { choices, draft } = state;
  const requestedAttributes = new Set(
    NEEDS.flatMap((need) => {
      const attribute = NEED_ATTRIBUTES[need];
      return attribute !== undefined && resolved.needs.has(need)
        ? [attribute]
        : [];
    }),
  );
  const threshold = draft.faceMatchThreshold;
  return {
    ...draft,
    documentAndChip: resolved.chip,
    documentPhoto: resolved.photo,
    faceVerification: resolved.face,
    faceProvider:
      resolved.faceWhere === "browser"
        ? FACE_PROVIDER_ID_SCAN
        : FACE_PROVIDERS[0],
    chipAuthentication: resolved.chipAuth,
    liveness:
      resolved.face && (draft.liveness || choices.level === "substantial"),
    idemApp: resolved.idem,
    yiviApp: resolved.yivi,
    personalData: resolved.personalData,
    requestedAttributes,
    assuranceLevel: choices.level,
    faceMatchThreshold:
      threshold === null
        ? null
        : Math.max(threshold, faceMatchFloor(choices.level)),
  };
}

function stepMode(on: boolean, review: boolean): AddressMode {
  if (!on) return "off";
  return review ? "always_review" : "required";
}

// The address, diploma and employment settings the wizard saves.
export function wizardModes(
  state: WizardState,
  resolved: ResolvedFlow = resolveFlow(state),
): FlowModes {
  const { choices } = state;
  return {
    address: stepMode(resolved.needs.has("address"), choices.reviewAddress),
    diplomas: stepMode(resolved.needs.has("diploma"), choices.reviewDiploma),
    employment: stepMode(
      resolved.needs.has("employment"),
      choices.reviewEmployment,
    ),
  };
}

// What keeps the wizard from saving, or null. locales are the languages the
// flow's hosted page offers.
export function wizardError(
  state: WizardState,
  locales: readonly string[],
): FlowDraftError | null {
  const resolved = resolveFlow(state);
  const modes = wizardModes(state, resolved);
  return flowDraftError(
    wizardDraft(state, resolved),
    identityRequired(modes.diplomas, modes.employment),
    locales,
  );
}

// Where an error is fixed: a step, or a section of the review.
export interface ErrorTarget {
  step: WizardStep;
  section?: ReviewSection;
}

const DOCUMENTS: ErrorTarget = { step: "review", section: "documents" };
const HOW: ErrorTarget = { step: "review", section: "how" };

const ERROR_TARGETS: Record<FlowDraftError, ErrorTarget> = {
  name: { step: "start" },
  steps: { step: "needs" },
  identity: { step: "needs" },
  assuranceLevel: { step: "level" },
  documentTypes: DOCUMENTS,
  issuingCountries: DOCUMENTS,
  faceMatchThreshold: HOW,
  ageOver: { step: "needs" },
  apps: HOW,
  appsNeeded: HOW,
  personalDataYivi: DOCUMENTS,
  personalDataDocument: DOCUMENTS,
  personalDataAge: DOCUMENTS,
  reasons: { step: "explain" },
};

// The name sits on the review when editing.
export function errorTarget(
  error: FlowDraftError,
  editing: boolean,
): ErrorTarget {
  return error === "name" && editing
    ? { step: "review" }
    : ERROR_TARGETS[error];
}

// Why the face check runs; the first reason that holds.
export type FaceReason = "level" | "reference" | "holder" | "results" | "added";

export function faceReason(resolved: ResolvedFlow, level: string): FaceReason {
  if (level === "substantial") return "level";
  if (resolved.refOnly) return "reference";
  if (resolved.needs.has("holder")) return "holder";
  if (resolved.needs.has("faceScores") || resolved.needs.has("selfie")) {
    return "results";
  }
  return "added";
}

// One step of the flow as the person takes it, with where its data goes.
export type JourneyStep =
  | { kind: "document"; viaIdem: boolean; yivi: boolean }
  | { kind: "photo" }
  | { kind: "face"; inApp: boolean }
  | { kind: "address" }
  | { kind: "upload"; document: "diploma" | "employment" };

export function flowJourney(resolved: ResolvedFlow): JourneyStep[] {
  const steps: JourneyStep[] = [];
  if (!resolved.refOnly && (resolved.chip || resolved.yivi)) {
    steps.push({
      kind: "document",
      viaIdem: resolved.chip && resolved.idem,
      yivi: resolved.yivi,
    });
  }
  if (resolved.photo) steps.push({ kind: "photo" });
  if (resolved.face) {
    steps.push({
      kind: "face",
      inApp: resolved.refOnly || resolved.faceWhere === "app",
    });
  }
  if (resolved.needs.has("address")) steps.push({ kind: "address" });
  if (resolved.needs.has("diploma")) {
    steps.push({ kind: "upload", document: "diploma" });
  }
  if (resolved.needs.has("employment")) {
    steps.push({ kind: "upload", document: "employment" });
  }
  return steps;
}

// How a flow can be sent: only through the API with the sender's photo, on
// screen or as a link when a step runs on the page, or also by e-mail.
export type Delivery = "api" | "page" | "any";

export function flowDelivery(resolved: ResolvedFlow): Delivery {
  if (resolved.reference) return "api";
  return resolved.photo || resolved.needs.has("address") || resolved.uploads
    ? "page"
    : "any";
}

// A value as JSON, with a set as its sorted members.
function comparable(value: unknown): string {
  return JSON.stringify(value, (_key, inner: unknown) =>
    inner instanceof Set
      ? [...(inner as Set<unknown>)]
          .map(String)
          .sort((a, b) => a.localeCompare(b))
      : inner,
  );
}

// Whether saving after would store something other than before.
export function wizardChanged(
  before: WizardState,
  after: WizardState,
): boolean {
  const saved = (state: WizardState): string => {
    const resolved = resolveFlow(state);
    const draft = wizardDraft(state, resolved);
    return comparable({
      draft: { ...draft, name: draft.name.trim() },
      modes: wizardModes(state, resolved),
    });
  };
  return saved(before) !== saved(after);
}

// The needs a reason must still be given for in one of locales.
export function needsMissingReason(
  draft: ProofingFlowDraft,
  resolved: ResolvedFlow,
  locales: readonly string[],
): Need[] {
  return NEEDS.filter((need) => {
    const reasonKey = needReasonKey(need);
    return (
      resolved.needs.has(need) &&
      reasonKey !== undefined &&
      needReasonRequired(need) &&
      missingReasonLocales(draft, reasonKey, locales).length > 0
    );
  });
}

// What a choice switched off or rules out, said once where it applies.
export type FlowNotice =
  | "substantialYivi"
  | "ageYivi"
  | "appStepYivi"
  | "ageNoSelfie"
  | "noMail";

export function flowNotices(
  state: WizardState,
  resolved: ResolvedFlow,
): FlowNotice[] {
  const notices: [boolean, FlowNotice][] = [
    [resolved.yiviBlock === "level" && state.choices.yivi, "substantialYivi"],
    [resolved.yiviBlock === "age" && state.choices.yivi, "ageYivi"],
    [
      resolved.yiviBlock === "appStep" && state.choices.yivi && !resolved.noApp,
      "appStepYivi",
    ],
    [resolved.needs.has("age") && !resolved.face, "ageNoSelfie"],
    [flowDelivery(resolved) === "page", "noMail"],
  ];
  return notices.filter(([shown]) => shown).map(([, notice]) => notice);
}

// What the flow checks, for its heading: built from the needs, as a saved
// flow has no example.
export type FlowCheck =
  | "identity"
  | "age"
  | "selfie"
  | "address"
  | "diploma"
  | "employment";

export function flowChecks(resolved: ResolvedFlow): FlowCheck[] {
  const { needs } = resolved;
  const checks: [boolean, FlowCheck][] = [
    [needs.has("details"), "identity"],
    [!needs.has("details") && needs.has("age"), "age"],
    [needs.has("holder"), "selfie"],
    [needs.has("address"), "address"],
    [needs.has("diploma"), "diploma"],
    [needs.has("employment"), "employment"],
  ];
  return checks.filter(([shown]) => shown).map(([, check]) => check);
}

// The level an example picks, which the Strength step recommends.
export function templateLevel(
  template: FlowTemplate | null,
): Inherit<AssuranceLevel> | null {
  if (template === null || template === "empty") return null;
  return templateChoices(template).level;
}

export const ADDONS = [
  "photoToo",
  "chipAuth",
  "face",
  "review",
  "reviewAddress",
  "reviewDiploma",
  "reviewEmployment",
] as const;
export type Addon = (typeof ADDONS)[number];

// The add-ons that fit the choices, and whether each is on. One a need or the
// level already requires is not offered.
export function flowAddons(
  state: WizardState,
  resolved: ResolvedFlow = resolveFlow(state),
): { addon: Addon; on: boolean }[] {
  const { choices, draft } = state;
  const offered: [Addon, boolean, boolean][] = [
    [
      "photoToo",
      resolved.chipForced && !resolved.photoForced,
      resolved.docFork === "both",
    ],
    [
      "chipAuth",
      resolved.chip && choices.level !== "substantial",
      choices.chipAuth,
    ],
    ["face", !resolved.faceNeeded && !resolved.refOnly, choices.extraFace],
    ["review", true, draft.alwaysReview],
    ["reviewAddress", resolved.needs.has("address"), choices.reviewAddress],
    ["reviewDiploma", resolved.needs.has("diploma"), choices.reviewDiploma],
    [
      "reviewEmployment",
      resolved.needs.has("employment"),
      choices.reviewEmployment,
    ],
  ];
  return offered
    .filter(([, shown]) => shown)
    .map(([addon, , on]) => ({ addon, on }));
}

// The needs the person is asked to share, each with a reason.
export function explainedNeeds(resolved: ResolvedFlow): Need[] {
  return NEEDS.filter(
    (need) => resolved.needs.has(need) && needReasonKey(need) !== undefined,
  );
}
