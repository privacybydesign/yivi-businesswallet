import type {
  AddressMode,
  DiplomaMode,
  EmploymentMode,
  VogMode,
  FlowChosen,
  ProofingFlowCheck,
} from "../api/identity-proofing";
import {
  AGE_OVER_CHOICES,
  BSN_POLICY_ASKED,
  BSN_POLICY_OMIT,
  DOCUMENT_PROVIDERS,
  DOCUMENT_PROVIDER_REGULA,
  FACE_PROVIDERS,
  FACE_PROVIDER_ID_SCAN,
  emptyFlowDraft,
  faceMatchFloor,
  flowDraftError,
  flowSpecFromDraft,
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
  "needs",
  "how",
  "explain",
  "review",
] as const;
export type WizardStep = (typeof WIZARD_STEPS)[number];

export const NEEDS = [
  "age",
  "details",
  "holder",
  "bsn",
  "address",
  "diploma",
  "employment",
  "vog",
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
  vog: "vog",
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

// Needs only the chip read gives; the BSN is also read off a document photo.
const CHIP_NEEDS: readonly Need[] = ["chipChecks", "chipPhoto"];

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
  // null: nobody chose, so the needs and the level decide.
  docFork: DocFork | null;
  faceWhere: FaceWhere | null;
  yivi: boolean;
  idem: boolean;
  chipAuth: boolean;
  reviewAddress: boolean;
  reviewDiploma: boolean;
  reviewEmployment: boolean;
  // A stored flow that photographs the document and matches an app selfie
  // against a photo the sender sends. The wizard keeps it; it offers it to no
  // new flow.
  photoReference: boolean;
  // Whether someone chose which countries issue the document.
  countriesChosen: boolean;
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
  docFork: null,
  faceWhere: null,
  yivi: true,
  idem: true,
  chipAuth: false,
  reviewAddress: false,
  reviewDiploma: false,
  reviewEmployment: false,
  photoReference: false,
  countriesChosen: true,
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
  empty: { yivi: false, idem: false, countriesChosen: false },
};

export const DEFAULT_TEMPLATE: FlowTemplate = "kyc";

export function templateChoices(template: FlowTemplate): WizardChoices {
  return { ...BASE_CHOICES, ...TEMPLATE_CHOICES[template] };
}

type DocumentSettings = Pick<
  ProofingFlowDraft,
  | "documentKinds"
  | "otherDocumentTypes"
  | "personalData"
  | "countryScope"
  | "issuingCountries"
>;

// The documents an example accepts: any, or none picked yet in an empty flow.
function templateDocuments(template: FlowTemplate): DocumentSettings {
  const fresh = emptyFlowDraft();
  return {
    documentKinds: template === "empty" ? new Set() : fresh.documentKinds,
    otherDocumentTypes: fresh.otherDocumentTypes,
    personalData: fresh.personalData,
    countryScope: fresh.countryScope,
    issuingCountries: fresh.issuingCountries,
  };
}

function sameDocuments(a: DocumentSettings, b: DocumentSettings): boolean {
  const same = (x: readonly unknown[], y: readonly unknown[]): boolean =>
    x.length === y.length && x.every((value) => y.includes(value));
  return (
    same([...a.documentKinds], [...b.documentKinds]) &&
    same(a.otherDocumentTypes, b.otherDocumentTypes) &&
    a.personalData === b.personalData &&
    a.countryScope === b.countryScope &&
    same(a.issuingCountries, b.issuingCountries)
  );
}

// A new flow from an example. A face check in a new flow also checks the
// person is live.
export function newWizardState(
  template: FlowTemplate = DEFAULT_TEMPLATE,
): WizardState {
  return {
    template,
    choices: templateChoices(template),
    draft: {
      ...emptyFlowDraft(),
      ...templateDocuments(template),
      liveness: true,
    },
  };
}

// state with another example picked: the typed name and reasons stay.
export function withTemplate(
  state: WizardState,
  template: FlowTemplate,
): WizardState {
  return {
    ...state,
    template,
    choices: templateChoices(template),
    draft: { ...state.draft, ...templateDocuments(template) },
  };
}

