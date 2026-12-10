import { describe, expect, it } from "vitest";
import i18n from "../i18n";
import { newWizardState, resolveFlow, wizardDraft } from "../lib/flow-wizard";
import type { FlowTemplate, WizardState } from "../lib/flow-wizard";
import {
  flowChanges,
  flowFacts,
  journeyViews,
  lowerFirst,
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
