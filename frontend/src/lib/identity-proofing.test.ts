import { readFileSync } from "node:fs";
import type { AuditEvent } from "../api/organization";
import { fileURLToPath } from "node:url";
import { describe, expect, it, vi } from "vitest";
import { ApiError, ApiValidationError } from "../api/http";
import i18n, { SUPPORTED_LANGUAGES } from "../i18n";
import type {
  ProofingDataMatch,
  ProofingFlow,
  ProofingFlowHosted,
  ProofingFlowSpec,
  WebhookDelivery,
} from "../api/identity-proofing";
import {
  ADDRESS_REVIEWS,
  REVIEW_KINDS,
  ADDRESS_VERIFICATIONS,
  DATA_REQUEST_KINDS,
  DIPLOMA_MODES,
  EMPLOYMENT_KIND,
  ERASURE_HANDLINGS,
  FLOW_KINDS,
  MAX_LISTED_REQUESTS,
} from "../api/identity-proofing";
import {
  ATTRIBUTE_AGE_OVER,
  requestRejectionReason,
  askedStepReasons,
  DOCUMENT_KINDS,
  REQUESTED_ATTRIBUTES,
  PROOFING_REJECTION_CODES,
  addressLookup,
  addressVerificationNote,
  pollFailedForGood,
  matchingAddress,
  ageOverChoices,
  ageOverFact,
  dutchNationalityLabel,
  registeredFacts,
  scanDocumentKinds,
  scanDocuments,
  dataRequestRefusal,
  deliveriesPollInterval,
  hostedErrorMessage,
  identityRequired,
  proofingRejectionReason,
  hostedDraft,
  hostedDraftDirty,
  hostedToSave,
  savedLocales,
  selectedLocales,
  diplomaRejectionReason,
  documentStepDone,
  splitVerdicts,
  SEAL_CHECK_PENDING,
  documentRejectionReason,
  employmentRejectionReason,
  employmentReview,
  OUTCOME_ONLY,
  MAX_ATTRIBUTE_REASON_CHARS,
  collectedAttributes,
  draftReason,
  localesWithoutReasons,
  missingReasonLocales,
  reasonIn,
  mailLifetimeMinutes,
  readsIdentity,
  sendableByMail,
  documentScanMessage,
  sessionStage,
  sessionStep,
  sessionView,
  sendRequestFields,
  verifyStages,
  stageIndex,
  methodChoices,
  firstMethod,
  idemAppAvailable,
  currentStage,
  progressPollContinues,
  employmentOwed,
  reviewPollContinues,
  reviewSubmitStep,
  matchTickedByDefault,
  erasedSureMatches,
  externalFlows,
  flowPurgeDays,
  flowStepLabels,
  stepAsked,
  attributeAvailable,
  draftFromFlow,
  draftSteps,
  lockedByLevel,
  retentionChoices,
  wholeDays,
  withAssuranceLevel,
  withIdentity,
  editedFlowSelection,
  emptyFlowDraft,
  keepsSelfieUnreleased,
  FACE_MATCH_ID_SCAN,
  FACE_MATCH_RECOMMENDED,
  faceMatchFloor,
  faceMatchValue,
  flowDraftError,
  personalDataAllowed,
  idemAppAllowed,
  noApp,
  scansFace,
  withoutApps,
  formatFaceMatch,
  reachesAssuranceLevel,
  flowSpecFromDraft,
  formatDuration,
  secondsUntil,
  isProofingLive,
  isProofingStep,
  isRequestedAttribute,
  proofingErrorMessage,
  matchesSessionFilter,
  proofingStatsBy,
  proofingStatusLabel,
  listedCount,
  peopleRetentionOf,
  requestFlows,
  requestListCapped,
  requestSubject,
  sendableFlows,
  sessionDurationSeconds,
  sessionFilterCounts,
  shortRequestId,
  sumProofingStats,
  isHexColor,
  isSuccessStatus,
  ownEndpointDeliveries,
  proofingMethodLabel,
  yiviAppAvailable,
  latestStepDecision,
  sessionEventDetail,
  readableTextOn,
  SESSION_TTL_OPTIONS_SECONDS,
  SUBSTANTIAL_FACE_MATCH_FLOOR,
  supportContactLink,
} from "./identity-proofing";
import type { ProofingFlowDraft } from "./identity-proofing";
import { REJECT_REASONS } from "./proofing-reviews";

const t = i18n.getFixedT("en");

function apiError(status: number, code: string, message: string): ApiError {
  return new ApiError(status, "", "/api/v1/x", { error: message, code });
}

// A reason for every item in every language, so a test's draft is refused
// only for what the test is about.
const EXPLAINED = Object.fromEntries(
  REQUESTED_ATTRIBUTES.map(({ value }) => [
    value,
    { en: `Why ${value}`, nl: `Waarom ${value}` },
  ]),
);

function draft(patch: Partial<ProofingFlowDraft> = {}): ProofingFlowDraft {
  return {
    ...emptyFlowDraft(),
    name: "  Passport check ",
    attributeReasons: EXPLAINED,
    ...patch,
  };
}

// Every item What you receive offers, ticked, but the age check, which
// withholds the date of birth from the document data next to it.
const EVERY_ATTRIBUTE: ReadonlySet<string> = new Set(
  REQUESTED_ATTRIBUTES.map((a) => a.value).filter(
    (value) => value !== ATTRIBUTE_AGE_OVER,
  ),
);

describe("keepsSelfieUnreleased", () => {
  it("is a draft keeping face photos without the selfie ticked", () => {
    const keeps = draft({ faceVerification: true, keepFacePhotos: true });
    expect(keepsSelfieUnreleased(keeps)).toBe(true);
    expect(
      keepsSelfieUnreleased({
        ...keeps,
        requestedAttributes: new Set(["selfie"]),
      }),
    ).toBe(false);
    expect(keepsSelfieUnreleased({ ...keeps, keepFacePhotos: false })).toBe(
      false,
    );
    expect(keepsSelfieUnreleased({ ...keeps, faceVerification: false })).toBe(
      false,
    );
  });
});

describe("flowSpecFromDraft", () => {
  it("sends one app only when one is ticked", () => {
    expect(flowSpecFromDraft(draft()).apps).toBeUndefined();
    expect(flowSpecFromDraft(draft({ idemApp: false })).apps).toEqual(["yivi"]);
    expect(flowSpecFromDraft(draft({ yiviApp: false })).apps).toEqual(["idem"]);
  });

  // The Yivi app asks exactly what is ticked: personal data alone, or next
  // to the documents, every kind then named so the list does not read as
  // personal data alone.
  it("sends personal data among the accepted documents", () => {
    const yivi = { idemApp: false };
    expect(
      flowSpecFromDraft(
        draft({ ...yivi, personalData: true, documentKinds: new Set() }),
      ).acceptedDocumentTypes,
    ).toEqual(["personal_data"]);
    expect(
      flowSpecFromDraft(
        draft({
          ...yivi,
          personalData: true,
          documentKinds: new Set(["identity_card"]),
        }),
      ).acceptedDocumentTypes,
    ).toEqual(["identity_card", "personal_data"]);
    expect(
      flowSpecFromDraft(draft({ ...yivi, personalData: true }))
        .acceptedDocumentTypes,
    ).toEqual([...DOCUMENT_KINDS, "personal_data"]);
  });

  // Only the Yivi app shares the personal data, so a flow takes them only with
  // the Yivi app ticked; with the Idem app too, it needs a document for that
  // app to read.
  it("takes personal data with the Yivi app, and a document next to the Idem app", () => {
    const yiviOnly = { idemApp: false, personalData: true };
    expect(flowDraftError(draft(yiviOnly))).toBeNull();
    expect(flowDraftError(draft({ personalData: true }))).toBeNull();
    expect(
      flowDraftError(draft({ ...yiviOnly, yiviApp: false, idemApp: true })),
    ).toBe("personalDataYivi");
    const noDocument = {
      documentKinds: new Set<(typeof DOCUMENT_KINDS)[number]>(),
      personalData: true,
    };
    expect(flowDraftError(draft(noDocument))).toBe("personalDataDocument");
    expect(flowDraftError(draft({ ...noDocument, idemApp: false }))).toBeNull();
    expect(personalDataAllowed(draft({ idemApp: false }))).toBe(true);
    expect(personalDataAllowed(draft())).toBe(true);
    expect(personalDataAllowed(draft({ yiviApp: false }))).toBe(false);
  });

  it("leaves only what the browser runs once no app is ticked", () => {
    const browser = withoutApps(
      draft({ documentPhoto: true, personalData: true }),
    );
    expect(noApp(browser)).toBe(true);
    expect(browser.documentAndChip).toBe(false);
    expect(browser.personalData).toBe(false);
    expect(scansFace(browser)).toBe(true);
    expect(flowDraftError(browser)).toBeNull();
    expect(withoutApps(draft()).faceVerification).toBe(false);
  });

  it("ticks both apps back once a level needs the chip read", () => {
    const low = withAssuranceLevel(withoutApps(draft()), "low");
    expect(low.idemApp && low.yiviApp && low.documentAndChip).toBe(true);
    expect(noApp(withAssuranceLevel(withoutApps(draft()), ""))).toBe(true);
  });

  it("refuses the Idem app while personal data is the only document type", () => {
    const onlyPersonalData = {
      documentKinds: new Set<(typeof DOCUMENT_KINDS)[number]>(),
      personalData: true,
    };
    expect(idemAppAllowed(draft(onlyPersonalData))).toBe(false);
    expect(idemAppAllowed(draft({ personalData: true }))).toBe(true);
    expect(
      idemAppAllowed(draft({ ...onlyPersonalData, personalData: false })),
    ).toBe(true);
  });

  it("refuses the Idem app ticked on a flow it has nothing to do in", () => {
    expect(
      flowDraftError(
        draft({
          documentAndChip: false,
          documentPhoto: true,
          faceVerification: false,
        }),
      ),
    ).toBe("apps");
  });

  it("lets the Yivi app alone run a flow with app steps, but not no app", () => {
    expect(flowDraftError(draft({ idemApp: false }))).toBeNull();
    expect(flowDraftError(draft({ idemApp: false, yiviApp: false }))).toBe(
      "appsNeeded",
    );
  });

  it("reads a stored flow's apps", () => {
    const base = {
      id: "f",
      version: 1,
      active: true,
      name: "F",
      steps: ["document_photo"],
      createdAt: "2026-11-02T00:00:00Z",
      completable: true,
    };
    const stored = {
      ...base,
      apps: ["yivi"],
      acceptedDocumentTypes: ["personal_data"],
    };
    const read = draftFromFlow(stored);
    expect(read).toMatchObject({
      idemApp: false,
      yiviApp: true,
      personalData: true,
    });
    expect(read.documentKinds.size).toBe(0);
    expect(flowSpecFromDraft(read).acceptedDocumentTypes).toEqual([
      "personal_data",
    ]);
    expect(draftFromFlow({ ...base, browserOnly: true })).toMatchObject({
      idemApp: false,
      yiviApp: false,
      personalData: false,
    });
  });

  it("sends the age check with its age instead of the document data", () => {
    const spec = flowSpecFromDraft(
      draft({
        requestedAttributes: new Set(["age_over", "chip_checks"]),
        ageOver: "16",
      }),
    );
    expect(spec.requestedAttributes).toEqual(["age_over", "chip_checks"]);
    expect(spec.ageOver).toBe(16);
    expect(flowSpecFromDraft(draft()).ageOver).toBeUndefined();
  });

  it("sends the document scan and chip scan as a pair with passive auth locked on", () => {
    const spec = flowSpecFromDraft(
      draft({ faceVerification: false, requestedAttributes: EVERY_ATTRIBUTE }),
    );
    expect(spec).toMatchObject({
      name: "Passport check",
      steps: ["document_capture", "nfc_read"],
      requiredChecks: ["nfc.passive_auth"],
      requestedAttributes: ["dg1", "chip_checks", "dg11", "dg2"],
    });
    expect(spec.checkThresholds).toBeUndefined();
  });

  it("locks face match on with face verification and keeps the extras optional", () => {
    const spec = flowSpecFromDraft(
      draft({
        chipAuthentication: true,
        liveness: true,
        faceMatchThreshold: 0.8,
      }),
    );
    expect(spec.steps).toEqual([
      "document_capture",
      "nfc_read",
      "face_verification",
    ]);
    expect(spec.requiredChecks).toEqual([
      "nfc.passive_auth",
      "nfc.chip_auth",
      "face.match",
      "face.liveness",
    ]);
    expect(spec.checkThresholds).toEqual({ "face.match": 0.8 });
  });

  it("drops data and checks whose step is not in the flow", () => {
    const spec = flowSpecFromDraft(
      draft({
        documentAndChip: false,
        chipAuthentication: true,
        requestedAttributes: EVERY_ATTRIBUTE,
      }),
    );
    expect(spec.steps).toEqual(["face_verification"]);
    expect(spec.requiredChecks).toEqual(["face.match"]);
    expect(spec.requestedAttributes).toEqual(["biometrics", "selfie"]);
  });

  it("lets optional data be deselected", () => {
    const spec = flowSpecFromDraft(
      draft({ requestedAttributes: new Set(["dg1", "biometrics"]) }),
    );
    expect(spec.requestedAttributes).toEqual(["dg1", "biometrics"]);
  });

  it("sends what the admin chose, the BSN and redaction always explicit", () => {
    const spec = flowSpecFromDraft(
      draft({
        documentKinds: new Set(["passport"]),
        countryScope: "only",
        issuingCountries: ["NLD", "bel"],
        assuranceLevel: "substantial",
        bsnPolicy: "mask",
        blackOutBsn: false,
        blackOutPortrait: true,
        keepFacePhotos: true,
        alwaysReview: true,
        retentionSeconds: 3600,
        sessionTtlSeconds: 300,
      }),
    );
    expect(spec).toMatchObject({
      acceptedDocumentTypes: ["passport"],
      acceptedIssuingCountries: ["NLD", "BEL"],
      requiredAssuranceLevel: "substantial",
      bsnPolicy: "mask",
      blurBsn: false,
      blurPortrait: true,
      keepFacePhotos: true,
      alwaysReview: true,
      retentionOverrideSeconds: 3600,
      sessionTtlSeconds: 300,
    });
  });

  it("follows the org where the admin chose nothing", () => {
    const spec = flowSpecFromDraft(draft());
    expect(spec.retentionOverrideSeconds).toBeUndefined();
    expect(spec.sessionTtlSeconds).toBeUndefined();
    expect(spec.requiredAssuranceLevel).toBeUndefined();
    expect(spec.acceptedDocumentTypes).toEqual([]);
    expect(spec.acceptedIssuingCountries).toEqual([]);
  });

  it("leaves the BSN out, blacks it out and keeps no face photos in a new flow", () => {
    expect(flowSpecFromDraft(draft())).toMatchObject({
      bsnPolicy: "omit",
      blurBsn: true,
      keepFacePhotos: false,
    });
  });

  it("receives only the outcome in a new flow", () => {
    expect(emptyFlowDraft().requestedAttributes.size).toBe(0);
    expect(flowSpecFromDraft(draft()).requestedAttributes).toEqual([
      OUTCOME_ONLY,
    ]);
  });
});

