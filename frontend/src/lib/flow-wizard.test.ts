import { describe, expect, it } from "vitest";
import {
  FLOW_TEMPLATES,
  flowAddons,
  wizardChanged,
  errorTarget,
  flowChecks,
  flowNotices,
  needsMissingReason,
  flowDelivery,
  flowJourney,
  newWizardState,
  resolveFlow,
  templateChoices,
  wizardDraft,
  wizardError,
  wizardModes,
  wizardStateFromDraft,
  withCheck,
} from "./flow-wizard";
import type { Need, WizardState } from "./flow-wizard";
import {
  FACE_PROVIDERS,
  FACE_PROVIDER_ID_SCAN,
  draftSteps,
  emptyFlowDraft,
  flowSpecFromDraft,
} from "./identity-proofing";

const LOCALES = ["en", "nl"];

// state with a reason in every language for every item it collects.
function explained(state: WizardState): WizardState {
  const attributeReasons = Object.fromEntries(
    [...wizardDraft(state).requestedAttributes].map((attribute) => [
      attribute,
      { en: "Why", nl: "Waarom" },
    ]),
  );
  return {
    ...state,
    draft: { ...state.draft, name: "Flow", attributeReasons },
  };
}

function withNeeds(state: WizardState, needs: Need[]): WizardState {
  return { ...state, choices: { ...state.choices, needs: new Set(needs) } };
}

describe("templates", () => {
  it.each(FLOW_TEMPLATES)("%s builds a flow the editor saves", (template) => {
    expect(
      wizardError(explained(newWizardState(template)), LOCALES),
    ).toBeNull();
  });

  it("Know your customer reads the chip and matches a live selfie in the Idem app", () => {
    const draft = wizardDraft(newWizardState("kyc"));
    expect(draftSteps(draft)).toEqual([
      "document_capture",
      "nfc_read",
      "face_verification",
    ]);
    expect(draft.chipAuthentication).toBe(true);
    expect(draft.liveness).toBe(true);
    expect(draft.idemApp).toBe(true);
    expect(draft.yiviApp).toBe(false);
    expect([...draft.requestedAttributes]).toEqual(["dg1"]);
  });

  it("No app needed runs in the browser alone", () => {
    const resolved = resolveFlow(newWizardState("browser"));
    const draft = wizardDraft(newWizardState("browser"));
    expect(resolved.browserOnly).toBe(true);
    expect(draft.documentAndChip).toBe(false);
    expect(draft.documentPhoto).toBe(true);
    expect(draft.faceProvider).toBe("idscan");
    expect(draft.idemApp || draft.yiviApp).toBe(false);
    expect(flowDelivery(resolved)).toBe("page");
  });

  it("an age check releases only the age", () => {
    const draft = wizardDraft(newWizardState("age"));
    expect([...draft.requestedAttributes]).toEqual(["age_over"]);
    expect(draft.faceVerification).toBe(false);
  });
});

describe("what the needs force", () => {
  const empty = newWizardState("empty");

  it("a diploma adds the name and drops the age check", () => {
    const state = withNeeds(empty, ["age", "diploma"]);
    const resolved = resolveFlow(state);
    expect(resolved.needs.has("details")).toBe(true);
    expect(resolved.needs.has("age")).toBe(false);
    expect(wizardModes(state).diplomas).toBe("required");
  });

  it("document photos next to a chip item photograph and read the chip", () => {
    const resolved = resolveFlow(withNeeds(empty, ["docImages", "bsn"]));
    expect(resolved.docFork).toBe("both");
  });

  it("a level forces the chip read over a photo", () => {
    const state: WizardState = {
      ...empty,
      choices: { ...templateChoices("empty"), level: "low", docFork: "photo" },
    };
    expect(resolveFlow(state).docFork).toBe("chip");
  });

  it("no document compares a selfie with the sender's photo in the Idem app", () => {
    const state: WizardState = {
      ...empty,
      choices: { ...templateChoices("empty"), docFork: "none" },
    };
    const resolved = resolveFlow(state);
    expect(resolved.refOnly).toBe(true);
    expect(resolved.face).toBe(true);
    expect(resolved.yiviBlock).toBe("reference");
    expect(resolved.idem).toBe(true);
    expect(flowDelivery(resolved)).toBe("api");
  });

  it("an age the Yivi app does not answer leaves it out", () => {
    const state = withNeeds(empty, ["age"]);
    const odd = { ...state, draft: { ...state.draft, ageOver: "30" } };
    expect(resolveFlow(odd).yiviBlock).toBe("age");
    expect(wizardDraft(odd).yiviApp).toBe(false);
  });

  it("the steps after the identity check follow the chip read", () => {
    const resolved = resolveFlow(
      withNeeds(empty, ["details", "address", "employment"]),
    );
    expect(flowJourney(resolved).map((step) => step.kind)).toEqual([
      "document",
      "address",
      "upload",
    ]);
  });
});

describe("editing", () => {
  it.each(FLOW_TEMPLATES)("reads %s back as the same flow", (template) => {
    const state = explained(newWizardState(template));
    const draft = wizardDraft(state);
    const modes = wizardModes(state);
    const again = wizardStateFromDraft(draft, modes);
    expect(flowSpecFromDraft(wizardDraft(again))).toEqual(
      flowSpecFromDraft(draft),
    );
    expect(wizardModes(again)).toEqual(modes);
  });

  it("sends each error to where it is fixed", () => {
    expect(errorTarget("name", true)).toEqual({ step: "review" });
    expect(errorTarget("name", false)).toEqual({ step: "start" });
    expect(errorTarget("reasons", true)).toEqual({ step: "explain" });
    expect(errorTarget("documentTypes", false)).toEqual({
      step: "review",
      section: "documents",
    });
  });
});

