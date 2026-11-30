import { describe, expect, it } from "vitest";
import type { TFunction } from "i18next";
import { newWizardState, resolveFlow, wizardDraft } from "../lib/flow-wizard";
import { flowProblems } from "./flow-wizard-problems";

const t = ((key: string) => key) as unknown as TFunction;

describe("flowProblems", () => {
  const state = newWizardState("kyc");
  const args = {
    resolved: resolveFlow(state),
    draft: wizardDraft(state),
    locales: ["en"],
    editing: false,
    t,
    fix: () => undefined,
  };

  it("shows the service's refusal of an otherwise valid flow first", () => {
    const { conflicts } = flowProblems({
      ...args,
      invalid: null,
      refusal: "refused",
    });
    expect(conflicts.map((problem) => problem.text)).toEqual(["refused"]);
  });

  it("lists missing reasons as such, not as the service's refusal", () => {
    const { conflicts } = flowProblems({
      ...args,
      invalid: "reasons",
      refusal: "give dg1 a reason in en",
    });
    expect(conflicts).toEqual([]);
  });
});