describe("accepted documents", () => {
  const stored = {
    id: "f",
    version: 1,
    active: true,
    name: "F",
    steps: ["document_capture", "nfc_read"],
    createdAt: "2026-09-28T00:00:00Z",
    completable: true,
  };

  it("accepts any document with every kind ticked, as a new flow does", () => {
    expect(flowSpecFromDraft(draft()).acceptedDocumentTypes).toEqual([]);
  });

  it("names the kinds that are ticked, as the engine names them", () => {
    for (const kind of DOCUMENT_KINDS) {
      expect(
        flowSpecFromDraft(draft({ documentKinds: new Set([kind]) }))
          .acceptedDocumentTypes,
      ).toEqual([kind]);
    }
    expect(
      flowSpecFromDraft(
        draft({ documentKinds: new Set(["identity_card", "passport"]) }),
      ).acceptedDocumentTypes,
    ).toEqual(["passport", "identity_card"]);
  });

  it("refuses a flow that accepts no kind", () => {
    expect(flowDraftError(draft({ documentKinds: new Set() }))).toBe(
      "documentTypes",
    );
  });

  it("reads a stored list back as kinds and keeps a code no kind covers", () => {
    expect(draftFromFlow(stored).documentKinds).toEqual(
      new Set(DOCUMENT_KINDS),
    );
    const codes = draftFromFlow({
      ...stored,
      acceptedDocumentTypes: ["P", "I", "ID"],
    });
    expect(codes.documentKinds).toEqual(new Set(["passport", "identity_card"]));
    expect(codes.otherDocumentTypes).toEqual([]);
    const mixed = draftFromFlow({
      ...stored,
      acceptedDocumentTypes: ["P", "IR"],
    });
    expect(mixed.documentKinds).toEqual(new Set(["passport"]));
    expect(mixed.otherDocumentTypes).toEqual(["IR"]);
    const uppercased = draftFromFlow({
      ...stored,
      acceptedDocumentTypes: ["DRIVERS_LICENSE", "Residence_Permit"],
    });
    expect(uppercased.documentKinds).toEqual(
      new Set(["drivers_license", "residence_permit"]),
    );
  });

  it("sends a stored list unchanged while its kinds are ticked", () => {
    for (const types of [
      [],
      ["P", "I"],
      ["P", "ID", "IR"],
      ["DRIVERS_LICENSE"],
      [...DOCUMENT_KINDS],
    ]) {
      const unchanged = draftFromFlow({
        ...stored,
        acceptedDocumentTypes: types,
      });
      expect(flowSpecFromDraft(unchanged).acceptedDocumentTypes).toEqual(types);
    }
  });

  it("sends kinds once the kinds ticked change, keeping a code no kind covers", () => {
    const codes = draftFromFlow({
      ...stored,
      acceptedDocumentTypes: ["P", "I"],
    });
    const more = {
      ...codes,
      documentKinds: new Set([...codes.documentKinds, "residence_permit"]),
    } satisfies ProofingFlowDraft;
    expect(flowSpecFromDraft(more).acceptedDocumentTypes).toEqual([
      "passport",
      "identity_card",
      "residence_permit",
    ]);
    const mixed = draftFromFlow({
      ...stored,
      acceptedDocumentTypes: ["P", "IR"],
    });
    const withCards = {
      ...mixed,
      documentKinds: new Set([...mixed.documentKinds, "identity_card"]),
    } satisfies ProofingFlowDraft;
    expect(flowSpecFromDraft(withCards).acceptedDocumentTypes).toEqual([
      "passport",
      "identity_card",
      "IR",
    ]);
    // Every kind ticked is any document again.
    const every = { ...codes, documentKinds: new Set(DOCUMENT_KINDS) };
    expect(flowSpecFromDraft(every).acceptedDocumentTypes).toEqual([]);
  });
});

// The kinds the editor saves are the ones the proofing engine reads.
describe("document kinds mirror backend/internal/proofingengine", () => {
  it("saves every kind the engine names and no other", () => {
    const source = readFileSync(
      fileURLToPath(
        new URL(
          "../../../backend/internal/proofingengine/flow/flow.go",
          import.meta.url,
        ),
      ),
      "utf8",
    );
    const constant = (name: string): string | undefined =>
      new RegExp(`\\b${name}\\s*= "([a-z_]+)"`).exec(source)?.[1];
    const engine = [
      "DocumentKindPassport",
      "DocumentKindIdentityCard",
      "DocumentKindResidencePermit",
      "DocumentTypeDrivingLicence",
    ].map(constant);
    expect(new Set(engine)).toEqual(new Set(DOCUMENT_KINDS));
    expect(engine).toHaveLength(DOCUMENT_KINDS.length);
  });
});

describe("issuing countries", () => {
  it("sends none for any country, whatever was picked before", () => {
    const picked = draft({ issuingCountries: ["NLD"], countryScope: "any" });
    expect(flowSpecFromDraft(picked).acceptedIssuingCountries).toEqual([]);
  });

  it("needs a country once only some are accepted", () => {
    expect(
      flowDraftError(draft({ countryScope: "only", issuingCountries: [] })),
    ).toBe("issuingCountries");
    expect(
      flowDraftError(
        draft({ countryScope: "only", issuingCountries: ["NLD"] }),
      ),
    ).toBeNull();
  });

  it("reads a stored list as the chosen countries", () => {
    const flow = {
      id: "f",
      version: 1,
      active: true,
      name: "F",
      steps: ["nfc_read", "document_capture"],
      createdAt: "2026-09-28T00:00:00Z",
      completable: true,
    };
    expect(draftFromFlow(flow)).toMatchObject({
      countryScope: "any",
      issuingCountries: [],
    });
    expect(
      draftFromFlow({ ...flow, acceptedIssuingCountries: ["NLD", "BEL"] }),
    ).toMatchObject({
      countryScope: "only",
      issuingCountries: ["NLD", "BEL"],
    });
  });
});

describe("what a stored flow without a setting shows", () => {
  const flow = {
    id: "f",
    version: 1,
    active: true,
    name: "F",
    steps: ["nfc_read", "document_capture"],
    createdAt: "2026-09-28T00:00:00Z",
    completable: true,
  };

  it("shows what the engine does with it: the BSN left out, the face photos dropped, nothing blacked out", () => {
    expect(draftFromFlow(flow)).toMatchObject({
      bsnPolicy: "omit",
      blackOutBsn: false,
      keepFacePhotos: false,
      alwaysReview: false,
      retentionSeconds: 0,
      sessionTtlSeconds: 0,
    });
  });

  it("shows the portrait on its photos as it is now, whether or not it sets that", () => {
    const portrait = (set: Partial<ProofingFlowSpec>): boolean =>
      draftFromFlow({ ...flow, ...set }).blackOutPortrait;
    expect(portrait({})).toBe(true);
    expect(portrait({ keepFacePhotos: true })).toBe(false);
    expect(portrait({ keepFacePhotos: true, blurPortrait: true })).toBe(true);
    expect(portrait({ blurPortrait: false })).toBe(false);
  });

  it("shows what it sets", () => {
    expect(
      draftFromFlow({
        ...flow,
        bsnPolicy: "mask",
        blurBsn: true,
        keepFacePhotos: true,
        alwaysReview: true,
        retentionOverrideSeconds: 86_400,
        sessionTtlSeconds: 120,
      }),
    ).toMatchObject({
      bsnPolicy: "mask",
      blackOutBsn: true,
      keepFacePhotos: true,
      alwaysReview: true,
      retentionSeconds: 86_400,
      sessionTtlSeconds: 120,
    });
  });
});

describe("retentionChoices", () => {
  const day = 86_400;

  it("offers the org's retention and 1, 30 and 90 days", () => {
    expect(retentionChoices(0)).toEqual([0, day, 30 * day, 90 * day]);
    expect(retentionChoices(30 * day)).toEqual([0, day, 30 * day, 90 * day]);
  });

  it("keeps a retention of the flow's own as a choice, in order", () => {
    expect(retentionChoices(7 * day)).toEqual([
      0,
      day,
      7 * day,
      30 * day,
      90 * day,
    ]);
    expect(retentionChoices(3600)).toContain(3600);
  });

  it("counts whole days only", () => {
    expect(wholeDays(7 * day)).toBe(7);
    expect(wholeDays(3600)).toBeUndefined();
  });
});

describe("face provider", () => {
  it("sends the provider only with the face step, Regula by default", () => {
    expect(flowSpecFromDraft(draft({})).faceProvider).toBe("regula");
    expect(
      flowSpecFromDraft(
        draft({ faceProvider: "regula", faceVerification: false }),
      ).faceProvider,
    ).toBeUndefined();
  });

  it("round-trips from a stored version, Regula for none or unknown", () => {
    const stored = {
      id: "f",
      version: 1,
      active: true,
      name: "F",
      steps: ["face_verification"],
      createdAt: "2026-09-28T00:00:00Z",
      completable: false,
    };
    expect(
      draftFromFlow({ ...stored, faceProvider: "regula" }).faceProvider,
    ).toBe("regula");
    expect(
      draftFromFlow({ ...stored, faceProvider: "iris" }).faceProvider,
    ).toBe("regula");
    expect(
      draftFromFlow({ ...stored, faceProvider: "engine" }).faceProvider,
    ).toBe("regula");
    expect(draftFromFlow(stored).faceProvider).toBe("regula");
    expect(
      draftFromFlow({ ...stored, faceProvider: "idscan" }).faceProvider,
    ).toBe("idscan");
  });

  it("checks the face in the ID scan only with the document photo, liveness included", () => {
    const scanned = draft({
      documentPhoto: true,
      faceProvider: "idscan",
      liveness: false,
    });
    const spec = flowSpecFromDraft(scanned);
    expect(spec.faceProvider).toBe("idscan");
    expect(spec.requiredChecks).toContain("face.liveness");
    expect(
      flowSpecFromDraft({ ...scanned, documentPhoto: false }).faceProvider,
    ).toBe("regula");
  });
});

describe("app availability", () => {
  it("shows the service's answer on the flow, never its own reading", () => {
    expect(yiviAppAvailable({ yiviApp: true })).toBe(true);
    expect(yiviAppAvailable({})).toBe(false);
    expect(idemAppAvailable({ idemApp: true })).toBe(true);
    expect(idemAppAvailable({ idemApp: false })).toBe(false);
  });
});

describe("attributeAvailable", () => {
  it("follows the step that produces the data", () => {
    const chipOnly = draft({ faceVerification: false });
    expect(attributeAvailable(chipOnly, "dg1")).toBe(true);
    expect(attributeAvailable(chipOnly, "chip_checks")).toBe(true);
    expect(attributeAvailable(chipOnly, "selfie")).toBe(false);
    expect(attributeAvailable(chipOnly, "document_image")).toBe(false);
    const withPhoto = draft({ documentPhoto: true });
    expect(attributeAvailable(withPhoto, "document_image")).toBe(true);
    // The document photo alone reads the document and answers the age check.
    const photoOnly = draft({
      documentAndChip: false,
      documentPhoto: true,
      faceVerification: false,
    });
    expect(attributeAvailable(photoOnly, "dg1")).toBe(true);
    expect(attributeAvailable(photoOnly, "age_over")).toBe(true);
    expect(attributeAvailable(photoOnly, "chip_checks")).toBe(false);
    expect(attributeAvailable(photoOnly, "dg2")).toBe(false);
    expect(draftSteps(withPhoto)).toEqual([
      "document_capture",
      "document_photo",
      "nfc_read",
      "face_verification",
    ]);
    expect(
      draftSteps(draft({ documentAndChip: false, faceVerification: false })),
    ).toEqual([]);
  });
});

describe("draftFromFlow", () => {
  it("round-trips a stored version and keeps settings the editor does not show", () => {
    const flow: ProofingFlow = {
      id: "f1",
      version: 2,
      active: true,
      name: "Passport + face",
      steps: ["document_capture", "nfc_read", "face_verification"],
      requestedAttributes: ["dg1", "selfie"],
      requiredChecks: ["nfc.passive_auth", "face.match"],
      checkThresholds: { "face.match": 0.8 },
      requiredAssuranceLevel: "substantial",
      bsnPolicy: "omit",
      keepFacePhotos: false,
      retentionOverrideSeconds: 86_400,
      assuranceTiers: [{ level: "low", minPercent: 0 }],
      legalBasis: "consent",
      createdAt: "2026-09-24T10:00:00Z",
      completable: true,
      allowed: true,
      default: true,
    };
    const edited = draftFromFlow(flow);
    expect(edited).toMatchObject({
      documentAndChip: true,
      faceVerification: true,
      // Not stored, but substantial needs them: they are ticked, and locked.
      chipAuthentication: true,
      liveness: true,
      faceMatchThreshold: 0.8,
      assuranceLevel: "substantial",
      bsnPolicy: "omit",
      keepFacePhotos: false,
      blackOutBsn: false,
      retentionSeconds: 86_400,
    });
    expect(flowSpecFromDraft(edited)).toMatchObject({
      requestedAttributes: ["dg1", "selfie"],
      assuranceTiers: [{ level: "low", minPercent: 0 }],
      legalBasis: "consent",
    });
  });
});

describe("assurance level", () => {
  const chipOnly = draft({ faceVerification: false });

  it("ticks what the level needs and leaves the rest as it was", () => {
    const low = withAssuranceLevel(chipOnly, "low");
    expect(low).toMatchObject({
      assuranceLevel: "low",
      documentAndChip: true,
      faceVerification: false,
      chipAuthentication: false,
    });
    const substantial = withAssuranceLevel(low, "substantial");
    expect(substantial).toMatchObject({
      assuranceLevel: "substantial",
      documentAndChip: true,
      chipAuthentication: true,
      faceVerification: true,
      liveness: true,
      faceProvider: "regula",
    });
    expect(reachesAssuranceLevel(substantial)).toBe(true);
    // Back down, what Substantial ticked stays ticked, now free to change.
    const back = withAssuranceLevel(substantial, "low");
    expect(back.faceVerification).toBe(true);
    expect(lockedByLevel(back, "faceVerification")).toBe(false);
  });

  it("locks what the level needs: the chip read for Low, more for Substantial", () => {
    const locked = (level: "" | "low" | "substantial") =>
      (
        [
          "documentAndChip",
          "chipAuthentication",
          "faceVerification",
          "liveness",
        ] as const
      ).filter((setting) =>
        lockedByLevel(withAssuranceLevel(draft(), level), setting),
      );
    expect(locked("")).toEqual([]);
    expect(locked("low")).toEqual(["documentAndChip"]);
    expect(locked("substantial")).toEqual([
      "documentAndChip",
      "chipAuthentication",
      "faceVerification",
      "liveness",
    ]);
  });

  it("sends the level with what it needs", () => {
    expect(
      flowSpecFromDraft(withAssuranceLevel(chipOnly, "substantial")),
    ).toMatchObject({
      steps: ["document_capture", "nfc_read", "face_verification"],
      requiredChecks: [
        "nfc.passive_auth",
        "nfc.chip_auth",
        "face.match",
        "face.liveness",
      ],
      requiredAssuranceLevel: "substantial",
    });
  });

  it("still refuses a draft that cannot reach its level", () => {
    const short = { ...chipOnly, assuranceLevel: "substantial" as const };
    expect(reachesAssuranceLevel(short)).toBe(false);
    expect(flowDraftError(short)).toBe("assuranceLevel");
    expect(
      flowDraftError(draft({ documentAndChip: false, assuranceLevel: "low" })),
    ).toBe("assuranceLevel");
  });

  it("accepts a draft configured for more than its level requires", () => {
    const full = draft({
      chipAuthentication: true,
      liveness: true,
      faceProvider: "regula",
    });
    expect(flowDraftError({ ...full, assuranceLevel: "low" })).toBeNull();
    expect(
      flowDraftError({ ...full, assuranceLevel: "substantial" }),
    ).toBeNull();
  });

  it("needs nothing without a level", () => {
    expect(reachesAssuranceLevel(draft({ documentAndChip: false }))).toBe(true);
  });
});