// state at another level. A flow that only compares a selfie with the sender's
// photo reads the chip once a level is set, and keeps its face check.
export function withLevel(
  state: WizardState,
  level: WizardChoices["level"],
): WizardState {
  const needs =
    level !== "" && resolveFlow(state).refOnly
      ? new Set([...state.choices.needs, "holder" as const])
      : state.choices.needs;
  return { ...state, choices: { ...state.choices, needs, level } };
}

// Whether the choices differ from the ones the picked example set; with no
// example, from an empty start.
export function choicesEdited(state: WizardState): boolean {
  const template = state.template ?? "empty";
  const example = templateChoices(template);
  const { needs, ...rest } = state.choices;
  const keys = Object.keys(rest) as (keyof typeof rest)[];
  return (
    needs.size !== example.needs.size ||
    [...needs].some((need) => !example.needs.has(need)) ||
    keys.some((key) => rest[key] !== example[key]) ||
    !sameDocuments(state.draft, templateDocuments(template))
  );
}

// state with its draft as the wizard saves it: what a new flow, never
// stored, is compared with (wizardChanged).
export function withBuiltDraft(state: WizardState): WizardState {
  return { ...state, draft: wizardDraft(state) };
}

export interface FlowModes {
  address: AddressMode;
  diplomas: DiplomaMode;
  employment: EmploymentMode;
  vog: VogMode;
}

// What the maker picked themselves, stored with the flow: its steps alone do
// not tell a picked one from one the level or an item brought.
function chosenOf(choices: WizardChoices): FlowChosen {
  return {
    details: choices.needs.has("details"),
    holder: choices.needs.has("holder"),
    documentMethod: choices.docFork ?? "",
    chipAuthentication: choices.chipAuth,
  };
}

// The wizard for a stored flow. What its maker picked counts only while it
// gives the stored flow; otherwise every step it has reads as picked.
export function wizardStateFromDraft(
  draft: ProofingFlowDraft,
  modes: FlowModes,
): WizardState {
  const read = stateFromSteps(draft, modes);
  const { chosen } = draft;
  if (chosen === undefined) return read;
  const needs = new Set(read.choices.needs);
  for (const need of ["details", "holder"] as const) {
    if (chosen[need]) needs.add(need);
    else needs.delete(need);
  }
  const picked: WizardState = {
    ...read,
    choices: {
      ...read.choices,
      needs,
      docFork: chosen.documentMethod === "" ? null : chosen.documentMethod,
      chipAuth: chosen.chipAuthentication,
    },
  };
  const spec = (state: WizardState): string =>
    comparable({
      ...flowSpecFromDraft(wizardDraft(state)),
      chosen: undefined,
    });
  return spec(picked) === spec(read) ? picked : read;
}

// What a stored flow needs, read back from its steps and the items it
// releases.
function stateFromSteps(
  draft: ProofingFlowDraft,
  modes: FlowModes,
): WizardState {
  const needs = new Set<Need>(
    NEEDS.filter((need) => {
      const attribute = NEED_ATTRIBUTES[need];
      // The chip scan releases its own document image: only a flow that
      // photographs the document asks for the photos.
      if (need === "docImages" && !draft.documentPhoto) return false;
      // A flow that leaves the BSN out does not ask for it; a document photo
      // and BRP data give the BSN it keeps whether or not the item was ticked.
      if (need === "bsn") {
        if (draft.bsnPolicy === BSN_POLICY_OMIT) return false;
        // Without a document the Yivi app is off, so the BRP data is too.
        if (!draft.documentAndChip && !draft.documentPhoto) return false;
        if (draft.documentPhoto || draft.personalData) return true;
      }
      // A face photo the flow does not keep was never given.
      if (
        (need === "selfie" || need === "chipPhoto") &&
        !draft.keepFacePhotos
      ) {
        return false;
      }
      return (
        attribute !== undefined && draft.requestedAttributes.has(attribute)
      );
    }),
  );
  if (stepAsked(modes.address)) needs.add("address");
  if (stepAsked(modes.diplomas)) needs.add("diploma");
  if (stepAsked(modes.employment)) needs.add("employment");
  if (stepAsked(modes.vog)) needs.add("vog");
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
      chipAuth: draft.chipAuthentication,
      reviewAddress: modes.address === "always_review",
      reviewDiploma: modes.diplomas === "always_review",
      reviewEmployment: modes.employment === "always_review",
      photoReference:
        draft.documentPhoto &&
        !draft.documentAndChip &&
        draft.faceVerification &&
        !scansFace(draft),
      countriesChosen: true,
    },
  };
}