describe("editing", () => {
  const original = newWizardState("kyc");

  it("counts only a change that saves differently", () => {
    const edited = withNeeds(original, ["details", "holder", "address"]);
    expect(wizardChanged(original, edited)).toBe(true);
    expect(wizardChanged(original, original)).toBe(false);
  });

  it("compares document kinds as sets, not by order", () => {
    const kinds = [...original.draft.documentKinds].reverse();
    const reordered: WizardState = {
      ...original,
      draft: { ...original.draft, documentKinds: new Set(kinds) },
    };
    expect(wizardChanged(original, reordered)).toBe(false);
  });

  it("offers the copy check only below Substantial", () => {
    const addons = (state: WizardState) =>
      flowAddons(state).map(({ addon }) => addon);
    expect(addons(original)).not.toContain("chipAuth");
    expect(addons(newWizardState("address"))).toContain("chipAuth");
  });
});

describe("a stored photo flow matched against the sender's photo", () => {
  const draft = {
    ...emptyFlowDraft(),
    name: "x",
    documentAndChip: false,
    documentPhoto: true,
    faceVerification: true,
    faceProvider: FACE_PROVIDERS[0],
    idemApp: true,
    yiviApp: false,
  };
  const modes = {
    address: "off",
    diplomas: "off",
    employment: "off",
  } as const;
  const stored = wizardStateFromDraft(draft, modes);

  it("saves back unchanged", () => {
    expect(flowSpecFromDraft(wizardDraft(stored))).toEqual(
      flowSpecFromDraft(draft),
    );
    expect(resolveFlow(stored).reference).toBe(true);
  });

  it("moves the selfie to the browser when chosen, as a change", () => {
    const moved: WizardState = {
      ...stored,
      choices: { ...stored.choices, faceWhere: "browser" },
    };
    expect(wizardDraft(moved).faceProvider).toBe(FACE_PROVIDER_ID_SCAN);
    expect(wizardChanged(stored, moved)).toBe(true);
  });

  it("is not offered to a new flow", () => {
    const fresh = newWizardState("empty");
    const photo: WizardState = {
      ...fresh,
      choices: {
        ...fresh.choices,
        needs: new Set(["holder"]),
        docFork: "photo",
      },
    };
    expect(resolveFlow(photo).faceWhere).toBe("browser");
  });
});

describe("apps", () => {
  it("uses no app when no step needs one, whatever is chosen", () => {
    const fresh = newWizardState("empty");
    const photo: WizardState = {
      ...fresh,
      choices: { ...fresh.choices, docFork: "photo", yivi: true, idem: true },
    };
    const resolved = resolveFlow(photo);
    expect([resolved.browserOnly, resolved.yivi, resolved.idem]).toEqual([
      true,
      false,
      false,
    ]);
    expect(flowJourney(resolved).map((step) => step.kind)).toEqual(["photo"]);
  });

  it("takes the service's answer on the apps over its own", () => {
    const resolved = resolveFlow(newWizardState("kyc"));
    const checked = withCheck(resolved, {
      browserOnly: false,
      yiviApp: false,
      idemApp: false,
    });
    expect([checked.yivi, checked.idem, checked.noApp]).toEqual([
      false,
      false,
      true,
    ]);
    expect(withCheck(resolved, undefined)).toBe(resolved);
  });

  it("keeps the Yivi app off where it would skip the selfie or the chip", () => {
    const kyc = newWizardState("kyc");
    const low: WizardState = {
      ...kyc,
      choices: { ...kyc.choices, level: "low" },
    };
    expect(resolveFlow(low).yiviBlock).toBe("appStep");
    expect(resolveFlow(low).yivi).toBe(false);
    expect(resolveFlow(newWizardState("address")).yivi).toBe(true);
  });

  it("asks for a document when only BRP data meets a selfie in the app", () => {
    const kyc = newWizardState("kyc");
    const brpOnly: WizardState = {
      ...kyc,
      choices: { ...kyc.choices, level: "low" },
      draft: {
        ...kyc.draft,
        name: "x",
        personalData: true,
        documentKinds: new Set(),
      },
    };
    expect(resolveFlow(brpOnly).personalData).toBe(false);
    expect(wizardError(brpOnly, LOCALES)).toBe("documentTypes");
  });
});

describe("review", () => {
  it("heads the flow with what it checks, not the example", () => {
    expect(flowChecks(resolveFlow(newWizardState("kyc")))).toEqual([
      "identity",
      "selfie",
    ]);
    const ageOnly = withNeeds(newWizardState("kyc"), ["age"]);
    expect(flowChecks(resolveFlow(ageOnly))).toEqual(["age"]);
  });

  it("warns that an age check without a selfie passes anyone's document", () => {
    const age = newWizardState("age");
    expect(flowNotices(age, resolveFlow(age))).toContain("ageNoSelfie");
    const withSelfie = withNeeds(age, ["age", "holder"]);
    expect(flowNotices(withSelfie, resolveFlow(withSelfie))).not.toContain(
      "ageNoSelfie",
    );
  });

  it("says Substantial turned the Yivi app off", () => {
    const kyc = newWizardState("kyc");
    expect(flowNotices(kyc, resolveFlow(kyc))).toContain("substantialYivi");
  });

  it("lists each item still without a reason", () => {
    const kyc = newWizardState("kyc");
    const resolved = resolveFlow(kyc);
    expect(needsMissingReason(wizardDraft(kyc), resolved, LOCALES)).toEqual([
      "details",
    ]);
    const done = explained(kyc);
    expect(
      needsMissingReason(wizardDraft(done), resolveFlow(done), LOCALES),
    ).toEqual([]);
  });
});