describe("ageOverFact", () => {
  it("shows the age check's answer, and nothing without one", () => {
    expect(ageOverFact({ ageOver: { age: 18, over: true } }, t)).toEqual({
      label: "18 or older",
      value: "Yes",
    });
    expect(ageOverFact({ ageOver: { age: 21, over: false } }, t)?.value).toBe(
      "No",
    );
    expect(ageOverFact({}, t)).toBeUndefined();
    expect(ageOverFact(undefined, t)).toBeUndefined();
  });
});

describe("registeredFacts", () => {
  it("shows the BSN row only for a flow that asked for it", () => {
    expect(registeredFacts({ bsn: "******333" }, t)).toEqual([
      { label: "BSN", value: "******333" },
    ]);
    // Asked for, but none got: the row shows, empty.
    expect(registeredFacts({ bsn: null }, t)).toEqual([
      { label: "BSN", value: "—" },
    ]);
    expect(registeredFacts({}, t)).toEqual([]);
    expect(registeredFacts(undefined, t)).toEqual([]);
  });
});

describe("scanDocumentKinds", () => {
  it("names the flow's documents, or every kind when it takes any", () => {
    expect(scanDocumentKinds(["drivers_license"])).toEqual(["drivers_license"]);
    expect(scanDocumentKinds([])).toEqual([
      "passport",
      "identity_card",
      "residence_permit",
      "drivers_license",
    ]);
    expect(
      scanDocuments({ acceptedDocumentTypes: ["personal_data", "passport"] }),
    ).toEqual(["passport"]);
  });
});

describe("dutchNationalityLabel", () => {
  it("names DigiD's answer, and nothing without one", () => {
    expect(dutchNationalityLabel({ dutchNationality: true }, t)).toBe("Dutch");
    expect(dutchNationalityLabel({ dutchNationality: false }, t)).toBe(
      "Not Dutch",
    );
    expect(dutchNationalityLabel({}, t)).toBeUndefined();
  });
});

describe("ageOverChoices", () => {
  it("offers the usual ages, plus a saved one that is not among them", () => {
    expect(ageOverChoices(draft({ ageOver: "18" }))).toEqual([
      12, 16, 18, 21, 65,
    ]);
    expect(ageOverChoices(draft({ ageOver: "17" }))).toEqual([
      12, 16, 17, 18, 21, 65,
    ]);
  });
});

describe("attribute reasons", () => {
  // A draft with every item ticked, explained in both languages: a new flow
  // starts with none ticked.
  const ticked = (patch: Partial<ProofingFlowDraft> = {}): ProofingFlowDraft =>
    draft({ requestedAttributes: EVERY_ATTRIBUTE, ...patch });
  const chipOnly = ticked({ faceVerification: false });
  const bare = (patch: Partial<ProofingFlowDraft> = {}): ProofingFlowDraft =>
    ticked({ attributeReasons: {}, ...patch });

  it("asks a new flow no reason until it collects an item, then one for each", () => {
    const fresh = { ...emptyFlowDraft(), name: "F" };
    expect(flowDraftError(fresh)).toBeNull();
    expect(
      flowDraftError({ ...fresh, requestedAttributes: EVERY_ATTRIBUTE }),
    ).toBe("reasons");
  });

  it("wants each collected item explained in every language the page offers", () => {
    expect(flowDraftError(bare(), false, ["en", "nl"])).toBe("reasons");
    expect(flowDraftError(ticked(), false, ["en", "nl"])).toBeNull();

    const dutchMissing = ticked({
      attributeReasons: {
        ...EXPLAINED,
        dg1: { en: "To check your age." },
      },
    });
    expect(flowDraftError(dutchMissing, false, ["en", "nl"])).toBe("reasons");
    expect(flowDraftError(dutchMissing, false, ["en"])).toBeNull();
  });

  it("counts a blank reason as none", () => {
    const blank = ticked({
      attributeReasons: {
        ...EXPLAINED,
        dg1: { en: "  ", nl: "Om te controleren." },
      },
    });
    expect(flowDraftError(blank, false, ["en", "nl"])).toBe("reasons");
    expect(draftReason(blank, "dg1", "en")).toBe("");
  });

  it("asks nothing for an item that is not collected", () => {
    const outcomeOnly = bare({ requestedAttributes: new Set() });
    expect(flowDraftError(outcomeOnly, false, ["en", "nl"])).toBeNull();

    // Selfie stays ticked while its step is off, and is not collected.
    const stepOff = ticked({
      faceVerification: false,
      attributeReasons: { ...EXPLAINED, selfie: {}, biometrics: {} },
    });
    expect(flowDraftError(stepOff, false, ["en", "nl"])).toBeNull();
  });

  it("lists the data a draft collects in the editor's order", () => {
    expect(collectedAttributes(chipOnly)).toEqual([
      "dg1",
      "chip_checks",
      "dg11",
      "dg2",
    ]);
    expect(
      collectedAttributes(bare({ requestedAttributes: new Set() })),
    ).toEqual([]);
  });

  it("sends the trimmed reasons of the collected items only", () => {
    const spec = flowSpecFromDraft(
      ticked({
        faceVerification: false,
        attributeReasons: {
          ...EXPLAINED,
          dg1: { en: "  To check your age. ", nl: "Om je leeftijd te zien." },
        },
      }),
    );
    expect(spec.attributeReasons).toEqual({
      dg1: { en: "To check your age.", nl: "Om je leeftijd te zien." },
      chip_checks: EXPLAINED.chip_checks,
      dg11: EXPLAINED.dg11,
      dg2: EXPLAINED.dg2,
    });
  });

  it("asks the age check for its reason too, and shows it to the person", () => {
    const ageCheck = new Set(["dg1", "age_over"]);
    const halfExplained = draft({
      requestedAttributes: ageCheck,
      attributeReasons: {
        ...EXPLAINED,
        age_over: { en: "To check your age." },
      },
    });
    expect(collectedAttributes(halfExplained)).toEqual(["dg1", "age_over"]);
    expect(flowDraftError(halfExplained, false, ["en", "nl"])).toBe("reasons");
    expect(
      missingReasonLocales(halfExplained, "age_over", ["en", "nl"]),
    ).toEqual(["nl"]);

    const explained = draft({ requestedAttributes: ageCheck });
    expect(flowDraftError(explained, false, ["en", "nl"])).toBeNull();
    expect(flowSpecFromDraft(explained).attributeReasons?.age_over).toEqual(
      EXPLAINED.age_over,
    );
    // The overview lists the age check, its "Why" line under it.
    expect(isRequestedAttribute("age_over")).toBe(true);
  });

  it("sends none for a flow that collects nothing", () => {
    const spec = flowSpecFromDraft(ticked({ requestedAttributes: new Set() }));
    expect(spec.requestedAttributes).toEqual([OUTCOME_ONLY]);
    expect(spec).not.toHaveProperty("attributeReasons");
  });

  it("starts from the reasons a flow has, and from none for one saved before", () => {
    const flow = {
      id: "f",
      version: 1,
      active: true,
      name: "F",
      steps: ["nfc_read", "document_capture"],
      requestedAttributes: ["dg1"],
      createdAt: "2026-09-28T00:00:00Z",
      completable: true,
    };
    expect(draftFromFlow(flow).attributeReasons).toEqual({});
    expect(flowDraftError(draftFromFlow(flow), false, ["en", "nl"])).toBe(
      "reasons",
    );

    const explained = { ...flow, attributeReasons: { dg1: EXPLAINED.dg1 } };
    expect(draftFromFlow(explained).attributeReasons).toEqual({
      dg1: EXPLAINED.dg1,
    });
    expect(
      flowDraftError(draftFromFlow(explained), false, ["en", "nl"]),
    ).toBeNull();
  });

  it("names the language a reason is missing in", () => {
    const englishMissing = ticked({
      attributeReasons: {
        ...EXPLAINED,
        dg1: { nl: "Om je leeftijd te zien." },
      },
    });
    expect(missingReasonLocales(englishMissing, "dg1", ["en", "nl"])).toEqual([
      "en",
    ]);
    expect(missingReasonLocales(englishMissing, "dg1", ["nl"])).toEqual([]);
    expect(missingReasonLocales(bare(), "dg1", ["en", "nl"])).toEqual([
      "en",
      "nl",
    ]);
  });

  it("keeps a hosted page from offering a language without reasons", () => {
    const flow = {
      requestedAttributes: ["dg1", "chip_checks"],
      attributeReasons: {
        dg1: { en: "To check your age.", nl: "Om je leeftijd te zien." },
        chip_checks: { en: "To make sure your document is real." },
      },
    };
    expect(localesWithoutReasons(flow, ["en"])).toEqual([]);
    expect(localesWithoutReasons(flow, ["en", "nl"])).toEqual(["nl"]);
    // No languages named is every one.
    expect(localesWithoutReasons(flow, [])).toEqual(["nl"]);
    expect(
      localesWithoutReasons(
        {
          requestedAttributes: [OUTCOME_ONLY],
          attributeReasons: flow.attributeReasons,
        },
        ["en", "nl"],
      ),
    ).toEqual([]);
  });

  // #329's open point: a version saved before reasons gives none, and its
  // page may offer any language (without a "Why" line).
  it("lets a version from before reasons offer any language", () => {
    expect(
      localesWithoutReasons({ requestedAttributes: ["dg1"] }, ["en", "nl"]),
    ).toEqual([]);
    expect(
      localesWithoutReasons(
        { requestedAttributes: ["dg1"], attributeReasons: {} },
        ["en", "nl"],
      ),
    ).toEqual([]);
  });

  it("reads the reason in the page's language and never another", () => {
    const reasons = { en: "To check your age.", nl: "Om je leeftijd te zien." };
    expect(reasonIn(reasons, "nl")).toBe(reasons.nl);
    expect(reasonIn(reasons, "nl-NL")).toBe(reasons.nl);
    expect(reasonIn(reasons, "EN")).toBe(reasons.en);
    expect(reasonIn({ en: "To check your age." }, "nl")).toBeUndefined();
    expect(reasonIn({ nl: "  " }, "nl")).toBeUndefined();
    expect(reasonIn(undefined, "en")).toBeUndefined();
  });
});

// The longest reason the editor takes is the one the backend accepts.
describe("attribute reason bound mirrors backend/internal/proofing", () => {
  it("allows reasons as long as the backend does", () => {
    const source = readFileSync(
      fileURLToPath(
        new URL(
          "../../../backend/internal/proofing/flow_reasons.go",
          import.meta.url,
        ),
      ),
      "utf8",
    );
    const found = /maxAttributeReasonLength\s*=\s*(\d+)/.exec(source);
    expect(found, "maxAttributeReasonLength is declared").not.toBeNull();
    expect(MAX_ATTRIBUTE_REASON_CHARS).toBe(Number(found![1]));
  });
});

describe("flowDraftError", () => {
  it("needs a whole minimum age with the age check", () => {
    const age = (ageOver: string) =>
      draft({ requestedAttributes: new Set(["age_over"]), ageOver });

    expect(flowDraftError(age("18"))).toBeNull();
    for (const bad of ["", "0", "17.5", "121"]) {
      expect(flowDraftError(age(bad))).toBe("ageOver");
    }

    expect(
      flowDraftError(
        draft({ requestedAttributes: new Set(["dg1"]), ageOver: "" }),
      ),
    ).toBeNull();
  });

  it("points at the field to fix", () => {
    expect(flowDraftError(draft())).toBeNull();
    expect(flowDraftError(draft({ name: " " }))).toBe("name");
    expect(
      flowDraftError(draft({ countryScope: "only", issuingCountries: [] })),
    ).toBe("issuingCountries");
    expect(
      flowDraftError(
        draft({ documentAndChip: false, faceVerification: false }),
      ),
    ).toBe("steps");
    expect(flowDraftError(draft({ faceMatchThreshold: 1.5 }))).toBe(
      "faceMatchThreshold",
    );
  });
});

describe("identity for diplomas", () => {
  it("is needed by required diplomas", () => {
    expect(identityRequired("off")).toBe(false);
    expect(identityRequired("required")).toBe(true);
    expect(identityRequired("off", "off")).toBe(false);
    expect(identityRequired("off", "required")).toBe(true);
  });

  it("is needed by a required VOG, matched against the chip's name", () => {
    expect(identityRequired("off", "off", "off")).toBe(false);
    expect(identityRequired("off", "off", "required")).toBe(true);
  });

  it("refuses a draft that drops the name and date of birth when needed", () => {
    const noDocumentData = draft({ requestedAttributes: new Set(["dg2"]) });
    expect(flowDraftError(noDocumentData)).toBeNull();
    expect(flowDraftError(noDocumentData, true)).toBe("identity");
    expect(
      flowDraftError(draft({ requestedAttributes: new Set(["dg1"]) }), true),
    ).toBeNull();
    // Without the document scan there is no document data to read.
    expect(
      flowDraftError(
        draft({ documentAndChip: false, faceVerification: true }),
        true,
      ),
    ).toBe("identity");
  });

  it("does not count the document data next to the age check", () => {
    const ageCheck = draft({
      requestedAttributes: new Set(["dg1", "age_over"]),
    });
    expect(flowDraftError(ageCheck)).toBeNull();
    expect(flowDraftError(ageCheck, true)).toBe("identity");
  });

  it("ticks the document data and unticks the age check when needed", () => {
    const needed = withIdentity(
      draft({ requestedAttributes: new Set(["age_over", "chip_checks"]) }),
    );
    expect([...needed.requestedAttributes].sort()).toEqual([
      "chip_checks",
      "dg1",
    ]);
    expect(flowDraftError(needed, true)).toBeNull();
  });
});