// Who picked the document method: the level, a chip-only item, ticked
// document photos, the maker, or the example the flow started from.
export type MethodOrigin = "level" | "items" | "photos" | "chosen" | "example";
// Why the Yivi app cannot run the flow.
export type YiviBlock = "reference" | "age";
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
  methodOrigin: MethodOrigin;
  // null while the document question has no answer (methodOpen).
  docFork: DocFork | null;
  // No level, no choice, and the needs ask a document without saying how.
  methodOpen: boolean;
  chip: boolean;
  photo: boolean;
  refOnly: boolean;
  // The face is matched against a photo the sender sends: no document is read
  // (refOnly), or only photographed with the selfie in the app.
  reference: boolean;
  faceNeeded: boolean;
  face: boolean;
  faceWhere: FaceWhere;
  // The selfie can be taken in either place and no one chose where.
  faceWhereOpen: boolean;
  // A new flow both apps can run, and no one chose which.
  appsOpen: boolean;
  // A document is asked, and no one chose which countries issue it.
  countriesOpen: boolean;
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
  // The document scan services the deployment has, its default first, as the
  // service answered them (withCheck); undefined while it has not.
  documentProviders?: readonly string[];
}

function firstBlock<T>(blocks: readonly (readonly [boolean, T])[]): T | null {
  return blocks.find(([blocked]) => blocked)?.[1] ?? null;
}

// The document fork without a choice: it follows what the needs and the level
// force, and stays open (null) where they need a document without saying how.
function unchosenDocFork(
  chipForced: boolean,
  photoForced: boolean,
  documentNeeded: boolean,
): DocFork | null {
  if (chipForced) return photoForced ? "both" : "chip";
  if (photoForced) return "photo";
  return documentNeeded ? null : "none";
}

// The document fork after what the needs and the level force.
function forcedDocFork(
  chosen: DocFork | null,
  chipForced: boolean,
  photoForced: boolean,
  docDataNeeded: boolean,
  identityItems: boolean,
): DocFork | null {
  if (chosen === null) {
    return unchosenDocFork(
      chipForced,
      photoForced,
      docDataNeeded || identityItems,
    );
  }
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
    chosen: FaceWhere | null;
    photoReference: boolean;
  },
): FaceWhere {
  if (!movable) return "app";
  if (!chip) return photoReference && chosen === "app" ? "app" : "browser";
  return photo && chosen === "browser" ? "browser" : "app";
}

// The apps the flow runs in: the chosen ones that can, and every one that can
// when a step needs an app and none was chosen (a stored browser-only flow
// chose none). Without such a step only the personal data needs the Yivi app;
// a chosen app adds nothing. The service's check (withCheck) has the last word.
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
  if (yivi || idem) return { yivi, idem };
  return { yivi: yiviBlock === null, idem: idemBlock === null };
}

// Whether a choice still holds the value its example sets.
export function matchesTemplate(
  state: WizardState,
  key: "docFork" | "yivi" | "idem",
): boolean {
  const { template } = state;
  if (template === null || template === "empty") return false;
  return state.choices[key] === templateChoices(template)[key];
}

// What settled the document question: the level, the needs, or the choice.
function originOfMethod(
  state: WizardState,
  chipItems: boolean,
  photoForced: boolean,
): MethodOrigin {
  const { choices } = state;
  if (choices.level !== "") return "level";
  if (chipItems) return "items";
  if (choices.docFork === null && photoForced) return "photos";
  return matchesTemplate(state, "docFork") ? "example" : "chosen";
}

