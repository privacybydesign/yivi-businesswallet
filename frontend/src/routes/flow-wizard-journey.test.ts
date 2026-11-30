import { describe, expect, it } from "vitest";
import i18n from "../i18n";
import { newWizardState } from "../lib/flow-wizard";
import type { WizardState } from "../lib/flow-wizard";
import { flowChanges, flowFacts } from "./flow-wizard-journey";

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
        "The person also does: Type the address",
        "Strength: eIDAS Substantial · The document is genuine, and the person is its holder → eIDAS Low · The document is genuine",
      ]),
    );
  });
});