describe("face match threshold", () => {
  const withThreshold = (
    level: "" | "low" | "substantial",
    faceMatchThreshold: number | null,
  ) => withAssuranceLevel(draft({ faceMatchThreshold }), level);

  it("floors only Substantial", () => {
    expect(faceMatchFloor("")).toBe(0);
    expect(faceMatchFloor("low")).toBe(0);
    expect(faceMatchFloor("substantial")).toBe(SUBSTANTIAL_FACE_MATCH_FLOOR);
  });

  it("shows the recommended minimum while the flow sets none", () => {
    expect(faceMatchValue(draft())).toBe(FACE_MATCH_RECOMMENDED);
    expect(faceMatchValue(draft({ faceMatchThreshold: 0.4 }))).toBe(0.4);
    expect(faceMatchValue(draft({ faceMatchThreshold: 0 }))).toBe(0);
  });

  it("shows ID Scan's own minimum for a selfie in the browser", () => {
    const browser = draft({
      documentPhoto: true,
      faceVerification: true,
      faceProvider: "idscan",
    });
    expect(faceMatchValue(browser)).toBe(FACE_MATCH_ID_SCAN);
    expect(faceMatchValue({ ...browser, faceMatchThreshold: 0.4 })).toBe(0.4);
  });

  it("lifts a threshold under the floor when Substantial is picked", () => {
    expect(withThreshold("substantial", 0.6).faceMatchThreshold).toBe(0.75);
    expect(withThreshold("substantial", 0).faceMatchThreshold).toBe(0.75);
  });

  it("keeps a threshold the level allows, and none", () => {
    expect(withThreshold("substantial", 0.9).faceMatchThreshold).toBe(0.9);
    expect(withThreshold("substantial", 0.75).faceMatchThreshold).toBe(0.75);
    expect(withThreshold("substantial", null).faceMatchThreshold).toBeNull();
    expect(withThreshold("low", 0.6).faceMatchThreshold).toBe(0.6);
    expect(withThreshold("", 0).faceMatchThreshold).toBe(0);
  });

  it("writes a threshold with two decimals in the reader's language", () => {
    expect(formatFaceMatch(0.75, "en")).toBe("0.75");
    expect(formatFaceMatch(0.5, "en")).toBe("0.50");
    expect(formatFaceMatch(1, "en")).toBe("1.00");
    expect(formatFaceMatch(0, "en")).toBe("0");
    expect(formatFaceMatch(0.75, "nl")).toBe("0,75");
  });

  it("keeps a lifted threshold when the level drops", () => {
    const substantial = withThreshold("substantial", 0.6);
    expect(withAssuranceLevel(substantial, "low").faceMatchThreshold).toBe(
      0.75,
    );
  });

  it("refuses a threshold under the level's floor or off the scale", () => {
    const substantial = (faceMatchThreshold: number) =>
      flowDraftError({
        ...withAssuranceLevel(draft(), "substantial"),
        faceMatchThreshold,
      });
    expect(substantial(0.74)).toBe("faceMatchThreshold");
    expect(substantial(0.75)).toBeNull();
    expect(substantial(1)).toBeNull();
    expect(substantial(1.01)).toBe("faceMatchThreshold");
    expect(flowDraftError(draft({ faceMatchThreshold: 0 }))).toBeNull();
    expect(flowDraftError(draft({ faceMatchThreshold: -0.1 }))).toBe(
      "faceMatchThreshold",
    );
    expect(flowDraftError(draft({ faceMatchThreshold: NaN }))).toBe(
      "faceMatchThreshold",
    );
  });

  it("sends the threshold only for a flow that matches a face", () => {
    const sent = (patch: Partial<ProofingFlowDraft>) =>
      flowSpecFromDraft(draft(patch)).checkThresholds;
    expect(sent({ faceMatchThreshold: 0.6 })).toEqual({ "face.match": 0.6 });
    expect(sent({ faceMatchThreshold: 0 })).toEqual({ "face.match": 0 });
    expect(sent({ faceMatchThreshold: null })).toBeUndefined();
    expect(
      sent({ faceMatchThreshold: 0.6, faceVerification: false }),
    ).toBeUndefined();
  });

  it("starts from a stored threshold, lifted to what the level allows", () => {
    const stored = (level: string, threshold: number) =>
      draftFromFlow({
        id: "f1",
        version: 1,
        active: true,
        name: "Flow",
        steps: ["document_capture", "nfc_read", "face_verification"],
        requiredChecks: ["nfc.passive_auth", "face.match"],
        requiredAssuranceLevel: level,
        checkThresholds: { "face.match": threshold },
        createdAt: "2026-09-24T10:00:00Z",
        completable: true,
      }).faceMatchThreshold;
    expect(stored("", 0.6)).toBe(0.6);
    expect(stored("substantial", 0.6)).toBe(0.75);
    expect(stored("substantial", 0.85)).toBe(0.85);
  });
});

describe("sendableFlows", () => {
  const flow = (id: string, allowed: boolean, isDefault = false) => ({
    id,
    allowed,
    default: isDefault,
  });

  it("offers only allowed flows and starts on the admin's default", () => {
    const { sendable, initial } = sendableFlows([
      flow("a", true),
      flow("b", false),
      flow("c", true, true),
    ]);
    expect(sendable.map((f) => f.id)).toEqual(["a", "c"]);
    expect(initial?.id).toBe("c");
  });

  it("falls back to the first allowed flow without a listed default", () => {
    expect(sendableFlows([flow("a", false), flow("b", true)]).initial?.id).toBe(
      "b",
    );
    expect(sendableFlows([flow("a", false)]).initial).toBeUndefined();
  });
});

describe("externalFlows", () => {
  it("offers the flows that can be finished and starts on the org's default", () => {
    const { sendable, initial } = externalFlows([
      { id: "a", completable: false, default: false },
      { id: "b", completable: true, default: false },
      { id: "c", completable: true, default: true },
    ]);
    expect(sendable.map((f) => f.id)).toEqual(["b", "c"]);
    expect(initial?.id).toBe("c");
  });

  it("starts on the first flow when the default cannot be finished", () => {
    const { initial } = externalFlows([
      { id: "a", completable: true, default: false },
      { id: "b", completable: false, default: true },
    ]);
    expect(initial?.id).toBe("a");
  });
});

describe("editedFlowSelection", () => {
  const flows = [{ id: "a" }, { id: "b" }, { id: "c" }];
  const saved = { flowIds: ["a", "c"], defaultFlowId: "c" };

  it("is clean when it matches the saved selection", () => {
    const { selection, dirty } = editedFlowSelection(
      flows,
      new Set(["c", "a"]),
      "c",
      saved,
    );
    expect(selection).toEqual({ flowIds: ["a", "c"], defaultFlowId: "c" });
    expect(dirty).toBe(false);
  });

  it("keeps a default that members may not use", () => {
    const { selection, dirty } = editedFlowSelection(
      flows,
      new Set(["a", "c"]),
      "b",
      saved,
    );
    expect(selection).toEqual({ flowIds: ["a", "c"], defaultFlowId: "b" });
    expect(dirty).toBe(true);
  });

  it("has no default once the default is no longer a listed flow", () => {
    const { selection, dirty } = editedFlowSelection(
      flows,
      new Set(["a"]),
      "gone",
      saved,
    );
    expect(selection).toEqual({ flowIds: ["a"], defaultFlowId: "" });
    expect(dirty).toBe(true);
  });

  it("has no flows when nothing is ticked", () => {
    expect(editedFlowSelection(flows, new Set(), "c", saved).selection).toEqual(
      { flowIds: [], defaultFlowId: "c" },
    );
  });
});

describe("requestSubject", () => {
  const email = "anna@example.org";

  it("names a subject by the given name, then the verified one, then the address", () => {
    expect(
      requestSubject({ subjectName: "Anna", subjectEmail: email }).name,
    ).toBe("Anna");
    expect(
      requestSubject({
        subjectName: " ",
        subjectEmail: email,
        proofedName: "Anna Jansen",
      }),
    ).toEqual({ name: "Anna Jansen", verifiedAs: undefined });
    expect(requestSubject({ subjectName: "", subjectEmail: email }).name).toBe(
      email,
    );
  });

  it("adds the verified name when it differs from the given one", () => {
    expect(
      requestSubject({
        subjectName: "Anna",
        subjectEmail: email,
        proofedName: "Anna Maria Jansen",
      }).verifiedAs,
    ).toBe("Anna Maria Jansen");
  });
});

describe("proofing status", () => {
  it("keeps polling only statuses the service may still change", () => {
    expect(isProofingLive("in_progress")).toBe(true);
    expect(isProofingLive("needs_review")).toBe(false);
    expect(isProofingLive("approved")).toBe(false);
    expect(isProofingLive("expired")).toBe(false);
  });

  it("re-reads a session in review until it is decided or gone", () => {
    expect(reviewPollContinues({ status: "needs_review" }, null)).toBe(true);
    expect(reviewPollContinues({ status: "rejected" }, null)).toBe(false);
    expect(reviewPollContinues(undefined, null)).toBe(false);
    expect(
      reviewPollContinues(
        { status: "needs_review" },
        new ApiError(404, "", "/api/v1/x", null),
      ),
    ).toBe(false);
  });

  it("labels known statuses and passes an unknown one through", () => {
    expect(proofingStatusLabel("needs_review", t)).toBe("Needs review");
    expect(proofingStatusLabel("something_new", t)).toBe("something_new");
  });
});

describe("proofingRejectionReason", () => {
  it("says a declined erasure is kept by law", () => {
    const reason = proofingRejectionReason("LEGAL_RETENTION", t);
    expect(reason).toBe(t("identityProofing.rejectionReasons.legalRetention"));
    expect(reason).not.toBe("LEGAL_RETENTION");
  });

  it("shows a code it does not know with its code", () => {
    expect(proofingRejectionReason("SOMETHING_NEW", t)).toBe(
      "the check did not pass (SOMETHING_NEW)",
    );
  });
});

describe("proofingErrorMessage", () => {
  it("shows the proofing service's own reason for a refused flow", () => {
    const err = apiError(
      422,
      "rejected_by_provider",
      "flow: nfc_read requires nfc.passive_auth",
    );
    expect(proofingErrorMessage(err, t)).toBe(
      "flow: nfc_read requires nfc.passive_auth",
    );
  });

  it("says the Idem app still holds the session", () => {
    expect(
      proofingErrorMessage(apiError(409, "device_active", "internal"), t),
    ).toBe(t("identityProofing.errors.deviceActive"));
  });

  it("maps known codes to their own copy", () => {
    expect(
      proofingErrorMessage(apiError(422, "flow_not_allowed", "internal"), t),
    ).toBe(t("identityProofing.errors.flowNotAllowed"));
  });

  it.each([
    [422, "no_default_flow", "noDefaultFlow"],
    [404, "api_key_not_found", "apiKeyNotFound"],
    [404, "session_not_found", "sessionNotFound"],
    [409, "not_under_review", "notUnderReview"],
    [409, "address_not_under_review", "addressNotUnderReview"],
    [422, "reference_photo_required", "referencePhotoRequired"],
    [404, "organization_not_found", "organizationNotFound"],
    [404, "webhook_not_found", "webhookNotFound"],
    [409, "link_started", "linkStarted"],
    [422, "address_not_found", "addressNotFound"],
    [409, "legal_retention", "legalRetention"],
    [400, "reasons_missing", "reasonsMissing"],
    [422, "employment_needs_page", "employmentNeedsPage"],
    [409, "employment_closed", "employmentClosed"],
    [409, "employment_not_asked", "employmentNotAsked"],
    [409, "no_employment_checker", "noEmploymentChecker"],
    [409, "no_diploma_checker", "noDiplomaChecker"],
    [503, "seal_check_unavailable", "sealCheckUnavailable"],
  ] as const)("maps %i %s to its own copy", (status, code, key) => {
    const copy = t(`identityProofing.errors.${key}`);
    expect(copy).not.toBe(`identityProofing.errors.${key}`);
    expect(proofingErrorMessage(apiError(status, code, "internal"), t)).toBe(
      copy,
    );
  });

  it("falls back to generic copy for anything else", () => {
    expect(proofingErrorMessage(new Error("boom"), t)).toBe(
      t("identityProofing.errors.generic"),
    );
  });
});

describe("addressLookup", () => {
  it.each([
    ["1015 CP", "12", { postalCode: "1015CP", houseNumber: "12" }],
    [" 1015cp ", "12a", { postalCode: "1015CP", houseNumber: "12" }],
    ["1015 C", "12", null],
    ["0123 AB", "12", null],
    ["1000", "16", null],
    ["1015 CP", "", null],
    ["1015 CP", "A", null],
  ] as const)("looks %s %s up as %o", (postalCode, houseNumber, want) => {
    expect(addressLookup(postalCode, houseNumber)).toEqual(want);
  });
});

describe("matchingAddress", () => {
  const at = (houseNumber: string) => ({
    street: "Keizersgracht",
    houseNumber,
    postalCode: "1015 CP",
    city: "Amsterdam",
  });
  const found = [at("12"), at("12A"), at("12-2")];

  it.each([
    ["12", "12"],
    ["12 a", "12A"],
    ["12a", "12A"],
    ["12 2", "12-2"],
  ])("matches %s to %s", (typed, want) => {
    expect(matchingAddress(found, typed)?.houseNumber).toBe(want);
  });

  it("matches no address the number lacks", () => {
    expect(matchingAddress(found, "12B")).toBeUndefined();
  });
});

describe("addressVerificationNote", () => {
  it.each([
    ["verified", "verified"],
    ["unchecked", "unchecked"],
    ["unsupported", "unsupported"],
    ["registered", "registered"],
    ["registered_mismatch", "registeredMismatch"],
    [undefined, "declared"],
  ] as const)("says how a %s address was checked", (verification, key) => {
    const copy = t(`identityProofing.sessions.address.${key}`);
    expect(copy).not.toBe(`identityProofing.sessions.address.${key}`);
    expect(addressVerificationNote(verification, t)).toBe(copy);
  });
});

describe("proofing stats", () => {
  const row = (
    flowId: string,
    sessions: number,
    approved: number,
  ): {
    flowId: string;
    sessions: number;
    approved: number;
    rejected: number;
    needsReview: number;
    expired: number;
    cancelled: number;
  } => ({
    flowId,
    sessions,
    approved,
    rejected: 1,
    needsReview: 0,
    expired: 1,
    cancelled: 1,
  });
  const rows = [row("f1", 10, 6), row("f2", 4, 2), row("f1", 5, 3)];

  it("sums every row", () => {
    expect(sumProofingStats(rows)).toEqual({
      sessions: 19,
      approved: 11,
      rejected: 3,
      needsReview: 0,
      expired: 3,
      cancelled: 3,
    });
    expect(sumProofingStats([]).sessions).toBe(0);
  });

  it("groups per flow", () => {
    const perFlow = proofingStatsBy(rows, (r) => r.flowId);
    expect([...perFlow.keys()]).toEqual(["f1", "f2"]);
    expect(perFlow.get("f1")?.sessions).toBe(15);
    expect(perFlow.get("f2")?.approved).toBe(2);
    expect(perFlow.has("f3")).toBe(false);
  });
});

describe("requestFlows", () => {
  it("lists each flow once, by name", () => {
    expect(
      requestFlows([
        { flowId: "b", flowName: "Ticket check" },
        { flowId: "a", flowName: "Age check" },
        { flowId: "b", flowName: "Ticket check" },
      ]),
    ).toEqual([
      { id: "a", name: "Age check" },
      { id: "b", name: "Ticket check" },
    ]);
    expect(requestFlows([])).toEqual([]);
  });

  it("names a renamed flow by its newest request", () => {
    expect(
      requestFlows([
        { flowId: "a", flowName: "Age check 2026" },
        { flowId: "a", flowName: "Age check" },
      ]),
    ).toEqual([{ id: "a", name: "Age check 2026" }]);
  });
});