export function resolveFlow(state: WizardState): ResolvedFlow {
  const { choices, draft } = state;
  const uploads =
    choices.needs.has("diploma") ||
    choices.needs.has("employment") ||
    choices.needs.has("vog");
  const needs = new Set(choices.needs);
  if (uploads) {
    needs.add("details");
    needs.delete("age");
  }
  const levelSet = choices.level !== "";
  const substantial = choices.level === "substantial";
  const photoForced = needs.has("docImages");
  const bsnFromPhoto =
    choices.docFork === "photo" || (choices.docFork === null && photoForced);
  const chipItems =
    CHIP_NEEDS.some((need) => needs.has(need)) ||
    (needs.has("bsn") && !bsnFromPhoto);
  const chipForced = levelSet || chipItems;
  const docDataNeeded = needs.has("details") || needs.has("age");
  const faceItems = FACE_NEEDS.some((need) => needs.has(need));
  // The address is filled in after the identity check, so it needs one too.
  const docFork = forcedDocFork(
    choices.docFork,
    chipForced,
    photoForced,
    docDataNeeded,
    faceItems || needs.has("address"),
  );
  // Only a chosen "none" matches the sender's photo: one the needs leave has
  // no step at all.
  const refOnly = docFork === "none" && choices.docFork === "none";
  const chip = docFork === "chip" || docFork === "both";
  const photo = docFork === "photo" || docFork === "both";

  const faceNeeded = substantial || refOnly || faceItems;
  const face = faceNeeded;
  const movable = face && !substantial && !refOnly;
  const faceWhere = selfieWhere(movable, {
    chip,
    photo,
    chosen: choices.faceWhere,
    photoReference: choices.photoReference,
  });
  const reference = refOnly || (face && !chip && faceWhere === "app");

  const ageForYivi =
    !needs.has("age") || AGE_OVER_CHOICES.includes(Number(draft.ageOver));
  // A selfie in the app and data the Yivi app cannot share leave it on, as the
  // backend does (yiviAppAvailable); the review says so per app.
  const yiviBlock = firstBlock<YiviBlock>([
    [reference, "reference"],
    [!ageForYivi, "age"],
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

  return {
    needs,
    uploads,
    chipForced,
    photoForced,
    docDataNeeded,
    methodOrigin: originOfMethod(state, chipItems, photoForced),
    docFork,
    methodOpen: docFork === null,
    chip,
    photo,
    refOnly,
    reference,
    faceNeeded,
    face,
    faceWhere,
    faceWhereOpen: movable && chip && photo && choices.faceWhere === null,
    // A stored flow that chose no app keeps running in every one that can.
    appsOpen:
      state.template !== null &&
      nativeStep &&
      yiviBlock === null &&
      idemBlock === null &&
      !choices.yivi &&
      !choices.idem,
    countriesOpen: (chip || photo) && !choices.countriesChosen,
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

// Whether the person can be given a choice of app: a step needs an app, and
// both can run the flow.
export function appsChoosable(resolved: ResolvedFlow): boolean {
  return (
    !resolved.browserOnly &&
    resolved.yiviBlock === null &&
    resolved.idemBlock === null
  );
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
    documentProviders: check.documentProviders,
  };
}

// What the flow does with the BSN: left out unless the flow asks for it.
export function askedBsnPolicy(
  draft: ProofingFlowDraft,
  asked: boolean,
): ProofingFlowDraft["bsnPolicy"] {
  if (!asked) return BSN_POLICY_OMIT;
  return draft.bsnPolicy === BSN_POLICY_OMIT
    ? BSN_POLICY_ASKED
    : draft.bsnPolicy;
}

// Whether the selfie is taken in the document scan, which only ID Scan does:
// Regula DocReader cannot take such a flow's photo.
export function scanTakesSelfie(resolved: ResolvedFlow): boolean {
  return resolved.face && resolved.photo && resolved.faceWhere === "browser";
}

// The service the flow's document photo is taken through: none without the
// photo, and ID Scan when the scan takes the selfie too.
function wizardDocumentProvider(
  draft: ProofingFlowDraft,
  resolved: ResolvedFlow,
): ProofingFlowDraft["documentProvider"] {
  if (!resolved.photo) return "";
  return scanTakesSelfie(resolved) &&
    draft.documentProvider === DOCUMENT_PROVIDER_REGULA
    ? DOCUMENT_PROVIDERS[0]
    : draft.documentProvider;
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
  const bsnPolicy = askedBsnPolicy(draft, resolved.needs.has("bsn"));
  return {
    ...draft,
    // No document is read, so there is none to pick: any, as an empty list says.
    documentKinds:
      resolved.refOnly && draft.documentKinds.size === 0
        ? emptyFlowDraft().documentKinds
        : draft.documentKinds,
    documentAndChip: resolved.chip,
    documentPhoto: resolved.photo,
    faceVerification: resolved.face,
    faceProvider:
      resolved.faceWhere === "browser"
        ? FACE_PROVIDER_ID_SCAN
        : FACE_PROVIDERS[0],
    documentProvider: wizardDocumentProvider(draft, resolved),
    chipAuthentication: resolved.chipAuth,
    liveness:
      resolved.face && (draft.liveness || choices.level === "substantial"),
    idemApp: resolved.idem,
    yiviApp: resolved.yivi,
    personalData: resolved.personalData,
    requestedAttributes,
    // The item is the one setting: asking for it keeps it.
    keepFacePhotos:
      resolved.needs.has("selfie") || resolved.needs.has("chipPhoto"),
    bsnPolicy,
    assuranceLevel: choices.level,
    chosen: chosenOf(choices),
    // ID Scan has no threshold to set, so its own default applies.
    faceMatchThreshold:
      threshold === null || resolved.faceWhere === "browser"
        ? null
        : Math.max(threshold, faceMatchFloor(choices.level)),
  };
}

function stepMode(on: boolean, review: boolean): AddressMode {
  if (!on) return "off";
  return review ? "always_review" : "required";
}

// The address, diploma, employment and VOG settings the wizard saves. A VOG
// is kept only once validatie.nl confirmed it: no reviewer decides it.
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
    vog: vogMode(resolved.needs.has("vog")),
  };
}

function vogMode(on: boolean): VogMode {
  return on ? "required" : "off";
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
    identityRequired(modes.diplomas, modes.employment, modes.vog),
    locales,
  );
}

