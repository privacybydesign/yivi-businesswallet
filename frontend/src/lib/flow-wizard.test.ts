import { describe, expect, it } from "vitest";
import {
  FLOW_TEMPLATES,
  choicesEdited,
  flowAddons,
  wizardChanged,
  withBuiltDraft,
  withLevel,
  withTemplate,
  errorTarget,
  flowChecks,
  flowNotices,
  needsMissingReason,
  flowDelivery,
  flowJourney,
  newWizardState,
  resolveFlow,
  templateChoices,
  untouchedSettings,
  wizardDraft,
  wizardError,
  wizardModes,
  wizardStateFromDraft,
  withCheck,
  yiviCheckNotes,
  yiviCannotGive,
  yiviDifferences,
  requiredByLevel,
  yiviSkipsFaceCheck,
} from "./flow-wizard";
import type { Need, WizardState } from "./flow-wizard";
import {
  FACE_PROVIDERS,
  FACE_PROVIDER_ID_SCAN,
  draftFromFlow,
  draftSteps,
  emptyFlowDraft,
  flowSpecFromDraft,
} from "./identity-proofing";
import type { EditableFlow } from "./identity-proofing";

const LOCALES = ["en", "nl"];
// Starting from scratch with nothing ticked gives no step to save.
const SAVABLE_TEMPLATES = FLOW_TEMPLATES.filter(
  (template) => template !== "empty",
);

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
  it.each(SAVABLE_TEMPLATES)(
    "%s builds a flow the editor saves",
    (template) => {
      expect(
        wizardError(explained(newWizardState(template)), LOCALES),
      ).toBeNull();
    },
  );

  it("Know your customer reads the chip and matches a live selfie, in the Idem app or the Yivi app", () => {
    const draft = wizardDraft(newWizardState("kyc"));
    expect(draftSteps(draft)).toEqual([
      "document_capture",
      "nfc_read",
      "face_verification",
    ]);
    expect(draft.chipAuthentication).toBe(true);
    expect(draft.liveness).toBe(true);
    expect(draft.idemApp).toBe(true);
    expect(draft.yiviApp).toBe(true);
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

describe("picking another example", () => {
  const kyc = newWizardState("kyc");

  it("counts no edit while the choices are the example's", () => {
    expect(choicesEdited(kyc)).toBe(false);
    expect(choicesEdited(withTemplate(kyc, "age"))).toBe(false);
  });

  it("counts another level or need as an edit", () => {
    const low: WizardState = {
      ...kyc,
      choices: { ...kyc.choices, level: "low" },
    };
    expect(choicesEdited(low)).toBe(true);
    expect(choicesEdited(withNeeds(kyc, ["details"]))).toBe(true);
    expect(choicesEdited(withNeeds(kyc, ["holder", "details"]))).toBe(false);
  });

  it("leaves the name and reasons out", () => {
    const named: WizardState = { ...kyc, draft: { ...kyc.draft, name: "X" } };
    expect(choicesEdited(named)).toBe(false);
  });

  it("compares a flow without an example with an empty start", () => {
    const none: WizardState = { ...newWizardState("empty"), template: null };
    expect(choicesEdited(none)).toBe(false);
    expect(choicesEdited(withNeeds(none, ["age"]))).toBe(true);
  });
});

describe("unsaved work in a new flow", () => {
  it.each(FLOW_TEMPLATES)("%s untouched holds nothing to lose", (template) => {
    const fresh = newWizardState(template);
    expect(wizardChanged(withBuiltDraft(fresh), fresh)).toBe(false);
  });

  it("a typed name or another need is work to lose", () => {
    const fresh = newWizardState();
    const named: WizardState = {
      ...fresh,
      draft: { ...fresh.draft, name: "Flow" },
    };
    expect(wizardChanged(withBuiltDraft(fresh), named)).toBe(true);
    expect(
      wizardChanged(withBuiltDraft(fresh), withNeeds(fresh, ["age"])),
    ).toBe(true);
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
    const resolved = resolveFlow(withNeeds(empty, ["docImages", "chipPhoto"]));
    expect(resolved.docFork).toBe("both");
  });

  it("the BSN reads the chip with BRP data too, which no document leaves unshared", () => {
    const withBsn = withNeeds(empty, ["bsn"]);
    const resolved = resolveFlow({
      ...withBsn,
      draft: { ...withBsn.draft, personalData: true },
      choices: { ...withBsn.choices, docFork: "none" },
    });
    expect(resolved.chipForced).toBe(true);
    expect(resolved.needs.has("bsn")).toBe(true);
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

  it("a VOG reads the name, asks no review and uploads after the chip", () => {
    const state = withNeeds(empty, ["vog"]);
    const resolved = resolveFlow(state);
    expect(resolved.needs.has("details")).toBe(true);
    expect(wizardModes(state).vog).toBe("required");
    expect(wizardModes(empty).vog).toBe("off");
    expect(flowJourney(resolved)).toContainEqual({
      kind: "upload",
      document: "vog",
    });
    expect(flowChecks(resolved)).toContain("vog");
  });

  it("reads a stored VOG back as the need", () => {
    const state = withNeeds(empty, ["vog"]);
    const again = wizardStateFromDraft(wizardDraft(state), wizardModes(state));
    expect(again.choices.needs.has("vog")).toBe(true);
    expect(wizardModes(again).vog).toBe("required");
  });

  it("the steps after the identity check follow the chip read", () => {
    const state = withNeeds(empty, ["details", "address", "employment"]);
    const resolved = resolveFlow({
      ...state,
      choices: { ...state.choices, docFork: "chip" },
    });
    expect(flowJourney(resolved).map((step) => step.kind)).toEqual([
      "document",
      "address",
      "upload",
    ]);
  });
});

describe("a flow without a level follows the ticks", () => {
  const empty = newWizardState("empty");
  const choose = (
    state: WizardState,
    patch: Partial<WizardState["choices"]>,
  ): WizardState => ({ ...state, choices: { ...state.choices, ...patch } });

  it("photographs the document and takes the selfie in the browser when document photos are ticked", () => {
    const resolved = resolveFlow(
      withNeeds(empty, ["details", "holder", "selfie", "docImages"]),
    );
    expect(resolved.docFork).toBe("photo");
    expect(resolved.faceWhere).toBe("browser");
    expect([resolved.browserOnly, resolved.yivi, resolved.idem]).toEqual([
      true,
      false,
      false,
    ]);
  });

  it("leaves how the document is shown open until it is picked", () => {
    const details = withNeeds(empty, ["details"]);
    expect(resolveFlow(details).methodOpen).toBe(true);
    const chip = resolveFlow(choose(details, { docFork: "chip" }));
    expect(chip.methodOpen).toBe(false);
    expect(chip.docFork).toBe("chip");
  });

  it("reads the chip when a level is set", () => {
    const resolved = resolveFlow(
      choose(withNeeds(empty, ["details"]), { level: "low" }),
    );
    expect(resolved.docFork).toBe("chip");
    expect(resolved.methodOpen).toBe(false);
  });

  it("reads the BSN off the document photo when document photos are ticked, else from the chip", () => {
    expect(resolveFlow(withNeeds(empty, ["bsn", "docImages"])).docFork).toBe(
      "photo",
    );
    expect(resolveFlow(withNeeds(empty, ["bsn"])).docFork).toBe("chip");
  });

  it("leaves where the selfie is taken open next to the chip and the photo until it is picked", () => {
    const both = choose(withNeeds(empty, ["details", "holder"]), {
      docFork: "both",
    });
    expect(resolveFlow(both).faceWhereOpen).toBe(true);
    expect(
      resolveFlow(choose(both, { faceWhere: "browser" })).faceWhereOpen,
    ).toBe(false);
  });

  it("leaves the selfie place open at a level that does not decide it, until it is picked", () => {
    const low = choose(withNeeds(empty, ["details", "holder", "docImages"]), {
      level: "low",
    });
    expect(resolveFlow(low).faceWhereOpen).toBe(true);
    expect(
      resolveFlow(choose(low, { faceWhere: "browser" })).faceWhereOpen,
    ).toBe(false);
    expect(
      resolveFlow(choose(low, { level: "substantial" })).faceWhereOpen,
    ).toBe(false);
  });

  it("shows no document or selfie step while how the document is shown is open", () => {
    const holder = withNeeds(empty, ["details", "holder"]);
    const brp = { ...holder, draft: { ...holder.draft, personalData: true } };
    expect(flowJourney(resolveFlow(brp)).map((step) => step.kind)).toEqual([]);
  });

  it("shows no selfie step while where it is taken is open", () => {
    const both = choose(withNeeds(empty, ["details", "holder"]), {
      docFork: "both",
    });
    expect(flowJourney(resolveFlow(both)).map((step) => step.kind)).toEqual([
      "document",
      "photo",
    ]);
  });

  it("has no step with nothing ticked", () => {
    const resolved = resolveFlow(empty);
    expect(flowJourney(resolved)).toEqual([]);
    expect(resolved.refOnly).toBe(false);
  });
});

describe("editing", () => {
  it.each(SAVABLE_TEMPLATES)("reads %s back as the same flow", (template) => {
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
    expect(errorTarget("documentTypes", false)).toEqual({ step: "how" });
    expect(errorTarget("apps", true)).toEqual({ step: "how" });
    expect(errorTarget("assuranceLevel", true)).toEqual({ step: "start" });
  });
});

describe("an empty flow asks what an example fills in", () => {
  const empty = newWizardState("empty");
  const chip = withNeeds(
    { ...empty, choices: { ...empty.choices, docFork: "chip" } },
    ["details"],
  );
  const withApp = (app: "yivi" | "idem"): WizardState => ({
    ...chip,
    choices: { ...chip.choices, [app]: true },
  });

  it("leaves the apps open until one is picked", () => {
    expect(resolveFlow(chip).appsOpen).toBe(true);
    const idem = resolveFlow(withApp("idem"));
    expect([idem.appsOpen, idem.idem, idem.yivi]).toEqual([false, true, false]);
  });

  it("asks no app of a flow the browser runs alone", () => {
    const photo: WizardState = {
      ...chip,
      choices: { ...chip.choices, docFork: "photo" },
    };
    expect(resolveFlow(photo).appsOpen).toBe(false);
  });

  it("accepts no document or country until picked", () => {
    expect(empty.draft.documentKinds.size).toBe(0);
    expect(resolveFlow(chip).countriesOpen).toBe(true);
    const answered: WizardState = {
      ...chip,
      choices: { ...chip.choices, countriesChosen: true },
    };
    expect(resolveFlow(answered).countriesOpen).toBe(false);
  });

  it("asks no document of a flow that only compares a selfie", () => {
    const selfie = withNeeds(
      {
        ...empty,
        choices: { ...empty.choices, docFork: "none" },
        draft: { ...empty.draft, name: "x" },
      },
      ["holder"],
    );
    expect(resolveFlow(selfie).countriesOpen).toBe(false);
    expect(wizardError(selfie, LOCALES)).toBeNull();
  });

  it("leaves nothing open in an example or a stored flow", () => {
    const kyc = resolveFlow(newWizardState("kyc"));
    expect([kyc.appsOpen, kyc.countriesOpen]).toEqual([false, false]);
    const stored = resolveFlow(
      wizardStateFromDraft(wizardDraft(newWizardState("browser")), {
        address: "off",
        diplomas: "off",
        employment: "off",
        vog: "off",
      }),
    );
    expect([stored.appsOpen, stored.countriesOpen]).toEqual([false, false]);
  });

  it("sets the documents of the example picked, and counts them as edits", () => {
    const kyc = withTemplate(empty, "kyc");
    expect(kyc.draft.documentKinds.size).toBeGreaterThan(0);
    expect(choicesEdited(kyc)).toBe(false);
    const passport: WizardState = {
      ...kyc,
      draft: { ...kyc.draft, documentKinds: new Set(["passport"]) },
    };
    expect(choicesEdited(passport)).toBe(true);
    expect(withTemplate(passport, "empty").draft.documentKinds.size).toBe(0);
  });
});

describe("editing", () => {
  const fresh = newWizardState("kyc");
  const original = wizardStateFromDraft(wizardDraft(fresh), wizardModes(fresh));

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

describe("a stored browser-only flow", () => {
  // Like "Id. scan test": only the document photo, so no app runs it.
  const draft = {
    ...emptyFlowDraft(),
    name: "x",
    documentAndChip: false,
    documentPhoto: true,
    faceVerification: false,
    idemApp: false,
    yiviApp: false,
  };
  const modes = {
    address: "off",
    diplomas: "off",
    employment: "off",
    vog: "off",
  } as const;

  it("runs in both apps once Substantial adds an app step", () => {
    const stored = wizardStateFromDraft(draft, modes);
    const substantial: WizardState = {
      ...stored,
      choices: { ...stored.choices, level: "substantial" },
    };
    const resolved = resolveFlow(substantial);
    expect(resolved.yivi).toBe(true);
    expect(resolved.idem).toBe(true);
  });
});

describe("a stored flow keeps its steps when opened", () => {
  const modes = {
    address: "off",
    diplomas: "off",
    employment: "off",
    vog: "off",
  } as const;

  it("adds no chip read to a photo flow that asks the BSN", () => {
    const draft = {
      ...emptyFlowDraft(),
      name: "x",
      documentAndChip: false,
      documentPhoto: true,
      faceVerification: false,
      requestedAttributes: new Set(["dg1", "dg11"]),
      bsnPolicy: "retrieve" as const,
    };
    const resolved = resolveFlow(wizardStateFromDraft(draft, modes));
    expect(resolved.needs.has("bsn")).toBe(true);
    expect([resolved.chip, resolved.photo]).toEqual([false, true]);
  });

  it("adds no document photo to a chip flow whose scan releases the document image", () => {
    const draft = {
      ...emptyFlowDraft(),
      name: "x",
      documentAndChip: true,
      documentPhoto: false,
      requestedAttributes: new Set(["dg1", "document_image"]),
    };
    const resolved = resolveFlow(wizardStateFromDraft(draft, modes));
    expect([resolved.chip, resolved.photo]).toEqual([true, false]);
  });

  it("leaves no question open in a flow without a level, and no change", () => {
    const draft = {
      ...emptyFlowDraft(),
      name: "x",
      documentAndChip: true,
      documentPhoto: true,
      faceVerification: true,
      requestedAttributes: new Set(["dg1"]),
    };
    const opened = wizardStateFromDraft(draft, modes);
    const resolved = resolveFlow(opened);
    expect([resolved.methodOpen, resolved.faceWhereOpen]).toEqual([
      false,
      false,
    ]);
    expect(wizardChanged(opened, opened)).toBe(false);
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
    vog: "off",
  } as const;
  const stored = wizardStateFromDraft(draft, modes);

  it("saves back unchanged", () => {
    expect({
      ...flowSpecFromDraft(wizardDraft(stored)),
      chosen: undefined,
    }).toEqual(flowSpecFromDraft(draft));
    expect(resolveFlow(stored).reference).toBe(true);
  });

  it("counts what opening alone would save differently as a change", () => {
    const both = wizardStateFromDraft({ ...draft, yiviApp: true }, modes);
    expect(wizardDraft(both).yiviApp).toBe(false);
    expect(wizardChanged(both, both)).toBe(true);
    expect(wizardChanged(stored, stored)).toBe(false);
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

  it("keeps the Yivi app on below Substantial with a selfie in the app, and says it runs no face check", () => {
    const kyc = newWizardState("kyc");
    const low: WizardState = {
      ...kyc,
      choices: { ...kyc.choices, level: "low" },
    };
    expect(resolveFlow(low).yiviBlock).toBeNull();
    expect(resolveFlow(low).yivi).toBe(true);
    expect(yiviSkipsFaceCheck(low, resolveFlow(low))).toBe(true);
    expect(yiviSkipsFaceCheck(kyc, resolveFlow(kyc))).toBe(false);
    expect(yiviCheckNotes(resolveFlow(low), false)).toEqual(["issuerChip"]);
    expect(resolveFlow(newWizardState("address")).yivi).toBe(true);
  });

  it("keeps BRP data below Substantial with a selfie in the app, as the backend does", () => {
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
    expect(resolveFlow(brpOnly).personalData).toBe(true);
    expect(resolveFlow(brpOnly).yivi).toBe(true);
    expect(wizardError(brpOnly, LOCALES)).not.toBe("documentTypes");
  });

  it("keeps BRP data at Substantial, which its DigiD level can reach", () => {
    const kyc = newWizardState("kyc");
    const brpOnly: WizardState = {
      ...kyc,
      draft: {
        ...kyc.draft,
        name: "x",
        personalData: true,
        documentKinds: new Set(),
      },
    };
    expect(kyc.choices.level).toBe("substantial");
    expect(resolveFlow(brpOnly).personalData).toBe(true);
    expect(resolveFlow(brpOnly).yivi).toBe(true);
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

  it("keeps the Yivi app at Substantial, whose credential shows the chip and face checks", () => {
    const kyc = newWizardState("kyc");
    const resolved = resolveFlow(kyc);
    expect(kyc.choices.level).toBe("substantial");
    expect(resolved.yiviBlock).toBeNull();
    expect(resolved.yivi).toBe(true);
  });

  it.each(["faceScores", "selfie"] as const)(
    "keeps the Yivi app at Substantial when the flow asks for the %s, and says it is not shared",
    (need) => {
      const asks = withNeeds(newWizardState("kyc"), [
        "details",
        "holder",
        need,
      ]);
      const resolved = resolveFlow(asks);
      expect(resolved.yiviBlock).toBeNull();
      expect(resolved.yivi).toBe(true);
      expect(yiviDifferences(need, resolved)).toEqual(["noSelfie"]);
    },
  );

  it.each(["bsn", "chipPhoto", "chipChecks"] as const)(
    "keeps the Yivi app when the flow asks for the %s",
    (need) => {
      const asks = withNeeds(newWizardState("empty"), ["details", need]);
      expect(resolveFlow(asks).yivi).toBe(true);
    },
  );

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

describe("one setting per item", () => {
  it("adds a face check only through the holder item", () => {
    const low = withNeeds(newWizardState("empty"), ["details"]);
    const offered = flowAddons({
      ...low,
      choices: { ...low.choices, level: "low" },
    }).map(({ addon }) => addon as string);
    expect(offered).not.toContain("face");
  });

  it.each(["selfie", "chipPhoto"] as const)(
    "keeps the face photos when the flow asks for the %s",
    (need) => {
      const asks = withNeeds(newWizardState("kyc"), [
        "details",
        "holder",
        need,
      ]);
      expect(wizardDraft(asks).keepFacePhotos).toBe(true);
      expect(wizardDraft(newWizardState("kyc")).keepFacePhotos).toBe(false);
    },
  );

  it("keeps the BSN when the flow asks for it, and leaves it out otherwise", () => {
    const asks = withNeeds(newWizardState("kyc"), ["details", "holder", "bsn"]);
    expect(wizardDraft(asks).bsnPolicy).toBe("mask");
    const full = { ...asks, draft: { ...asks.draft, bsnPolicy: "retrieve" } };
    expect(wizardDraft(full as WizardState).bsnPolicy).toBe("retrieve");
    const dropped = withNeeds(full as WizardState, ["details", "holder"]);
    expect(wizardDraft(dropped).bsnPolicy).toBe("omit");
  });

  it("blurs document photos as set, whatever the BSN setting", () => {
    const photos = withNeeds(newWizardState("kyc"), [
      "details",
      "holder",
      "docImages",
      "bsn",
    ]);
    expect(wizardDraft(photos).blackOutBsn).toBe(true);
    const full: WizardState = {
      ...photos,
      draft: { ...photos.draft, bsnPolicy: "retrieve" },
    };
    expect(wizardDraft(full).blackOutBsn).toBe(true);
    const shown: WizardState = {
      ...photos,
      draft: { ...photos.draft, blackOutBsn: false },
    };
    expect(wizardDraft(shown).blackOutBsn).toBe(false);
  });

  it("blurs the portrait on document photos as set, whatever face photos it keeps", () => {
    const selfie = withNeeds(newWizardState("kyc"), [
      "details",
      "holder",
      "docImages",
      "selfie",
    ]);
    expect(wizardDraft(selfie)).toMatchObject({
      keepFacePhotos: true,
      blackOutPortrait: true,
    });
    const photos = withNeeds(newWizardState("kyc"), ["details", "docImages"]);
    const shown: WizardState = {
      ...photos,
      draft: { ...photos.draft, blackOutPortrait: false },
    };
    expect(wizardDraft(shown)).toMatchObject({
      keepFacePhotos: false,
      blackOutPortrait: false,
    });
  });

  it("keeps the portrait of a stored photo flow visible without keeping face photos", () => {
    const opened = wizardStateFromDraft(
      {
        ...wizardDraft(newWizardState("kyc")),
        documentAndChip: false,
        faceVerification: false,
        documentPhoto: true,
        keepFacePhotos: true,
        blackOutPortrait: false,
      },
      { address: "off", diplomas: "off", employment: "off", vog: "off" },
    );
    expect(wizardDraft(opened)).toMatchObject({
      keepFacePhotos: false,
      blackOutPortrait: false,
    });
  });

  it("keeps the blur of a stored photo flow", () => {
    const opened = (bsnPolicy: "mask" | "retrieve", blackOutBsn: boolean) =>
      wizardDraft(
        wizardStateFromDraft(
          {
            ...wizardDraft(newWizardState("kyc")),
            documentPhoto: true,
            bsnPolicy,
            blackOutBsn,
          },
          { address: "off", diplomas: "off", employment: "off", vog: "off" },
        ),
      ).blackOutBsn;
    expect(opened("retrieve", true)).toBe(true);
    expect(opened("mask", false)).toBe(false);
  });

  it("reads no chip for the BSN of a stored face-only flow that accepts BRP data", () => {
    const stored = {
      ...emptyFlowDraft(),
      name: "Face only",
      documentAndChip: false,
      faceVerification: true,
      personalData: true,
      documentKinds: new Set(["passport"] as const),
      bsnPolicy: "mask" as const,
      requestedAttributes: new Set<string>(["outcome_only"]),
    };
    const saved = wizardDraft(
      wizardStateFromDraft(stored, {
        address: "off",
        diplomas: "off",
        employment: "off",
        vog: "off",
      }),
    );
    expect(saved.documentAndChip).toBe(false);
    expect(saved.faceVerification).toBe(true);
  });

  it("leaves the BSN out of a stored flow with no source for it, on the first save", () => {
    const modes = {
      address: "off",
      diplomas: "off",
      employment: "off",
      vog: "off",
    } as const;
    const stored = {
      ...emptyFlowDraft(),
      name: "Face only",
      documentAndChip: false,
      faceVerification: true,
      personalData: true,
      documentKinds: new Set(["passport"] as const),
      bsnPolicy: "mask" as const,
      requestedAttributes: new Set<string>(["outcome_only"]),
    };
    const once = wizardDraft(wizardStateFromDraft(stored, modes));
    expect(once.personalData).toBe(false);
    expect(once.bsnPolicy).toBe("omit");
    expect(once.requestedAttributes.has("dg11")).toBe(false);
    expect(wizardDraft(wizardStateFromDraft(once, modes))).toEqual(once);
  });

  it("keeps the BSN of a stored BRP flow that asks no chip BSN", () => {
    const stored = {
      ...wizardDraft(newWizardState("kyc")),
      personalData: true,
      bsnPolicy: "retrieve" as const,
    };
    const opened = wizardStateFromDraft(stored, {
      address: "off",
      diplomas: "off",
      employment: "off",
      vog: "off",
    });
    expect(opened.choices.needs.has("bsn")).toBe(true);
    expect(wizardDraft(opened).bsnPolicy).toBe("retrieve");
  });

  it("keeps the BSN of a stored chip and photo flow that asks no chip BSN", () => {
    const stored = {
      ...wizardDraft(newWizardState("kyc")),
      documentPhoto: true,
      bsnPolicy: "retrieve" as const,
      blackOutBsn: false,
    };
    const opened = wizardStateFromDraft(stored, {
      address: "off",
      diplomas: "off",
      employment: "off",
      vog: "off",
    });
    const saved = wizardDraft(opened);
    expect(saved.bsnPolicy).toBe("retrieve");
    expect(saved.blackOutBsn).toBe(false);
    expect(saved.requestedAttributes.has("dg11")).toBe(true);
  });

  it("reads a stored flow that leaves the BSN out as not asking for it", () => {
    const stored = wizardDraft(
      withNeeds(newWizardState("kyc"), ["details", "holder", "bsn"]),
    );
    const opened = wizardStateFromDraft(
      { ...stored, bsnPolicy: "omit" },
      { address: "off", diplomas: "off", employment: "off", vog: "off" },
    );
    expect(opened.choices.needs.has("bsn")).toBe(false);
  });
});

describe("what differs with the Yivi app", () => {
  it("the same document details, and at Substantial no face check in the session", () => {
    const resolved = resolveFlow(newWizardState("kyc"));
    expect(resolved.yivi && resolved.idem).toBe(true);
    expect(yiviDifferences("details", resolved)).toEqual([]);
    expect(yiviDifferences("holder", resolved)).toEqual(["faceCheck"]);
    expect(yiviDifferences("age", resolved)).toEqual([]);
  });

  it("what the Yivi app gives of the chip items", () => {
    const resolved = resolveFlow(
      withNeeds(newWizardState("empty"), [
        "details",
        "bsn",
        "chipPhoto",
        "chipChecks",
      ]),
    );
    expect(yiviDifferences("bsn", resolved)).toEqual(["notShared"]);
    expect(yiviDifferences("chipPhoto", resolved, true)).toEqual(["appPhoto"]);
    expect(yiviDifferences("chipChecks", resolved)).toEqual(["issuerChecks"]);
  });

  it("no difference for a chip photo no app keeps", () => {
    const resolved = resolveFlow(
      withNeeds(newWizardState("empty"), ["details", "chipPhoto"]),
    );
    expect(yiviDifferences("chipPhoto", resolved, false)).toEqual([]);
    expect(yiviCannotGive(resolved, false)).toEqual([]);
  });

  it("no document at all with BRP data", () => {
    const kyc = newWizardState("kyc");
    const brp: WizardState = {
      ...kyc,
      draft: { ...kyc.draft, personalData: true },
    };
    expect(yiviDifferences("details", resolveFlow(brp))).toEqual([
      "personalData",
    ]);
  });

  it("nothing where the Yivi app does not run, or both run the same face check", () => {
    const kyc = newWizardState("kyc");
    const idemOnly: WizardState = {
      ...kyc,
      choices: { ...kyc.choices, yivi: false },
    };
    expect(resolveFlow(idemOnly).yivi).toBe(false);
    expect(yiviDifferences("details", resolveFlow(idemOnly))).toEqual([]);
    expect(yiviDifferences("holder", resolveFlow(idemOnly))).toEqual([]);

    const browserSelfie = resolveFlow({
      ...kyc,
      choices: {
        ...kyc.choices,
        level: "low",
        docFork: "both",
        faceWhere: "browser",
      },
    });
    expect(browserSelfie.yivi && browserSelfie.faceWhere).toBe("browser");
    expect(yiviDifferences("holder", browserSelfie)).toEqual([]);
  });

  it("only the BRP data where the flow accepts no document", () => {
    const address = newWizardState("address");
    const brpOnly: WizardState = {
      ...address,
      draft: {
        ...address.draft,
        personalData: true,
        documentKinds: new Set(),
      },
    };
    expect(resolveFlow(brpOnly).personalData).toBe(true);
    expect(yiviDifferences("details", resolveFlow(brpOnly))).toEqual([
      "personalData",
    ]);
  });

  it("nothing for a selfie taken in the browser or a BSN read off the document photo", () => {
    const empty = newWizardState("empty");
    const resolved = resolveFlow({
      ...empty,
      choices: {
        ...empty.choices,
        needs: new Set<Need>(["details", "bsn", "selfie", "faceScores"]),
        docFork: "both",
        faceWhere: "browser",
      },
    });
    expect(resolved.yivi && resolved.photo).toBe(true);
    expect(resolved.faceWhere).toBe("browser");
    expect(yiviDifferences("selfie", resolved)).toEqual([]);
    expect(yiviDifferences("faceScores", resolved)).toEqual([]);
    expect(yiviDifferences("bsn", resolved)).toEqual([]);
  });

  it("only DigiD checked where the flow accepts no document", () => {
    const kyc = newWizardState("kyc");
    const brpOnly = resolveFlow({
      ...kyc,
      draft: { ...kyc.draft, personalData: true, documentKinds: new Set() },
    });
    expect(brpOnly.idemBlock).toBe("personalData");
    expect(yiviCheckNotes(brpOnly)).toEqual(["digid"]);
  });

  it("lists the items the Yivi app cannot give", () => {
    const asks = resolveFlow(
      withNeeds(newWizardState("kyc"), ["details", "holder", "selfie", "bsn"]),
    );
    expect(asks.yivi).toBe(true);
    expect(yiviCannotGive(asks)).toEqual(["bsn", "selfie"]);
    expect(yiviCannotGive(resolveFlow(newWizardState("kyc")))).toEqual([]);
  });

  it("the registered address from the app instead of a typed one", () => {
    const resolved = resolveFlow(newWizardState("address"));
    expect(resolved.yivi).toBe(true);
    expect(yiviDifferences("address", resolved)).toEqual(["registeredAddress"]);
  });

  it("the checks ran at the issuer, or at DigiD for BRP data", () => {
    const kyc = newWizardState("kyc");
    expect(yiviCheckNotes(resolveFlow(kyc))).toEqual(["issuerChipFace"]);
    const brp: WizardState = {
      ...kyc,
      draft: { ...kyc.draft, personalData: true },
    };
    expect(yiviCheckNotes(resolveFlow(brp))).toEqual([
      "issuerChipFace",
      "digid",
    ]);
    const low: WizardState = {
      ...kyc,
      choices: { ...kyc.choices, level: "low", needs: new Set(["details"]) },
    };
    expect(resolveFlow(low).yivi).toBe(true);
    expect(yiviCheckNotes(resolveFlow(low))).toEqual(["issuerChip"]);
    const idemOnly: WizardState = {
      ...kyc,
      choices: { ...kyc.choices, yivi: false },
    };
    expect(yiviCheckNotes(resolveFlow(idemOnly))).toEqual([]);
  });
});

describe("requiredByLevel", () => {
  it("names what each level makes the flow check", () => {
    expect(requiredByLevel("")).toEqual([]);
    expect(requiredByLevel("low")).toEqual(["passiveAuth"]);
    expect(requiredByLevel("substantial")).toEqual([
      "passiveAuth",
      "chipAuth",
      "faceMatch",
      "liveness",
    ]);
  });
});

describe("untouchedSettings", () => {
  it("is all three for a new draft", () => {
    expect(untouchedSettings(emptyFlowDraft())).toEqual(
      new Set(["documents", "privacy", "sending"]),
    );
  });

  it("drops privacy when the retention changes", () => {
    const draft = { ...emptyFlowDraft(), retentionSeconds: 3600 };
    expect(untouchedSettings(draft)).toEqual(new Set(["documents", "sending"]));
  });

  it("drops privacy when the portrait is shown", () => {
    const draft = { ...emptyFlowDraft(), blackOutPortrait: false };
    expect(untouchedSettings(draft)).toEqual(new Set(["documents", "sending"]));
  });

  it("drops documents when a country is added", () => {
    const draft = {
      ...emptyFlowDraft(),
      countryScope: "only" as const,
      issuingCountries: ["NL"],
    };
    expect(untouchedSettings(draft)).toEqual(new Set(["privacy", "sending"]));
  });

  it("keeps privacy when the selfie is ticked on Wat je nodig hebt", () => {
    const draft = wizardDraft(withNeeds(newWizardState("empty"), ["selfie"]));
    expect(untouchedSettings(draft).has("privacy")).toBe(true);
  });

  it("drops documents when BRP data is ticked", () => {
    const draft = { ...emptyFlowDraft(), personalData: true };
    expect(untouchedSettings(draft).has("documents")).toBe(false);
  });

  it("drops documents when another document type is added", () => {
    const draft = { ...emptyFlowDraft(), otherDocumentTypes: ["IR"] };
    expect(untouchedSettings(draft).has("documents")).toBe(false);
  });

  it("drops sending when the link lifetime changes", () => {
    const draft = { ...emptyFlowDraft(), sessionTtlSeconds: 600 };
    expect(untouchedSettings(draft)).toEqual(new Set(["documents", "privacy"]));
  });
});

// state saved and opened again, through the body the service stores.
function reopened(state: WizardState): WizardState {
  const spec = flowSpecFromDraft(wizardDraft(state));
  return wizardStateFromDraft(
    draftFromFlow(spec as unknown as EditableFlow),
    wizardModes(state),
  );
}

function withoutNeed(state: WizardState, need: Need): WizardState {
  return withNeeds(
    state,
    [...state.choices.needs].filter((kept) => kept !== need),
  );
}

describe("a saved flow keeps what its maker ticked apart from what that brought", () => {
  const base = newWizardState("empty");
  const flow = (
    needs: Need[],
    choices: Partial<WizardState["choices"]> = {},
  ): WizardState =>
    explained(
      withNeeds(
        {
          ...base,
          choices: { ...base.choices, countriesChosen: true, ...choices },
        },
        needs,
      ),
    );
  const steps = (state: WizardState): string[] =>
    draftSteps(wizardDraft(state));

  it.each(["selfie", "faceScores"] as const)(
    "unticking %s drops the face check it brought",
    (need) => {
      const opened = reopened(flow(["details", need], { docFork: "photo" }));
      expect(opened.choices.needs.has("holder")).toBe(false);
      expect(steps(withoutNeed(opened, need))).toEqual(["document_photo"]);
    },
  );

  it("unticking the diploma drops the details it brought, not ticked ones", () => {
    const left = (needs: Need[]): Need[] => [
      ...withoutNeed(reopened(flow(needs, { docFork: "photo" })), "diploma")
        .choices.needs,
    ];
    expect(left(["diploma", "address"])).toEqual(["address"]);
    expect(left(["diploma", "details"])).toEqual(["details"]);
  });

  it("keeps the face check of a ticked holder", () => {
    const opened = reopened(
      flow(["details", "selfie", "holder"], { docFork: "photo" }),
    );
    expect(steps(withoutNeed(opened, "selfie"))).toEqual([
      "document_photo",
      "face_verification",
    ]);
  });

  it("unticking the document photos drops the photo they brought", () => {
    const opened = reopened(flow(["docImages", "chipChecks"]));
    expect(steps(withoutNeed(opened, "docImages"))).toEqual([
      "document_capture",
      "nfc_read",
    ]);
  });

  it("lowering the level drops only what the level brought", () => {
    const bare = reopened(flow([], { level: "substantial" }));
    const low = wizardDraft(withLevel(bare, "low"));
    expect(draftSteps(low)).toEqual(["document_capture", "nfc_read"]);
    expect(low.chipAuthentication).toBe(false);

    const chosen = reopened(
      flow(["holder"], { level: "substantial", chipAuth: true }),
    );
    const kept = wizardDraft(withLevel(chosen, "low"));
    expect(kept.faceVerification).toBe(true);
    expect(kept.chipAuthentication).toBe(true);
  });

  it("reads a version that stored no choices as before", () => {
    const draft = wizardDraft(flow(["selfie"], { docFork: "photo" }));
    const modes = {
      address: "off",
      diplomas: "off",
      employment: "off",
      vog: "off",
    } as const;
    const opened = wizardStateFromDraft({ ...draft, chosen: undefined }, modes);
    expect(opened.choices.needs.has("holder")).toBe(true);
    expect(opened.choices.docFork).toBe("photo");
    expect(wizardChanged(opened, opened)).toBe(false);
  });

  it("keeps the stored steps when the stored choices do not explain them", () => {
    const draft = wizardDraft(flow(["holder"], { docFork: "photo" }));
    const opened = wizardStateFromDraft(
      {
        ...draft,
        chosen: {
          details: false,
          holder: false,
          documentMethod: "",
          chipAuthentication: false,
        },
      },
      { address: "off", diplomas: "off", employment: "off", vog: "off" },
    );
    expect(steps(opened)).toEqual(draftSteps(draft));
  });

  it("counts ticking the holder next to the selfie as a change", () => {
    const opened = reopened(flow(["selfie"], { docFork: "photo" }));
    expect(wizardChanged(opened, opened)).toBe(false);
    expect(wizardChanged(opened, withNeeds(opened, ["selfie", "holder"]))).toBe(
      true,
    );
  });

  it.each(["low", "substantial"] as const)(
    "keeps the face check of a flow on the sender's photo when raised to %s",
    (level) => {
      const compare = flow([], { docFork: "none", idem: true });
      expect(steps(compare)).toEqual(["face_verification"]);
      expect(steps(withLevel(reopened(compare), level))).toEqual([
        "document_capture",
        "nfc_read",
        "face_verification",
      ]);
    },
  );
});

describe("the face match threshold of a selfie ID Scan matches", () => {
  const browser = newWizardState("browser");
  const set: WizardState = {
    ...browser,
    draft: { ...browser.draft, faceMatchThreshold: 0.4 },
  };

  it("is ID Scan's own: one set before is not saved", () => {
    expect(wizardDraft(set).faceMatchThreshold).toBeNull();
    expect(flowSpecFromDraft(wizardDraft(set)).checkThresholds).toBeUndefined();
  });

  it("comes back once the app takes the selfie", () => {
    const app: WizardState = {
      ...set,
      choices: { ...set.choices, docFork: "chip" },
    };
    expect(wizardDraft(app).faceMatchThreshold).toBe(0.4);
  });

  it("shows dropping a stored one as a change", () => {
    const opened = wizardStateFromDraft(
      { ...wizardDraft(browser), faceMatchThreshold: 0.4 },
      wizardModes(browser),
    );
    expect(wizardChanged(opened, opened)).toBe(true);
  });
});