describe("listedCount", () => {
  const full = Array.from({ length: MAX_LISTED_REQUESTS }, () => ({}));

  it("reads a list as long as one read returns as possibly cut off", () => {
    expect(requestListCapped(full)).toBe(true);
    expect(requestListCapped(full.slice(1))).toBe(false);
    expect(requestListCapped([])).toBe(false);
  });

  it("shows a count from a cut-off list as at least that many", () => {
    expect(listedCount(MAX_LISTED_REQUESTS, true, t)).toBe("200+");
    expect(listedCount(12, true, t)).toBe("12+");
    expect(listedCount(12, false, t)).toBe("12");
    expect(listedCount(0, false, t)).toBe("0");
  });

  it("shows it so in Dutch too", () => {
    const nl = i18n.getFixedT("nl");
    expect(listedCount(MAX_LISTED_REQUESTS, true, nl)).toBe("200+");
    expect(listedCount(12, false, nl)).toBe("12");
  });
});

describe("peopleRetentionOf", () => {
  const flows = [{ id: "a" }, { id: "b" }];

  it("states the org's retention across every flow", () => {
    expect(peopleRetentionOf("", flows)).toEqual({ kind: "org" });
    expect(peopleRetentionOf("", undefined)).toEqual({ kind: "org" });
  });

  it("states the picked flow's retention", () => {
    expect(peopleRetentionOf("b", flows)).toEqual({
      kind: "flow",
      flow: { id: "b" },
    });
  });

  it("states none for a picked flow the caller cannot read", () => {
    expect(peopleRetentionOf("c", flows)).toEqual({ kind: "unknown" });
    expect(peopleRetentionOf("a", undefined)).toEqual({ kind: "unknown" });
  });
});

describe("flowPurgeDays", () => {
  const org = { dataRetentionDays: 30 };

  it("purges after the org's retention unless the flow sets its own", () => {
    expect(flowPurgeDays({}, org)).toBe(30);
    expect(flowPurgeDays({ retentionOverrideSeconds: 0 }, org)).toBe(30);
    expect(flowPurgeDays({ retentionOverrideSeconds: 7 * 86_400 }, org)).toBe(
      7,
    );
  });

  it("rounds a part of a day up", () => {
    expect(flowPurgeDays({ retentionOverrideSeconds: 86_401 }, org)).toBe(2);
  });
});

describe("stepAsked", () => {
  it("asks a step that is required or always reviewed", () => {
    expect(stepAsked("required")).toBe(true);
    expect(stepAsked("always_review")).toBe(true);
    expect(stepAsked("off")).toBe(false);
    expect(stepAsked(undefined)).toBe(false);
  });
});

describe("flowStepLabels", () => {
  it("names each step in the order given", () => {
    expect(
      flowStepLabels(
        { steps: ["document_capture", "nfc_read", "face_verification"] },
        t,
      ),
    ).toEqual(["Scan the document", "Read the document's chip", "Face check"]);
  });

  it("adds the wallet's diploma upload after the app's steps", () => {
    expect(
      flowStepLabels(
        { steps: ["face_verification"], diplomaMode: "required" },
        t,
      ),
    ).toEqual(["Face check", "Upload documents (DUO diploma)"]);
    expect(
      flowStepLabels({ steps: ["face_verification"], diplomaMode: "off" }, t),
    ).toEqual(["Face check"]);
    expect(
      flowStepLabels(
        { steps: ["face_verification"], diplomaMode: "always_review" },
        t,
      ),
    ).toEqual(["Face check", "Upload documents (DUO diploma)"]);
  });

  it("names every document the upload step asks for", () => {
    expect(
      flowStepLabels(
        { steps: [], diplomaMode: "required", employmentMode: "always_review" },
        t,
      ),
    ).toEqual(["Upload documents (DUO diploma, UWV Verzekeringsbericht)"]);
    expect(
      flowStepLabels({ steps: [], employmentMode: "required" }, t),
    ).toEqual(["Upload documents (UWV Verzekeringsbericht)"]);
  });

  it("names an always reviewed address as an asked one", () => {
    expect(
      flowStepLabels({ steps: [], addressMode: "always_review" }, t),
    ).toEqual(["Enter the address"]);
  });

  it("adds the address entry before the diploma upload", () => {
    expect(
      flowStepLabels(
        {
          steps: ["face_verification"],
          addressMode: "required",
          diplomaMode: "required",
        },
        t,
      ),
    ).toEqual([
      "Face check",
      "Enter the address",
      "Upload documents (DUO diploma)",
    ]);
  });

  it("shows a step it has no copy for as it is", () => {
    expect(flowStepLabels({ steps: ["video_call"] }, t)).toEqual([
      "video_call",
    ]);
  });
});

describe("known flow values", () => {
  it("recognises only values the wallet has copy for", () => {
    expect(isRequestedAttribute("dg1")).toBe(true);
    expect(isRequestedAttribute("dg14")).toBe(false);
    expect(isProofingStep("nfc_read")).toBe(true);
    expect(isProofingStep("video_call")).toBe(false);
  });
});

describe("people lists", () => {
  const sent = "2026-09-25T10:00:00Z";
  const expires = "2026-09-25T10:10:00Z";

  it("counts each filter", () => {
    const statuses = [
      "approved",
      "approved",
      "rejected",
      "expired",
      "pending",
      "in_progress",
      "cancelled",
      "needs_review",
    ];
    expect(sessionFilterCounts(statuses.map((status) => ({ status })))).toEqual(
      {
        all: 8,
        in_progress: 2,
        review: 1,
        verified: 2,
        failed: 1,
        expired: 1,
      },
    );
  });

  it("shows a cancelled session under all only", () => {
    expect(matchesSessionFilter("cancelled", "all")).toBe(true);
    expect(matchesSessionFilter("cancelled", "in_progress")).toBe(false);
    expect(matchesSessionFilter("pending", "in_progress")).toBe(true);
    expect(matchesSessionFilter("approved", "in_progress")).toBe(false);
  });

  it("times a session to its outcome or its expiry", () => {
    const base = { createdAt: sent, linkExpiresAt: expires };
    expect(
      sessionDurationSeconds({
        ...base,
        status: "approved",
        completedAt: "2026-09-25T10:00:48Z",
      }),
    ).toBe(48);
    expect(sessionDurationSeconds({ ...base, status: "expired" })).toBe(600);
    expect(
      sessionDurationSeconds({ ...base, status: "in_progress" }),
    ).toBeUndefined();
  });

  it("formats like a stopwatch", () => {
    expect(formatDuration(48)).toBe("0:48");
    expect(formatDuration(151)).toBe("2:31");
    expect(formatDuration(600)).toBe("10:00");
  });

  it("shortens a request id", () => {
    expect(shortRequestId("8f2k1a2b-0000-4000-8000-000000000000")).toBe(
      "8f2k1a2b",
    );
  });
});

// The session settings the Settings tab offers are the ones the backend accepts.
describe("session settings mirror backend/internal/proofing", () => {
  const source = readFileSync(
    fileURLToPath(
      new URL(
        "../../../backend/internal/proofing/proofing.go",
        import.meta.url,
      ),
    ),
    "utf8",
  );
  const minutes = (expr: string): number => {
    const named = /const SessionTTL = (\d+) \* time\.Minute/.exec(source);
    const literal = /^(\d+) \* time\.Minute$/.exec(expr.trim());
    if (expr.trim() === "SessionTTL" && named) return Number(named[1]);
    if (literal) return Number(literal[1]);
    throw new Error(`unparsed session lifetime ${expr}`);
  };

  it("offers every session lifetime and no other", () => {
    const list = /SessionTTLOptions = \[\]time\.Duration\{([^}]*)\}/.exec(
      source,
    );
    expect(list).not.toBeNull();
    const backend = list![1].split(",").map((e) => minutes(e) * 60);
    expect([...SESSION_TTL_OPTIONS_SECONDS]).toEqual(backend);
  });

  it("caps a request list where the backend does", () => {
    const cap = /const maxListedRequests = (\d+)/.exec(source);
    expect(cap).not.toBeNull();
    expect(MAX_LISTED_REQUESTS).toBe(Number(cap![1]));
  });
});

// The face match slider's floor and recommended mark are the engine's.
describe("face match threshold mirrors the backend", () => {
  const read = (path: string): string =>
    readFileSync(fileURLToPath(new URL(path, import.meta.url)), "utf8");
  const constant = (source: string, name: string): number => {
    const found = new RegExp(`const ${name} = ([\\d.]+)`).exec(source);
    expect(found, `${name} is declared`).not.toBeNull();
    return Number(found![1]);
  };

  it("floors Substantial where the engine does", () => {
    const flowGo = read(
      "../../../backend/internal/proofingengine/flow/flow.go",
    );
    expect(SUBSTANTIAL_FACE_MATCH_FLOOR).toBe(
      constant(flowGo, "SubstantialMinFaceMatch"),
    );
  });

  it("recommends Regula's default", () => {
    const regulaGo = read(
      "../../../backend/internal/proofingengine/regula/regula.go",
    );
    expect(FACE_MATCH_RECOMMENDED).toBe(
      constant(regulaGo, "DefaultMatchThreshold"),
    );
  });

  it("shows ID Scan's default for a selfie in the browser", () => {
    const verifierGo = read(
      "../../../backend/internal/proofingengine/face_verifier.go",
    );
    expect(FACE_MATCH_ID_SCAN).toBe(
      constant(verifierGo, "idScanFaceMatchThreshold"),
    );
  });
});

describe("isSuccessStatus", () => {
  it("tells a 2xx from the rest", () => {
    expect(isSuccessStatus(204)).toBe(true);
    expect(isSuccessStatus(503)).toBe(false);
    expect(isSuccessStatus(301)).toBe(false);
  });
});

describe("ownEndpointDeliveries", () => {
  const delivery = (id: string, endpointUrl?: string): WebhookDelivery => ({
    id,
    event: "session.verified",
    status: "delivered",
    attempts: 1,
    createdAt: "2026-10-16T10:00:00Z",
    endpointUrl,
  });

  it("drops the deliveries to the wallet's default endpoint", () => {
    const own = delivery("own", "https://hooks.example.org/yivi");
    expect(ownEndpointDeliveries([delivery("default"), own])).toEqual([own]);
  });

  it("is empty for an org that never had an endpoint", () => {
    expect(ownEndpointDeliveries([delivery("a"), delivery("b")])).toEqual([]);
  });
});

describe("readableTextOn", () => {
  it("puts white on dark fills and black on light ones", () => {
    expect(readableTextOn("#1F5B4A")).toBe("#ffffff");
    expect(readableTextOn("#1A1A1A")).toBe("#ffffff");
    expect(readableTextOn("#F5D547")).toBe("#000000");
    expect(readableTextOn("not a colour")).toBe("#ffffff");
    expect(isHexColor("#abcdef")).toBe(true);
    expect(isHexColor("abcdef")).toBe(false);
  });
});

describe("session method and timeline", () => {
  it("names the app a subject used", () => {
    expect(proofingMethodLabel("idem_app", t)).toBe(
      t("identityProofing.methods.idemApp"),
    );
    expect(proofingMethodLabel("yivi_app", t)).toBe(
      t("identityProofing.methods.yiviApp"),
    );
    expect(proofingMethodLabel(undefined, t)).toBe("—");
    expect(proofingMethodLabel("carrier_pigeon", t)).toBe("carrier_pigeon");
  });

  it("details an event from its after snapshot", () => {
    expect(
      sessionEventDetail(
        {
          before: { status: "in_progress" },
          after: {
            status: "rejected",
            method: "idem_app",
            errorCode: "DOC_EXPIRED",
          },
        },
        t,
      ),
    ).toEqual([
      t("identityProofing.methods.idemApp"),
      t("identityProofing.rejectionReasons.docExpired"),
    ]);
    expect(
      sessionEventDetail(
        { after: { status: "approved", eidasLevel: "substantial" } },
        t,
      ),
    ).toEqual(["eIDAS substantial"]);
    expect(sessionEventDetail({}, t)).toEqual([]);
  });

  it("names a document whose seal waits, and a refusal of its check again", () => {
    expect(
      sessionEventDetail(
        { after: { kind: "diplomas", fileName: "a.pdf", sealUnchecked: true } },
        t,
      ),
    ).toEqual(["Diploma extract from DUO", "a.pdf"]);
    expect(
      sessionEventDetail(
        {
          after: {
            reason: "signature_invalid",
            failedCheck: "cms_signature",
            sealCheckedAgain: true,
            fileName: "nep.pdf",
          },
        },
        t,
      ),
    ).toEqual([
      "After a reviewer checked the seal again",
      "nep.pdf",
      t("identityProofing.reviews.seal.reasons.signatureInvalid"),
    ]);
    // A reviewer's own words stay theirs.
    expect(
      sessionEventDetail(
        { after: { kind: "diplomas", state: "rejected", reason: "duplicate" } },
        t,
      ),
    ).toContain(
      t("identityProofing.reviews.decided.reason", { reason: "duplicate" }),
    );
  });

  it("says an entered address goes to a reviewer, and what was decided", () => {
    expect(
      sessionEventDetail({ after: { verification: "registered_mismatch" } }, t),
    ).toEqual(["Goes to a reviewer"]);
    expect(
      sessionEventDetail({ after: { verification: "registered" } }, t),
    ).toEqual([]);
    expect(
      sessionEventDetail(
        {
          before: { addressReview: "pending" },
          after: { addressReview: "rejected", reason: "Moved last year" },
        },
        t,
      ),
    ).toEqual(["Address rejected", "Reason: Moved last year"]);
    expect(
      sessionEventDetail({ after: { addressReview: "confirmed" } }, t),
    ).toEqual(["Address confirmed"]);
  });

  it("says what a reviewer decided on the session, and why", () => {
    expect(
      sessionEventDetail(
        {
          after: {
            decision: "rejected",
            reason: "Not the holder",
            errorCode: "REVIEW_NOT_HOLDER",
          },
        },
        t,
      ),
    ).toEqual([
      t("identityProofing.rejectionReasons.reviewNotHolder"),
      "Rejected",
      "Reason: Not the holder",
    ]);
  });
});

describe("secondsUntil", () => {
  const now = Date.parse("2026-09-28T10:00:00Z");

  it("rounds a part second up, so 0 means the session is over", () => {
    expect(secondsUntil("2026-09-28T10:10:00Z", now)).toBe(600);
    expect(secondsUntil("2026-09-28T10:00:00.200Z", now)).toBe(1);
  });

  it("never goes below zero, also for an unreadable time", () => {
    expect(secondsUntil("2026-09-28T09:59:00Z", now)).toBe(0);
    expect(secondsUntil("not a time", now)).toBe(0);
  });
});