// Where an error is fixed.
export interface ErrorTarget {
  step: WizardStep;
}

const HOW: ErrorTarget = { step: "how" };

const ERROR_TARGETS: Record<FlowDraftError, ErrorTarget> = {
  name: { step: "start" },
  steps: { step: "needs" },
  identity: { step: "needs" },
  assuranceLevel: { step: "start" },
  documentTypes: HOW,
  issuingCountries: HOW,
  faceMatchThreshold: HOW,
  ageOver: { step: "needs" },
  apps: HOW,
  appsNeeded: HOW,
  personalDataYivi: HOW,
  personalDataDocument: HOW,
  personalDataAge: HOW,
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
export type FaceReason = "level" | "reference" | "holder" | "results";

export function faceReason(resolved: ResolvedFlow, level: string): FaceReason {
  if (level === "substantial") return "level";
  if (resolved.refOnly) return "reference";
  if (resolved.needs.has("holder")) return "holder";
  return "results";
}

// One step of the flow as the person takes it, with where its data goes.
export type JourneyStep =
  | { kind: "document"; viaIdem: boolean; yivi: boolean }
  | { kind: "photo" }
  | { kind: "face"; inApp: boolean }
  | { kind: "address"; yivi: boolean; yiviOnly: boolean }
  | { kind: "upload"; document: "diploma" | "employment" | "vog" };

export function flowJourney(resolved: ResolvedFlow): JourneyStep[] {
  const steps: JourneyStep[] = [];
  // Neither the document nor the selfie has a place while a question is open.
  const open = resolved.methodOpen || resolved.faceWhereOpen;
  if (
    !resolved.refOnly &&
    !resolved.methodOpen &&
    (resolved.chip || resolved.yivi)
  ) {
    steps.push({
      kind: "document",
      viaIdem: resolved.chip && resolved.idem,
      yivi: resolved.yivi,
    });
  }
  if (resolved.photo) steps.push({ kind: "photo" });
  const faceInApp = resolved.refOnly || resolved.faceWhere === "app";
  // The Idem app takes the selfie in the app: without it there is no such step.
  if (resolved.face && !open && (!faceInApp || resolved.idem)) {
    steps.push({ kind: "face", inApp: faceInApp });
  }
  if (resolved.needs.has("address")) {
    steps.push({
      kind: "address",
      yivi: resolved.yivi,
      yiviOnly: resolved.yivi && !resolved.idem,
    });
  }
  if (resolved.needs.has("diploma")) {
    steps.push({ kind: "upload", document: "diploma" });
  }
  if (resolved.needs.has("employment")) {
    steps.push({ kind: "upload", document: "employment" });
  }
  if (resolved.needs.has("vog")) {
    steps.push({ kind: "upload", document: "vog" });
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

// A value as JSON, with a list in sorted order.
function comparable(value: unknown): string {
  return JSON.stringify(value, (_key, inner: unknown) =>
    Array.isArray(inner)
      ? inner
          .map((item) => JSON.stringify(item))
          .sort((a, b) => a.localeCompare(b))
      : inner,
  );
}

// Whether saving after would store something other than the flow before was
// read from: its draft as stored, not as the wizard would build it again.
export function wizardChanged(
  before: WizardState,
  after: WizardState,
): boolean {
  const saved = (draft: ProofingFlowDraft, modes: FlowModes): string =>
    comparable({ spec: flowSpecFromDraft(draft), modes });
  const { choices } = before;
  const resolved = resolveFlow(after);
  return (
    saved(
      { ...before.draft, chosen: chosenOf(choices) },
      {
        address: stepMode(choices.needs.has("address"), choices.reviewAddress),
        diplomas: stepMode(choices.needs.has("diploma"), choices.reviewDiploma),
        employment: stepMode(
          choices.needs.has("employment"),
          choices.reviewEmployment,
        ),
        vog: vogMode(choices.needs.has("vog")),
      },
    ) !== saved(wizardDraft(after, resolved), wizardModes(after, resolved))
  );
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

// How an item the organisation receives differs in the Yivi app from the
// Idem app, where the flow runs in it.
export type YiviDifference =
  | "personalData"
  | "faceCheck"
  | "registeredAddress"
  | "noSelfie"
  | "notShared"
  | "bsnBrp"
  | "appPhoto"
  | "issuerChecks";

// yiviDifferences is how a Yivi session gives need: BRP data has no
// document at all, a selfie in the app does not run in a Yivi session, where
// the issuer checked the face when the document was added, and the address is
// the registered one from the app instead of a typed one.
export function yiviDifferences(
  need: Need,
  resolved: ResolvedFlow,
  keepsFacePhotos = false,
): YiviDifference[] {
  if (!resolved.yivi) return [];
  if (need === "details") {
    // idemBlock "personalData": the flow accepts the BRP data and no document.
    return resolved.personalData ? ["personalData"] : [];
  }
  if (need === "holder" && resolved.face && resolved.faceWhere === "app") {
    return ["faceCheck"];
  }
  if (need === "address") return ["registeredAddress"];
  // A selfie taken in the browser is part of a Yivi session too.
  if (need === "faceScores" || need === "selfie") {
    return resolved.faceWhere === "browser" ? [] : ["noSelfie"];
  }
  return yiviChipItem(need, resolved, keepsFacePhotos);
}

// How a Yivi session gives an item the Idem app reads off the chip.
function yiviChipItem(
  need: Need,
  resolved: ResolvedFlow,
  keepsFacePhotos: boolean,
): YiviDifference[] {
  // Only BRP data carries a BSN; the document photo gives it to every session.
  if (need === "bsn") {
    if (resolved.photo) return [];
    return resolved.personalData ? ["bsnBrp"] : ["notShared"];
  }
  // No session gives the chip photo unless the flow keeps it.
  if (need === "chipPhoto") {
    return keepsFacePhotos ? ["appPhoto"] : [];
  }
  if (need === "chipChecks") return ["issuerChecks"];
  return [];
}

// Whether a Yivi session passes the flow's selfie in the app unchecked: only
// at Substantial is the credential held to its issuer's face check.
export function yiviSkipsFaceCheck(
  state: WizardState,
  resolved: ResolvedFlow,
): boolean {
  return (
    resolved.yivi &&
    resolved.face &&
    resolved.faceWhere === "app" &&
    state.choices.level !== "substantial"
  );
}

// The asked items a Yivi session cannot give at all.
export function yiviCannotGive(
  resolved: ResolvedFlow,
  keepsFacePhotos = false,
): Need[] {
  return NEEDS.filter(
    (need) =>
      resolved.needs.has(need) &&
      yiviDifferences(need, resolved, keepsFacePhotos).some(
        (difference) => difference === "noSelfie" || difference === "notShared",
      ),
  );
}

// Who ran the flow's chip and face checks in a Yivi session: the issuer, when
// the document was added (the face too where the flow takes the selfie in the
// app), and DigiD for BRP data, which has no document.
export type YiviCheckNote = "issuerChip" | "issuerChipFace" | "digid";

export function yiviCheckNotes(
  resolved: ResolvedFlow,
  substantial = true,
): YiviCheckNote[] {
  if (!resolved.yivi) return [];
  const notes: YiviCheckNote[] = [];
  // idemBlock "personalData": no document, so no chip or face check either.
  if (resolved.chip && resolved.idemBlock !== "personalData") {
    notes.push(
      resolved.face && resolved.faceWhere === "app" && substantial
        ? "issuerChipFace"
        : "issuerChip",
    );
  }
  if (resolved.personalData) notes.push("digid");
  return notes;
}

// What a choice switched off or rules out, said once where it applies.
export type FlowNotice = "ageYivi" | "ageNoSelfie" | "noMail";

export function flowNotices(
  state: WizardState,
  resolved: ResolvedFlow,
): FlowNotice[] {
  const notices: [boolean, FlowNotice][] = [
    [resolved.yiviBlock === "age" && state.choices.yivi, "ageYivi"],
    [resolved.needs.has("age") && !resolved.face, "ageNoSelfie"],
    [flowDelivery(resolved) === "page", "noMail"],
  ];
  return notices.filter(([shown]) => shown).map(([, notice]) => notice);
}

// What the flow checks, for its heading: built from the needs, as a saved
// flow has no example.
export type FlowCheck =
  "identity" | "age" | "selfie" | "address" | "diploma" | "employment" | "vog";

export function flowChecks(resolved: ResolvedFlow): FlowCheck[] {
  const { needs } = resolved;
  const checks: [boolean, FlowCheck][] = [
    [needs.has("details"), "identity"],
    [!needs.has("details") && needs.has("age"), "age"],
    [needs.has("holder"), "selfie"],
    [needs.has("address"), "address"],
    [needs.has("diploma"), "diploma"],
    [needs.has("employment"), "employment"],
    [needs.has("vog"), "vog"],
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

export type SettingsSection = "documents" | "privacy" | "sending";

// The settings sections still at what a new flow starts with.
export function untouchedSettings(
  draft: ProofingFlowDraft,
): Set<SettingsSection> {
  const fresh = emptyFlowDraft();
  const untouched = new Set<SettingsSection>();
  if (sameDocuments(draft, fresh)) {
    untouched.add("documents");
  }
  if (
    draft.retentionSeconds === fresh.retentionSeconds &&
    draft.blackOutBsn === fresh.blackOutBsn &&
    draft.blackOutPortrait === fresh.blackOutPortrait
  ) {
    untouched.add("privacy");
  }
  if (draft.sessionTtlSeconds === fresh.sessionTtlSeconds) {
    untouched.add("sending");
  }
  return untouched;
}

// The needs the person is asked to share, each with a reason.
export function explainedNeeds(resolved: ResolvedFlow): Need[] {
  return NEEDS.filter(
    (need) => resolved.needs.has(need) && needReasonKey(need) !== undefined,
  );
}

export type LevelRequirement =
  "passiveAuth" | "chipAuth" | "faceMatch" | "liveness";

// What an eIDAS level makes the flow check, as flow.LevelRequirements does.
export function requiredByLevel(
  level: Inherit<AssuranceLevel>,
): LevelRequirement[] {
  if (level === "low") return ["passiveAuth"];
  if (level === "substantial") {
    return ["passiveAuth", "chipAuth", "faceMatch", "liveness"];
  }
  return [];
}
