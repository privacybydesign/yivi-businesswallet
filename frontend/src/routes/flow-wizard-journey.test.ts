import { describe, expect, it } from "vitest";
import i18n from "../i18n";
import { newWizardState, resolveFlow, wizardDraft } from "../lib/flow-wizard";
import type { FlowTemplate, WizardState } from "../lib/flow-wizard";
import {
  countriesText,
  flowChanges,
  flowFacts,
  journeyViews,
  lowerFirst,
  photoShowsText,
  worksInText,
} from "./flow-wizard-journey";

const t = i18n.getFixedT("en");

function facts(state: WizardState) {
  return flowFacts(state, undefined, t, "en");
}

describe("what an edit changes", () => {
  const original = newWizardState("kyc");

  it("lists nothing for an unchanged flow", () => {
    expect(flowChanges(facts(original), facts(original), t)).toEqual([]);
  });

  it("names the new item, the new step and the new strength", () => {
    const edited: WizardState = {
      ...original,
      choices: {
        ...original.choices,
        level: "low",
        needs: new Set(["details", "holder", "address"]),
      },
    };
    expect(flowChanges(facts(original), facts(edited), t)).toEqual(
      expect.arrayContaining([
        "You also receive: Their address",
        "The person also does: Type or share the address",
        "Strength: eIDAS Substantial · The document is genuine, and the person is its holder → eIDAS Low · The document is genuine",
      ]),
    );
  });

  it("names a stored ID Scan threshold the next save drops", () => {
    const browser = newWizardState("browser");
    const stored: WizardState = {
      ...browser,
      draft: { ...browser.draft, faceMatchThreshold: 0.98 },
    };
    const renamed: WizardState = {
      ...stored,
      draft: { ...stored.draft, name: "Renamed" },
    };
    const before = flowFacts(stored, undefined, t, "en", stored.draft);
    expect(before.threshold).toContain("stricter · 0.98");
    expect(flowChanges(before, facts(renamed), t)).toContain(
      "The face matches the document photo (standard · 0.90)",
    );
  });
});

describe("the steps, per app", () => {
  function steps(state: WizardState) {
    const resolved = resolveFlow(state);
    return journeyViews(
      state,
      resolved,
      wizardDraft(state, resolved),
      "7 days",
      t,
    );
  }

  it("says which app each line of the document step is for when both run", () => {
    const [document, face] = steps(newWizardState("kyc"));
    expect(document.service?.only).toBe("Yivi app only");
    expect(document.serverApps?.idem).toContain("chip");
    expect(document.serverApps?.yivi).toContain("expired");
    expect(face.service?.only).toBe("Idem app only");
    expect(face.why).toContain("Yivi app");
  });

  it("adds no per-app lines when only the Idem app runs", () => {
    const state = newWizardState("kyc");
    const [document, face] = steps({
      ...state,
      choices: { ...state.choices, yivi: false },
    });
    expect(document.service).toBeUndefined();
    expect(document.serverApps).toBeUndefined();
    expect(face.service?.only).toBeUndefined();
  });

  it("says the Yivi app shares the address where both apps run", () => {
    const kyc = newWizardState("kyc");
    const views = steps({
      ...kyc,
      choices: {
        ...kyc.choices,
        needs: new Set([...kyc.choices.needs, "address"]),
      },
    });
    expect(views.at(-1)?.action).toBe(
      "Types their address, or shares the registered one from the Yivi app",
    );
  });

  it("shows no Idem selfie step and no typed address when only the Yivi app runs", () => {
    const kyc = newWizardState("kyc");
    const views = steps({
      ...kyc,
      choices: {
        ...kyc.choices,
        idem: false,
        needs: new Set([...kyc.choices.needs, "address"]),
      },
    });
    expect(views.map((view) => view.actor)).toEqual([
      "Phone: Yivi app",
      "Phone: Yivi app",
    ]);
    expect(views[1].action).toBe("Shares their registered address");
    expect(views[1].service).toBeUndefined();
  });

  it("says a flow that accepts only BRP data needs the Yivi app for that", () => {
    const kyc = newWizardState("kyc");
    const state: WizardState = {
      ...kyc,
      draft: { ...kyc.draft, personalData: true, documentKinds: new Set() },
    };
    expect(worksInText(state, resolveFlow(state), t)).toContain("BRP data");
  });
});

describe("what the document photos show", () => {
  it.each([
    [true, true, "the face, the BSN and the signature are blurred"],
    [true, false, "the face is visible"],
    [false, true, "the BSN and the signature are visible"],
    [false, false, "the face, the BSN and the signature are visible"],
  ])("BSN blurred %s, face blurred %s", (bsn, portrait, says) => {
    const draft = {
      ...wizardDraft(newWizardState("kyc")),
      blackOutBsn: bsn,
      blackOutPortrait: portrait,
    };
    expect(photoShowsText(draft, t)).toContain(says);
  });
});

describe("the template tags", () => {
  const templates: FlowTemplate[] = ["age", "kyc", "employee", "address"];

  it.each(templates)(
    "name the Yivi app only when %s runs in it",
    (template) => {
      const tag = t(
        `identityProofingFlows.wizard.start.templates.${template}.tag`,
      );
      expect(tag.includes("Yivi")).toBe(
        resolveFlow(newWizardState(template)).yivi,
      );
    },
  );
});