// Every code a session can be rejected with has copy, and copy is only kept
// for codes the backend still sends: the engine's, the wallet's own, and the
// ones a reviewer picks when rejecting a check (review.go), which the engine
// stores as given.
describe("rejection codes mirror the backend", () => {
  const read = (path: string): string =>
    readFileSync(
      fileURLToPath(
        new URL(`../../../backend/internal/${path}`, import.meta.url),
      ),
      "utf8",
    );
  const codes = (source: string, pattern: RegExp): string[] =>
    [...source.matchAll(pattern)].map((m) => m[1]);
  const engine = ["sessions.go", "chip_verify.go", "yivi.go", "rp.go"].flatMap(
    (file) =>
      codes(
        read(`proofingengine/${file}`),
        /errCode\w+\s*=\s*"([A-Z][A-Z_]+)"/g,
      ),
  );
  const walletCodes = /\b[eE]rror[A-Z]\w*\s*=\s*"([A-Z][A-Z_]+)"/g;
  const wallet = [
    "proofing.go",
    "service.go",
    "data_request.go",
    "review.go",
    "employment.go",
  ].flatMap((file) => codes(read(`proofing/${file}`), walletCodes));
  const reviewer = codes(read("proofing/review.go"), walletCodes);
  const backend = [...new Set([...engine, ...wallet])];

  it("has copy for every backend code and no other", () => {
    expect(engine.length).toBeGreaterThan(0);
    expect(wallet.length).toBeGreaterThan(0);
    expect([...PROOFING_REJECTION_CODES].sort()).toEqual(backend.sort());
  });

  it("offers a reviewer only the reviewer's own codes", () => {
    expect(reviewer.length).toBeGreaterThan(0);
    for (const { errorCode } of REJECT_REASONS) {
      if (errorCode !== undefined) expect(reviewer).toContain(errorCode);
    }
  });
});

// The diploma modes the flows page offers are the ones the backend accepts,
// both ways.
describe("diploma modes mirror backend/internal/proofing", () => {
  const source = readFileSync(
    fileURLToPath(
      new URL("../../../backend/internal/proofing/diploma.go", import.meta.url),
    ),
    "utf8",
  );
  const backend = [
    ...source.matchAll(/Diplomas\w+\s+DiplomaMode = "(\w+)"/g),
  ].map((m) => m[1]);

  it("has every backend mode and no other", () => {
    expect(backend.length).toBeGreaterThan(0);
    for (const mode of backend) {
      expect(DIPLOMA_MODES).toContain(mode);
    }
    for (const mode of DIPLOMA_MODES) {
      expect(backend).toContain(mode);
    }
  });
});

// The "Benefit" and "Other income" tags compare against these: a kind renamed
// on one side only would drop them without a word.
describe("employment kinds mirror backend/internal/employment", () => {
  const source = readFileSync(
    fileURLToPath(
      new URL(
        "../../../backend/internal/employment/statement.go",
        import.meta.url,
      ),
    ),
    "utf8",
  );
  const backend = [...source.matchAll(/\bKind\w+\s+Kind = "(\w+)"/g)].map(
    (m) => m[1],
  );

  it("has every backend kind and no other", () => {
    expect(backend.length).toBeGreaterThan(0);
    const frontend: string[] = Object.values(EMPLOYMENT_KIND);
    for (const kind of backend) {
      expect(frontend).toContain(kind);
    }
    for (const kind of frontend) {
      expect(backend).toContain(kind);
    }
  });
});

// The flow kinds, and of them the data requests the send form offers, are the
// backend's, both ways.
describe("flow kinds mirror backend/internal/proofing", () => {
  const source = readFileSync(
    fileURLToPath(
      new URL(
        "../../../backend/internal/proofing/data_request.go",
        import.meta.url,
      ),
    ),
    "utf8",
  );
  const backend = [...source.matchAll(/Flow\w+\s+FlowKind = "(\w+)"/g)].map(
    (m) => m[1],
  );

  it("has every backend kind and no other", () => {
    expect(backend.length).toBeGreaterThan(0);
    expect([...FLOW_KINDS].sort()).toEqual([...backend].sort());
    expect([...DATA_REQUEST_KINDS].sort()).toEqual(
      backend.filter((kind) => kind !== "identity").sort(),
    );
  });
});

// How an address was checked, and where its review stands, are the backend's,
// both ways: the schema reads a value it lacks as none, which would hide a
// mismatch or a pending review.
describe("address verifications mirror backend/internal/proofing", () => {
  const source = readFileSync(
    fileURLToPath(
      new URL("../../../backend/internal/proofing/address.go", import.meta.url),
    ),
    "utf8",
  );
  const backend = [
    ...source.matchAll(/Address\w+\s+AddressVerification = "(\w+)"/g),
  ].map((m) => m[1]);

  it("has every backend verification and no other", () => {
    expect(backend.length).toBeGreaterThan(0);
    expect([...ADDRESS_VERIFICATIONS].sort()).toEqual([...backend].sort());
  });
});

describe("address reviews mirror backend/internal/proofing", () => {
  const source = readFileSync(
    fileURLToPath(
      new URL(
        "../../../backend/internal/proofing/review_items.go",
        import.meta.url,
      ),
    ),
    "utf8",
  );
  const backend = [
    ...source.matchAll(/Review\w+\s+ReviewState = "(\w+)"/g),
  ].map((m) => m[1]);
  const kinds = [
    ...source.matchAll(/ReviewKind\w+\s+ReviewKind = "(\w+)"/g),
  ].map((m) => m[1]);

  it("has every backend review state and no other", () => {
    expect(backend.length).toBeGreaterThan(0);
    expect([...ADDRESS_REVIEWS].sort()).toEqual([...backend].sort());
  });

  it("has every backend review kind and no other", () => {
    expect(kinds.length).toBeGreaterThan(0);
    expect([...REVIEW_KINDS].sort()).toEqual([...kinds].sort());
  });
});

describe("erasure handlings mirror backend/internal/proofing", () => {
  const source = readFileSync(
    fileURLToPath(
      new URL(
        "../../../backend/internal/proofing/proofing.go",
        import.meta.url,
      ),
    ),
    "utf8",
  );
  const backend = [
    ...source.matchAll(/Erasure\w+\s+ErasureHandling = "(\w+)"/g),
  ].map((m) => m[1]);

  it("has every backend handling and no other", () => {
    expect(backend.length).toBeGreaterThan(0);
    expect([...ERASURE_HANDLINGS].sort()).toEqual([...backend].sort());
  });
});

describe("sessionStage", () => {
  const app = { ended: false, method: "idem_app" as const, scanning: false };

  it("is done once the session ended, whatever the method", () => {
    expect(sessionStage({ ...app, ended: true })).toBe("done");
    expect(
      sessionStage({ ended: true, method: "pending", scanning: false }),
    ).toBe("done");
  });

  it("chooses the app while the method is pending", () => {
    expect(sessionStage({ ...app, method: "pending" })).toBe("method");
  });

  it("takes the document while the ID scan shows, or with no app", () => {
    expect(sessionStage({ ...app, scanning: true })).toBe("document");
    expect(sessionStage({ ...app, method: "browser" })).toBe("document");
  });

  it("runs the app's session otherwise", () => {
    expect(sessionStage(app)).toBe("session");
    expect(sessionStage({ ...app, method: "yivi_app" })).toBe("session");
  });
});

describe("sessionStep", () => {
  const running = { view: "running", status: "in_progress" } as const;

  it("shows a step after the identity check before anything else", () => {
    for (const view of ["address", "documents"] as const) {
      expect(
        sessionStep({
          view,
          status: "needs_review",
          method: "pending",
          scanning: true,
        }),
      ).toBe(view);
    }
  });

  it("ends an expired session instead of showing an outcome", () => {
    expect(
      sessionStep({
        view: "outcome",
        status: "expired",
        method: "idem_app",
        scanning: false,
      }),
    ).toBe("ended");
    expect(
      sessionStep({
        view: "expired",
        status: "pending",
        method: "pending",
        scanning: false,
      }),
    ).toBe("ended");
  });

  it("shows the outcome of a settled session", () => {
    expect(
      sessionStep({
        view: "outcome",
        status: "approved",
        method: "yivi_app",
        scanning: false,
      }),
    ).toBe("outcome");
  });

  it("walks a running session: app choice, then its scan or its app", () => {
    expect(
      sessionStep({ ...running, method: "pending", scanning: false }),
    ).toBe("method");
    expect(
      sessionStep({ ...running, method: "yivi_app", scanning: true }),
    ).toBe("scan");
    expect(sessionStep({ ...running, method: "browser", scanning: true })).toBe(
      "scan",
    );
    expect(
      sessionStep({ ...running, method: "browser", scanning: false }),
    ).toBe("finishing");
    expect(
      sessionStep({ ...running, method: "idem_app", scanning: false }),
    ).toBe("app");
    expect(
      sessionStep({ ...running, method: "yivi_app", scanning: false }),
    ).toBe("app");
  });
});

describe("sessionView", () => {
  const until = "2026-10-12T12:00:00Z";
  const running = {
    status: "pending",
    addressMode: "off" as const,
    addressUntil: undefined,
    addressDone: false,
    diplomaMode: "off" as const,
    diplomasUntil: undefined,
    employmentMode: "off" as const,
    employmentUntil: undefined,
    documentsDone: false,
    secondsLeft: 60,
  };

  it("runs the session while it is live and its link lasts", () => {
    expect(sessionView(running)).toBe("running");
    expect(sessionView({ ...running, status: "in_progress" })).toBe("running");
  });

  it("expires an unstarted session once its link ran out", () => {
    expect(sessionView({ ...running, secondsLeft: 0 })).toBe("expired");
  });

  it("keeps a started session running after its link ran out", () => {
    expect(
      sessionView({ ...running, status: "in_progress", secondsLeft: 0 }),
    ).toBe("running");
  });

  it("shows the outcome once settled", () => {
    for (const status of ["approved", "rejected", "needs_review", "expired"]) {
      expect(sessionView({ ...running, status, secondsLeft: 0 })).toBe(
        "outcome",
      );
    }
  });

  it("asks for the documents after a settled session that has the step", () => {
    const settled = { ...running, status: "approved" };
    expect(
      sessionView({
        ...settled,
        diplomaMode: "required",
        diplomasUntil: until,
      }),
    ).toBe("documents");
    expect(
      sessionView({
        ...settled,
        employmentMode: "required",
        employmentUntil: until,
      }),
    ).toBe("documents");
    expect(
      sessionView({
        ...running,
        status: "needs_review",
        employmentMode: "always_review",
        employmentUntil: until,
      }),
    ).toBe("documents");
    expect(
      sessionView({
        ...settled,
        vogMode: "required",
        vogUntil: until,
      }),
    ).toBe("documents");
    // The VOG's deadline alone, on a flow that does not ask it, asks nothing.
    expect(sessionView({ ...settled, vogUntil: until })).toBe("outcome");
  });

  it("shows the outcome once the documents are done", () => {
    expect(
      sessionView({
        ...running,
        status: "approved",
        diplomaMode: "required",
        diplomasUntil: until,
        employmentMode: "required",
        employmentUntil: until,
        documentsDone: true,
      }),
    ).toBe("outcome");
  });

  it("skips the document step without a deadline or on a flow without it", () => {
    expect(
      sessionView({ ...running, status: "rejected", diplomaMode: "required" }),
    ).toBe("outcome");
    expect(
      sessionView({ ...running, status: "approved", diplomasUntil: until }),
    ).toBe("outcome");
    expect(
      sessionView({ ...running, status: "approved", employmentUntil: until }),
    ).toBe("outcome");
  });

  it("does not ask for documents while the session is live", () => {
    expect(
      sessionView({
        ...running,
        diplomaMode: "required",
        diplomasUntil: until,
        employmentMode: "required",
        employmentUntil: until,
      }),
    ).toBe("running");
  });

  it("asks for the address before the documents", () => {
    const settled = {
      ...running,
      status: "approved",
      addressMode: "required" as const,
      addressUntil: until,
      diplomaMode: "required" as const,
      diplomasUntil: until,
    };
    expect(sessionView(settled)).toBe("address");
    expect(sessionView({ ...settled, addressDone: true })).toBe("documents");
    expect(
      sessionView({ ...settled, addressUntil: undefined, documentsDone: true }),
    ).toBe("outcome");
  });

  // The subject continued, but what the page read still owes the statement:
  // the outcome waits for a read after it (kept, or the window's rejection).
  it("holds the document step while the backend still owes the statement", () => {
    const done = {
      ...running,
      status: "approved",
      diplomaMode: "required" as const,
      diplomasUntil: until,
      employmentMode: "required" as const,
      employmentUntil: until,
      documentsDone: true,
    };
    expect(sessionView({ ...done, employmentOwed: true })).toBe("documents");
    expect(sessionView({ ...done, employmentOwed: false })).toBe("outcome");
    expect(
      sessionView({
        ...done,
        employmentUntil: undefined,
        employmentOwed: true,
      }),
    ).toBe("outcome");
  });
});

describe("app step", () => {
  it("offers both apps when the Yivi app can run the flow", () => {
    expect(methodChoices(true)).toEqual(["yivi_app", "idem_app"]);
  });

  // A flow with one app still shows the app step, with that one app to tap.
  it("offers the Idem app alone otherwise, still as a step of its own", () => {
    expect(methodChoices(false)).toEqual(["idem_app"]);
    expect(verifyStages({ documents: false })).toContain("method");
  });

  // One app has nothing to pick: the session starts in it, with no app step.
  it("starts in the one app a flow allows, else pending or the browser", () => {
    expect(firstMethod(false, ["yivi_app"])).toBe("yivi_app");
    expect(firstMethod(false, ["yivi_app", "idem_app"])).toBe("pending");
    expect(firstMethod(true, [])).toBe("browser");
  });

  it("offers the Yivi app alone for a flow locked to it", () => {
    expect(methodChoices(true, false)).toEqual(["yivi_app"]);
  });

  it("puts the document photo after the app's part", () => {
    expect(verifyStages({ document: true, documents: false })).toEqual([
      "overview",
      "method",
      "session",
      "document",
    ]);
    expect(
      verifyStages({ document: true, address: true, documents: true }),
    ).toEqual([
      "overview",
      "method",
      "session",
      "document",
      "address",
      "documents",
    ]);
  });

  it("places a done page past the last stage", () => {
    const stages = verifyStages({ document: true, documents: false });
    expect(stageIndex(stages, "method")).toBe(1);
    expect(stageIndex(stages, "document")).toBe(3);
    expect(stageIndex(stages, "done")).toBe(stages.length);
  });

  it("stays done once the session's outcome shows", () => {
    expect(
      currentStage({ step: "done", inAddress: false, inDocuments: false }),
    ).toBe("done");
  });

  // A flow the browser runs alone has no app to choose.
  it("leaves the app step out for a flow with no app", () => {
    expect(verifyStages({ app: false, documents: false })).toEqual([
      "overview",
      "session",
    ]);
  });

  // Nor a QR code to scan: the photo and the selfie are its only step.
  it("leaves the session out for a flow the browser runs alone", () => {
    expect(
      verifyStages({
        app: false,
        session: false,
        document: true,
        documents: false,
      }),
    ).toEqual(["overview", "document"]);
  });
});

describe("address step", () => {
  it("adds the address stage after the session, before the documents", () => {
    expect(verifyStages({ address: true, documents: true })).toEqual([
      "overview",
      "method",
      "session",
      "address",
      "documents",
    ]);
  });

  it("is at the address or document step while it is open", () => {
    const at = {
      step: "session",
      inAddress: false,
      inDocuments: false,
    } as const;
    expect(currentStage(at)).toBe("session");
    expect(currentStage({ ...at, inAddress: true, inDocuments: true })).toBe(
      "address",
    );
    expect(currentStage({ ...at, inDocuments: true })).toBe("documents");
  });

  it("mails only a flow that takes no document photo", () => {
    expect(sendableByMail({ steps: ["document_capture", "nfc_read"] })).toBe(
      true,
    );
    expect(
      sendableByMail({
        steps: ["document_capture", "nfc_read", "document_photo"],
      }),
    ).toBe(false);
  });

  it("mails only a flow that asks for no VOG", () => {
    expect(sendableByMail({ vogMode: "off" })).toBe(true);
    expect(sendableByMail({ vogMode: "required" })).toBe(false);
  });

  it("mails only a flow that asks for no address", () => {
    expect(sendableByMail({ addressMode: "off" })).toBe(true);
    expect(sendableByMail({ addressMode: "required" })).toBe(false);
    expect(
      sendableByMail({ addressMode: "required", diplomaMode: "off" }),
    ).toBe(false);
  });
});

describe("employment step", () => {
  it("sends a statement without a job or with a benefit to review", () => {
    const relation = (kind: string) => ({
      kind,
      employer: "",
      payrollTaxNumber: "",
      contractForm: "",
      from: "",
      to: "",
    });
    const statement = (kinds: string[]) => ({
      statementDate: "2026-10-15",
      relations: kinds.map(relation),
    });
    const withJob = (kinds: string[]) => ({
      ...statement(kinds),
      employed: true,
    });
    const withoutJob = (kinds: string[]) => ({
      ...statement(kinds),
      employed: false,
    });
    expect(employmentReview(withJob(["employment"]))).toBeUndefined();
    expect(employmentReview(withJob(["employment", "benefit"]))).toBe(
      "benefit",
    );
    expect(employmentReview(withJob(["employment", "other_income"]))).toBe(
      "otherIncome",
    );
    expect(
      employmentReview(withJob(["employment", "other_income", "benefit"])),
    ).toBe("benefit");
    expect(employmentReview(withoutJob(["benefit"]))).toBe("noJob");
  });

  it("mails only a flow that asks for no Verzekeringsbericht", () => {
    expect(sendableByMail({ employmentMode: "off" })).toBe(true);
    expect(sendableByMail({ employmentMode: "required" })).toBe(false);
    expect(
      sendableByMail({
        employmentMode: "required",
        diplomaMode: "off",
        addressMode: "off",
      }),
    ).toBe(false);
  });

  it("explains every refusal the backend gives, and shows another as is", () => {
    const t = i18n.getFixedT("en");
    const source = readFileSync(
      fileURLToPath(
        new URL(
          "../../../backend/internal/employment/checker.go",
          import.meta.url,
        ),
      ),
      "utf8",
    );
    const reasons = [...source.matchAll(/Reason\w*\s*= "(\w+)"/g)].map(
      (m) => m[1],
    );
    expect(reasons).toHaveLength(4);
    for (const reason of reasons) {
      expect(employmentRejectionReason(reason, t)).not.toBe(reason);
    }
    expect(employmentRejectionReason("something_new", t)).toBe("something_new");
  });
});

describe("document step", () => {
  it("adds one document stage after the session when the flow has it", () => {
    expect(verifyStages({ documents: true })).toEqual([
      "overview",
      "method",
      "session",
      "documents",
    ]);
    expect(verifyStages({ documents: false })).toEqual([
      "overview",
      "method",
      "session",
    ]);
  });

  it("ends once every asked document is in, or the time is up", () => {
    const both = {
      diplomasAsked: true,
      diplomasHeld: 0,
      statementAsked: true,
      statementKept: false,
      secondsLeft: 60,
    };
    expect(documentStepDone(both)).toBe(false);
    expect(documentStepDone({ ...both, diplomasHeld: 2 })).toBe(false);
    expect(documentStepDone({ ...both, statementKept: true })).toBe(false);
    expect(
      documentStepDone({ ...both, diplomasHeld: 1, statementKept: true }),
    ).toBe(true);
    expect(documentStepDone({ ...both, secondsLeft: 0 })).toBe(true);
    expect(
      documentStepDone({ ...both, statementAsked: false, diplomasHeld: 1 }),
    ).toBe(true);
    expect(
      documentStepDone({ ...both, diplomasAsked: false, statementKept: true }),
    ).toBe(true);
  });

  it("waits for an asked VOG beside the other documents", () => {
    const vog = {
      diplomasAsked: false,
      diplomasHeld: 0,
      statementAsked: true,
      statementKept: true,
      vogAsked: true,
      vogKept: false,
      secondsLeft: 60,
    };
    expect(documentStepDone(vog)).toBe(false);
    expect(documentStepDone({ ...vog, vogKept: true })).toBe(true);
    expect(documentStepDone({ ...vog, secondsLeft: 0 })).toBe(true);
    expect(
      documentStepDone({ ...vog, statementAsked: false, vogKept: true }),
    ).toBe(true);
  });

  it("counts a file whose seal waits as given, not refused", () => {
    const split = splitVerdicts([
      { fileName: "a.pdf", kind: "diploma", accepted: true },
      {
        fileName: "b.pdf",
        kind: "diploma",
        accepted: false,
        reason: SEAL_CHECK_PENDING,
      },
      {
        fileName: "c.pdf",
        kind: "employment",
        accepted: false,
        reason: SEAL_CHECK_PENDING,
      },
      {
        fileName: "d.pdf",
        kind: "diploma",
        accepted: false,
        reason: "holder_mismatch",
      },
    ]);
    expect(split.uncheckedDiplomas).toBe(1);
    expect(split.statementUnchecked).toBe(true);
    expect(split.unchecked.map((v) => v.fileName)).toEqual(["b.pdf", "c.pdf"]);
    expect(split.refused.map((v) => v.fileName)).toEqual(["d.pdf"]);
  });

  it("names the reason the backend gives a file whose seal waits", () => {
    const source = readFileSync(
      fileURLToPath(
        new URL(
          "../../../backend/internal/proofing/unchecked_documents.go",
          import.meta.url,
        ),
      ),
      "utf8",
    );
    expect(source).toContain(
      `DocumentReasonSealPending = "${SEAL_CHECK_PENDING}"`,
    );
  });

  it("explains every refusal, by the document the file is", () => {
    const t = i18n.getFixedT("en");
    for (const reason of [
      "not_supported",
      "not_asked",
      "too_many",
      "check_failed",
    ]) {
      expect(documentRejectionReason({ reason }, t)).not.toBe(reason);
    }
    expect(
      documentRejectionReason({ kind: "diploma", reason: "duplicate" }, t),
    ).toBe("This diploma was added already.");
    expect(
      documentRejectionReason({ kind: "employment", reason: "duplicate" }, t),
    ).toBe("A Verzekeringsbericht was added already.");
    expect(
      documentRejectionReason({ kind: "employment", reason: "stale" }, t),
    ).toBe(employmentRejectionReason("stale", t));
  });

  it("explains each refusal of a VOG in its own words", () => {
    const t = i18n.getFixedT("en");
    expect(
      documentRejectionReason({ kind: "vog", reason: "duplicate" }, t),
    ).toBe("A VOG was added already.");
    expect(
      documentRejectionReason({ kind: "vog", reason: "holder_mismatch" }, t),
    ).toBe("This VOG is in another person's name.");
    const said = new Set(
      ["unreadable", "not_authentic", "holder_mismatch", "duplicate"].map(
        (reason) => documentRejectionReason({ kind: "vog", reason }, t),
      ),
    );
    expect(said.size).toBe(4);
    // A refusal the VOG has no words for falls back to the shared ones.
    expect(
      documentRejectionReason({ kind: "vog", reason: "too_many" }, t),
    ).toBe(documentRejectionReason({ reason: "too_many" }, t));
  });
});

describe("diploma step", () => {
  it("mails only a flow that asks for no diplomas", () => {
    expect(sendableByMail(undefined)).toBe(true);
    expect(sendableByMail({})).toBe(true);
    expect(sendableByMail({ diplomaMode: "off" })).toBe(true);
    expect(sendableByMail({ diplomaMode: "required" })).toBe(false);
  });

  // Mirrors proofing.readsIdentity: a request for one person is matched
  // against the document data.
  it("knows which flows read the name and date of birth", () => {
    expect(readsIdentity(undefined)).toBe(false);
    expect(readsIdentity({ requestedAttributes: [OUTCOME_ONLY] })).toBe(false);
    expect(
      readsIdentity({
        requestedAttributes: ["dg1"],
      }),
    ).toBe(true);
    expect(
      readsIdentity({
        requestedAttributes: ["dg2"],
      }),
    ).toBe(false);
    expect(
      readsIdentity({
        requestedAttributes: ["dg1", "age_over"],
      }),
    ).toBe(false);
  });

  it("explains every refusal the backend gives, and shows another as is", () => {
    const t = i18n.getFixedT("en");
    const sources = [
      "../../../backend/internal/diploma/checker.go",
      "../../../backend/internal/proofing/diploma.go",
    ].map((path) =>
      readFileSync(fileURLToPath(new URL(path, import.meta.url)), "utf8"),
    );
    const reasons = sources.flatMap((source) =>
      [...source.matchAll(/Reason\w*\s*= "(\w+)"/g)].map((m) => m[1]),
    );
    expect(reasons).toHaveLength(4);
    for (const reason of reasons) {
      expect(diplomaRejectionReason(reason, t)).not.toBe(reason);
    }
    expect(diplomaRejectionReason("something_new", t)).toBe("something_new");
  });
});

describe("sendRequestFields", () => {
  const filled = {
    delivery: "email",
    matchable: true,
    nameOn: false,
    passOn: false,
    email: " anna@example.org ",
    name: " Anna ",
    birthDate: "1990-04-02",
  } as const;

  it("sends only the address while both switches are off", () => {
    const fields = sendRequestFields(filled);

    expect(fields.email).toBe("anna@example.org");
    expect(fields.name).toBe("");
    expect(fields.birthDate).toBeUndefined();
    expect(fields.missing).toEqual({
      email: false,
      name: false,
      birthDate: false,
    });
  });

  it("asks for an address only when the person gets a mail", () => {
    expect(sendRequestFields({ ...filled, email: "" }).missing.email).toBe(
      true,
    );
    expect(sendRequestFields({ ...filled, email: "anna" }).missing.email).toBe(
      true,
    );

    for (const delivery of ["on_screen", "hosted"] as const) {
      const fields = sendRequestFields({ ...filled, delivery, email: "" });

      expect(fields.missing.email).toBe(false);
      expect(sendRequestFields({ ...filled, delivery }).email).toBe("");
    }
  });

  it("sends the name once its switch is on, and asks for it", () => {
    const on = { ...filled, nameOn: true };

    expect(sendRequestFields(on).name).toBe("Anna");
    expect(sendRequestFields(on).nameShown).toBe(true);
    expect(sendRequestFields({ ...on, name: " " }).missing.name).toBe(true);
  });

  it("passes one person on name and date of birth", () => {
    const fields = sendRequestFields({ ...filled, passOn: true });

    expect(fields.passing).toBe(true);
    expect(fields.nameShown).toBe(true);
    expect(fields.name).toBe("Anna");
    expect(fields.birthDate).toBe("1990-04-02");
    expect(
      sendRequestFields({ ...filled, passOn: true, name: "" }).missing.name,
    ).toBe(true);
    expect(
      sendRequestFields({ ...filled, passOn: true, birthDate: "" }).missing
        .birthDate,
    ).toBe(true);
  });

  it("ignores the pass switch on a flow that does not read identity", () => {
    const fields = sendRequestFields({
      ...filled,
      passOn: true,
      matchable: false,
      birthDate: "",
    });

    expect(fields.passing).toBe(false);
    expect(fields.birthDate).toBeUndefined();
    expect(fields.name).toBe("");
    expect(fields.missing).toEqual({
      email: false,
      name: false,
      birthDate: false,
    });
  });
});

describe("mailLifetimeMinutes", () => {
  it("takes the flow's own lifetime over the organisation's", () => {
    expect(mailLifetimeMinutes({ sessionTtlSeconds: 120 }, 600)).toBe(2);
  });

  it("follows the organisation when the flow sets none", () => {
    expect(mailLifetimeMinutes({}, 300)).toBe(5);
    expect(mailLifetimeMinutes({ sessionTtlSeconds: 0 }, 300)).toBe(5);
    expect(mailLifetimeMinutes(undefined, 300)).toBe(5);
  });

  it("is unknown until the organisation's settings are read", () => {
    expect(mailLifetimeMinutes({}, undefined)).toBeUndefined();
    expect(mailLifetimeMinutes({ sessionTtlSeconds: 120 }, undefined)).toBe(2);
  });
});

describe("supportContactLink", () => {
  it.each([
    "help@example.nl",
    "  help@example.nl ",
    "mailto:help@example.nl",
    "MAILTO:help@example.nl",
  ])("opens %j in the mail app, never as a mailto: prefix", (contact) => {
    expect(supportContactLink(contact)).toEqual({
      href: "mailto:help@example.nl",
      kind: "mail",
    });
  });

  it("does not link a mailto: prefix without an address", () => {
    expect(supportContactLink("mailto:help")).toBeUndefined();
  });

  it.each([
    ["https://example.nl/help", "https://example.nl/help"],
    ["http://example.nl", "http://example.nl/"],
    ["https://mastodon.social/@yivi", "https://mastodon.social/@yivi"],
    ["https://medium.com/@yivi/help", "https://medium.com/@yivi/help"],
    ["https://user@example.nl", "https://user@example.nl/"],
  ])("opens %s as a web link, also with an @", (contact, href) => {
    expect(supportContactLink(contact)).toEqual({ href, kind: "web" });
  });

  it("parses without URL.canParse, which Safari 16 lacks", () => {
    const canParse = vi.spyOn(URL, "canParse");
    try {
      supportContactLink("https://example.nl");
      supportContactLink("030 123 4567");
      supportContactLink("");

      expect(canParse).not.toHaveBeenCalled();
    } finally {
      canParse.mockRestore();
    }
  });

  it("leaves a phone number or opening hours as text", () => {
    expect(supportContactLink("030 123 4567")).toBeUndefined();
    expect(supportContactLink("Mon to Fri, 9:00 to 17:00")).toBeUndefined();
    expect(supportContactLink("")).toBeUndefined();
  });

  it("never links a script or a file", () => {
    expect(supportContactLink("javascript:alert(1)")).toBeUndefined();
    expect(supportContactLink("data:text/html,<b>x</b>")).toBeUndefined();
    expect(supportContactLink("file:///etc/passwd")).toBeUndefined();
  });
});