describe("lowerFirst", () => {
  it("lowers the first letter of a title", () => {
    expect(lowerFirst("Hun adres")).toBe("hun adres");
  });

  it("keeps an abbreviation's capitals", () => {
    expect(lowerFirst("BSN")).toBe("BSN");
  });

  it("leaves an empty or one-letter title readable", () => {
    expect(lowerFirst("")).toBe("");
    expect(lowerFirst("A")).toBe("a");
  });
});

describe("who picked a method", () => {
  function stateWith(
    template: FlowTemplate,
    choices: Partial<WizardState["choices"]>,
  ): WizardState {
    const base = newWizardState(template);
    return { ...base, choices: { ...base.choices, ...choices } };
  }

  function views(state: WizardState) {
    const resolved = resolveFlow(state);
    return journeyViews(
      state,
      resolved,
      wizardDraft(state, resolved),
      "7 days",
      t,
    );
  }

  it("says the level asked for the chip", () => {
    const state = newWizardState("kyc");
    expect(resolveFlow(state).methodOrigin).toBe("level");
    expect(views(state)[0].why).toBe("Needed for the strength you chose.");
  });

  it("says a chip item asked for the chip", () => {
    const state = stateWith("age", {
      level: "",
      needs: new Set(["chipChecks"]),
    });
    expect(resolveFlow(state).methodOrigin).toBe("items");
    expect(views(state)[0].why).toBe(
      "Needed for what you ticked from the chip.",
    );
  });

  it("says the example set a fork the maker never touched", () => {
    const state = newWizardState("browser");
    expect(resolveFlow(state).methodOrigin).toBe("example");
    const photo = views(state).find(
      (view) => view.short === "Photograph the document",
    );
    expect(photo?.why).toBe("Set by the example.");
  });

  it("says the ticked photos asked for the photo", () => {
    const state = stateWith("empty", { needs: new Set(["docImages"]) });
    expect(resolveFlow(state).methodOrigin).toBe("photos");
    const photo = views(state).find(
      (view) => view.short === "Photograph the document",
    );
    expect(photo?.why).toBe("You asked for photos of the document.");
  });

  it("says the maker chose a fork that differs from the example", () => {
    const state = stateWith("browser", { docFork: "chip" });
    expect(resolveFlow(state).methodOrigin).toBe("chosen");
    expect(views(state)[0].why).toBe("You chose to read the chip.");
  });

  it("does not call a fork in a flow without an example an example", () => {
    const base = newWizardState("kyc");
    const state: WizardState = { ...base, template: null };
    expect(
      resolveFlow({ ...state, choices: { ...state.choices, level: "" } })
        .methodOrigin,
    ).toBe("chosen");
  });

  it("says the example turned the Yivi app off", () => {
    const state = stateWith("browser", { docFork: "chip" });
    expect(worksInText(state, resolveFlow(state), t)).toBe(
      "People need the Idem app. The example turned the Yivi app off.",
    );
  });

  it("asks for the document question before saying where it works", () => {
    const state = stateWith("empty", {
      needs: new Set(["details", "holder"]),
    });
    expect(worksInText(state, resolveFlow(state), t)).toBe(
      "Depends on how the person shows the document. Choose that first.",
    );
  });

  it("asks for the selfie place before saying where it works", () => {
    const state = stateWith("empty", {
      needs: new Set(["details", "holder", "docImages"]),
      level: "low",
    });
    expect(worksInText(state, resolveFlow(state), t)).toBe(
      "Depends on where the selfie is taken. Choose that first.",
    );
  });

  it("says the maker turned the Yivi app off", () => {
    const state = stateWith("kyc", { yivi: false });
    expect(worksInText(state, resolveFlow(state), t)).toBe(
      "People need the Idem app. You left the Yivi app off.",
    );
  });

  it("says why the Yivi app cannot run the flow", () => {
    const reference = stateWith("empty", {
      needs: new Set(["holder"]),
      docFork: "none",
    });
    expect(worksInText(reference, resolveFlow(reference), t)).toBe(
      t("identityProofingFlows.wizard.how.worksIn.idemReference"),
    );
    const kyc = stateWith("kyc", { needs: new Set(["age"]) });
    const age = { ...kyc, draft: { ...kyc.draft, ageOver: "17" } };
    expect(worksInText(age, resolveFlow(age), t)).toBe(
      t("identityProofingFlows.wizard.how.worksIn.idemAge"),
    );
  });
});

describe("countriesText", () => {
  const draft = wizardDraft(newWizardState("kyc"), undefined);

  it("names the chosen countries", () => {
    expect(
      countriesText(
        { ...draft, countryScope: "only", issuingCountries: ["NLD", "DEU"] },
        "en",
        t,
      ),
    ).toBe("Netherlands, Germany");
  });

  it("says no country is chosen yet when only chosen countries count and none is added", () => {
    expect(
      countriesText(
        { ...draft, countryScope: "only", issuingCountries: [] },
        "en",
        t,
      ),
    ).toBe("no country chosen yet");
  });

  it("keeps the any-country text", () => {
    expect(countriesText({ ...draft, countryScope: "any" }, "en", t)).toBe(
      t("identityProofingFlows.editor.documents.any"),
    );
  });
});