describe("data request review", () => {
  it("starts an erasure with the matches read off a verified chip ticked", () => {
    expect(matchTickedByDefault("data_erasure", "strong")).toBe(true);
    expect(matchTickedByDefault("data_erasure", "probable")).toBe(true);
    expect(matchTickedByDefault("data_access", "strong")).toBe(true);
    expect(matchTickedByDefault("data_access", "probable")).toBe(false);
    for (const level of ["email", "name"]) {
      expect(matchTickedByDefault("data_erasure", level)).toBe(false);
      expect(matchTickedByDefault("data_access", level)).toBe(false);
    }
  });

  it("counts only the sure matches an erasure deleted already", () => {
    const at = "2026-11-06T10:00:00Z";
    const matches = [
      { requestId: "a", level: "strong", purgedAt: at },
      { requestId: "b", level: "probable", purgedAt: at },
      { requestId: "c", level: "email", purgedAt: at },
      { requestId: "d", level: "strong" },
    ] as ProofingDataMatch[];
    expect(erasedSureMatches("data_erasure", matches)).toBe(2);
    expect(erasedSureMatches("data_access", matches)).toBe(0);
  });

  it("confirms an erasure before approving it", () => {
    expect(
      reviewSubmitStep({
        decision: "approve",
        kind: "data_erasure",
        confirming: false,
      }),
    ).toBe("confirm");
    // Submitting from the confirmation decides.
    expect(
      reviewSubmitStep({
        decision: "approve",
        kind: "data_erasure",
        confirming: true,
      }),
    ).toBe("decide");
  });

  it("decides a rejection or an access request at once", () => {
    expect(
      reviewSubmitStep({
        decision: "reject",
        kind: "data_erasure",
        confirming: false,
      }),
    ).toBe("decide");
    expect(
      reviewSubmitStep({
        decision: "approve",
        kind: "data_access",
        confirming: false,
      }),
    ).toBe("decide");
  });

  it("names the checks an erasure deletes", () => {
    const key = "identityProofing.reviews.dataRequest.decision.confirmTitle";
    expect(t(key, { count: 1 })).toBe("Delete 1 check?");
    expect(t(key, { count: 3 })).toBe("Delete 3 checks?");
  });
});

describe("pollFailedForGood", () => {
  it("ends on the backend's answer or one the page cannot read", () => {
    expect(pollFailedForGood(new ApiError(422, "", "/api/v1/x", null))).toBe(
      true,
    );
    expect(pollFailedForGood(new ApiValidationError("/api/v1/x", []))).toBe(
      true,
    );
  });

  it("polls on through a network error, a rate limit or a 5xx", () => {
    expect(pollFailedForGood(new TypeError("Failed to fetch"))).toBe(false);
    expect(pollFailedForGood(new ApiError(429, "", "/api/v1/x", null))).toBe(
      false,
    );
    expect(pollFailedForGood(new ApiError(502, "", "/api/v1/x", null))).toBe(
      false,
    );
    expect(pollFailedForGood(null)).toBe(false);
  });
});

describe("progress poll", () => {
  const notAllowed = new ApiError(403, "", "/api/v1/x", null);
  const gone = new ApiError(404, "", "/api/v1/x", null);

  it("polls until the first read and while live", () => {
    expect(progressPollContinues(undefined, null)).toBe(true);
    expect(progressPollContinues({ status: "pending" }, null)).toBe(true);
    expect(progressPollContinues({ status: "approved" }, null)).toBe(false);
  });

  it("owes the statement only while approved, asked and in its window", () => {
    const until = "2026-10-12T12:00:00Z";
    const before = Date.parse(until) - 1000;
    const after = Date.parse(until) + 1000;
    expect(
      employmentOwed({ status: "approved", employmentUntil: until }, before),
    ).toBe(true);
    expect(
      employmentOwed({ status: "approved", employmentUntil: until }, after),
    ).toBe(false);
    expect(employmentOwed({ status: "approved" })).toBe(false);
    expect(
      employmentOwed({ status: "needs_review", employmentUntil: until }),
    ).toBe(false);
  });

  it("stops after a 403 or a 404", () => {
    expect(progressPollContinues(undefined, notAllowed)).toBe(false);
    expect(progressPollContinues({ status: "pending" }, gone)).toBe(false);
  });

  it("keeps polling after a passing failure", () => {
    const unavailable = new ApiError(503, "", "/api/v1/x", null);
    expect(progressPollContinues({ status: "pending" }, unavailable)).toBe(
      true,
    );
    expect(progressPollContinues(undefined, new Error("offline"))).toBe(true);
  });
});

describe("rejection reasons", () => {
  it("names a code the copy does not know rather than showing it bare", () => {
    expect(proofingRejectionReason("SOMETHING_NEW", t)).toBe(
      "the check did not pass (SOMETHING_NEW)",
    );
    expect(proofingRejectionReason("MANUAL_REVIEW_REJECTED", t)).toBe(
      "refused by a reviewer",
    );
  });

  it("tells a refused data request from a failed identity check", () => {
    expect(dataRequestRefusal("MANUAL_REVIEW_REJECTED")).toBe("reviewer");
    for (const code of [
      "REVIEW_NOT_HOLDER",
      "REVIEW_ALTERED",
      "EVIDENCE_NOT_AS_REQUESTED",
    ]) {
      expect(dataRequestRefusal(code)).toBe("reviewer");
    }
    expect(dataRequestRefusal("LEGAL_RETENTION")).toBe("law");
    expect(dataRequestRefusal("FACE_NO_MATCH")).toBeUndefined();
    expect(dataRequestRefusal(undefined)).toBeUndefined();
  });
});

describe("hostedErrorMessage", () => {
  it("tells the subject the link does not work instead of what an admin should do", () => {
    const paused = hostedErrorMessage(
      apiError(409, "customer_paused", "paused"),
      t,
    );
    expect(paused).toBe(t("proofLink.errors.unavailable"));
    expect(paused).not.toBe(
      proofingErrorMessage(apiError(409, "customer_paused", "paused"), t),
    );
  });

  it("keeps the copy the subject can act on, and the generic one offline", () => {
    const started = apiError(409, "link_started", "started");
    expect(hostedErrorMessage(started, t)).toBe(
      proofingErrorMessage(started, t),
    );
    const sealCheck = apiError(503, "seal_check_unavailable", "down");
    expect(hostedErrorMessage(sealCheck, t)).toBe(
      t("identityProofing.errors.sealCheckUnavailable"),
    );
    expect(hostedErrorMessage(new Error("offline"), t)).toBe(
      t("identityProofing.errors.generic"),
    );
  });
});

describe("deliveriesPollInterval", () => {
  it("polls soon for a first send, slowly for a retry, and not without one pending", () => {
    expect(deliveriesPollInterval(undefined)).toBe(false);
    expect(deliveriesPollInterval([{ status: "delivered", attempts: 1 }])).toBe(
      false,
    );
    const firstSend = deliveriesPollInterval([
      { status: "pending", attempts: 0 },
      { status: "pending", attempts: 4 },
    ]);
    const retrying = deliveriesPollInterval([
      { status: "pending", attempts: 4 },
    ]);
    expect(typeof firstSend).toBe("number");
    expect(typeof retrying).toBe("number");
    expect(firstSend as number).toBeLessThan(retrying as number);
  });
});

describe("hosted page form", () => {
  const saved: ProofingFlowHosted = {
    enabled: true,
    locales: [],
    completion: "redirect",
    returnUrl: "",
    followUp: false,
  };

  it("starts from what is saved, every language ticked for none", () => {
    expect(hostedDraft(saved)).toEqual({
      ...saved,
      locales: [...SUPPORTED_LANGUAGES],
    });
    expect(hostedDraftDirty(hostedDraft(saved), saved)).toBe(false);
  });

  it("holds a change until it is reset to what is saved", () => {
    const changed = { ...hostedDraft(saved), enabled: false, locales: ["nl"] };
    expect(hostedDraftDirty(changed, saved)).toBe(true);
    expect(hostedDraftDirty({ ...changed, enabled: true }, saved)).toBe(true);
    expect(hostedDraftDirty(hostedDraft(saved), saved)).toBe(false);
    expect(
      hostedDraftDirty(
        { ...hostedDraft(saved), completion: "done" as const },
        saved,
      ),
    ).toBe(true);
    expect(
      hostedDraftDirty({ ...hostedDraft(saved), followUp: true }, saved),
    ).toBe(true);
  });

  it("holds a return page as it is saved", () => {
    const page = "https://portal.example.com/verified";
    expect(
      hostedDraftDirty({ ...hostedDraft(saved), returnUrl: page }, saved),
    ).toBe(true);
    expect(
      hostedDraftDirty({ ...hostedDraft(saved), returnUrl: "  " }, saved),
    ).toBe(false);
    expect(
      hostedToSave({ ...hostedDraft(saved), returnUrl: ` ${page} ` }),
    ).toEqual({ ...saved, returnUrl: page });
  });

  it("saves no return page on a flow that ends on its thank-you page", () => {
    const done = { ...saved, completion: "done" as const };
    const draft = {
      ...hostedDraft(done),
      returnUrl: "https://portal.example.com/verified",
    };
    expect(hostedToSave(draft)).toEqual(done);
    expect(hostedDraftDirty(draft, done)).toBe(false);
  });
});

describe("hosted page languages", () => {
  it("shows every language ticked when none is saved", () => {
    expect(selectedLocales([])).toEqual([...SUPPORTED_LANGUAGES]);
  });

  it("shows only the saved languages ticked", () => {
    expect(selectedLocales(["nl"])).toEqual(["nl"]);
  });

  it("saves every language ticked as none", () => {
    expect(savedLocales([...SUPPORTED_LANGUAGES])).toEqual([]);
  });

  it("saves a subset as ticked, in the order given", () => {
    expect(savedLocales(["nl"])).toEqual(["nl"]);
  });

  it("round-trips none and a subset", () => {
    expect(savedLocales(selectedLocales([]))).toEqual([]);
    expect(savedLocales(selectedLocales(["en"]))).toEqual(["en"]);
  });
});

describe("latestStepDecision", () => {
  const event = (over: Partial<AuditEvent>): AuditEvent => ({
    id: "e",
    occurredAt: "2026-10-29T10:00:00Z",
    action: "identity_proofing.address_reviewed",
    targetType: "identity_proofing_request",
    targetId: "r1",
    metadata: {},
    actor: null,
    actorLabel: null,
    ...over,
  });

  it("is the last address decision, with its reason", () => {
    const got = latestStepDecision(
      [
        event({ id: "a", metadata: { after: { reason: "first" } } }),
        event({ id: "x", action: "identity_proofing.result_read" }),
        event({
          id: "b",
          occurredAt: "2026-10-29T11:00:00Z",
          metadata: { after: { addressReview: "rejected", reason: "moved" } },
        }),
      ],
      "address",
    );
    expect(got).toEqual({
      by: null,
      at: "2026-10-29T11:00:00Z",
      reason: "moved",
    });
  });

  it("has no reason where the backend left it out, and none without a decision", () => {
    expect(
      latestStepDecision([event({ metadata: { after: {} } })], "address")
        ?.reason,
    ).toBeUndefined();
    expect(latestStepDecision([], "address")).toBeUndefined();
  });

  it("is the step's own review item decision", () => {
    const item = (kind: string, reason: string): AuditEvent =>
      event({
        action: "identity_proofing.review_item_decided",
        metadata: { after: { kind, state: "rejected", reason } },
      });
    const events = [item("employment", "benefit"), item("address", "moved")];
    expect(latestStepDecision(events, "employment")?.reason).toBe("benefit");
    expect(latestStepDecision(events, "address")?.reason).toBe("moved");
  });
});

describe("document scan message", () => {
  const scanUrl = "https://idscan.test/s/1";
  const frame = {};
  const message = (
    over: Partial<{ origin: string; source: unknown; data: unknown }>,
  ) => ({
    origin: "https://idscan.test",
    source: frame,
    data: { transactionId: "t1", state: "completed", resultId: "r1" },
    ...over,
  });

  it("reads a completed scan's transaction and result", () => {
    expect(documentScanMessage(message({}), scanUrl, frame)).toEqual({
      kind: "finished",
      transactionId: "t1",
      resultId: "r1",
    });
  });

  it("reads a failed or resultless scan as unfinished", () => {
    expect(
      documentScanMessage(
        message({ data: { transactionId: "t1", state: "failed" } }),
        scanUrl,
        frame,
      ),
    ).toEqual({ kind: "unfinished", transactionId: "t1" });
    expect(
      documentScanMessage(
        message({ data: { transactionId: "t1", state: "completed" } }),
        scanUrl,
        frame,
      ),
    ).toEqual({ kind: "unfinished", transactionId: "t1" });
  });

  it("ignores a message from another origin or window", () => {
    expect(
      documentScanMessage(
        message({ origin: "https://evil.test" }),
        scanUrl,
        frame,
      ),
    ).toBeUndefined();
    expect(
      documentScanMessage(message({ source: {} }), scanUrl, frame),
    ).toBeUndefined();
    expect(documentScanMessage(message({}), scanUrl, null)).toBeUndefined();
  });

  it("ignores a message without a transaction", () => {
    expect(
      documentScanMessage(message({ data: "ready" }), scanUrl, frame),
    ).toBeUndefined();
    expect(
      documentScanMessage(message({ data: null }), scanUrl, frame),
    ).toBeUndefined();
  });
});

describe("step reasons", () => {
  const reasons = {
    address: {
      en: "To send you the contract.",
      nl: "Om je het contract te sturen.",
    },
    diplomas: { en: "To check the job's requirements." },
  };

  it("keeps the reasons of the steps the flow asks", () => {
    const spec = flowSpecFromDraft(
      draft({ attributeReasons: reasons }),
      askedStepReasons({
        address: "required",
        diplomas: "off",
        employment: "off",
        vog: "off",
      }),
    );
    expect(spec.attributeReasons?.address).toEqual(reasons.address);
    expect(spec.attributeReasons?.diplomas).toBeUndefined();
  });

  it("names the asked steps", () => {
    expect(
      askedStepReasons({
        address: "off",
        diplomas: "required",
        employment: "always_review",
        vog: "off",
      }),
    ).toEqual(["diplomas", "employment"]);
  });
});

describe("requestRejectionReason", () => {
  it("names the level needed and the one reached", () => {
    expect(
      requestRejectionReason(
        {
          errorCode: "ASSURANCE_NOT_MET",
          requiredAssuranceLevel: "substantial",
          eidasLevel: "low",
        },
        t,
      ),
    ).toBe(
      "below the flow's required level: it needs eIDAS Substantial, this check reached eIDAS Low",
    );
    expect(
      requestRejectionReason(
        {
          errorCode: "ASSURANCE_NOT_MET",
          requiredAssuranceLevel: "substantial",
        },
        t,
      ),
    ).toBe(
      "below the flow's required level: it needs eIDAS Substantial, this check reached no eIDAS level",
    );
  });

  it("keeps the plain reason for other rejections", () => {
    expect(requestRejectionReason({ errorCode: "DOC_EXPIRED" }, t)).toBe(
      proofingRejectionReason("DOC_EXPIRED", t),
    );
  });
});
