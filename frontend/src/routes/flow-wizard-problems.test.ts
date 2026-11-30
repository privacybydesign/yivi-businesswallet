import { describe, expect, it } from "vitest";
import type { TFunction } from "i18next";
import { newWizardState, resolveFlow, wizardDraft } from "../lib/flow-wizard";
import { ApiError } from "../api/http";
import { flowProblems, isRefusal } from "./flow-wizard-problems";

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

const refused = (status: number, code: string): ApiError =>
  new ApiError(status, "", "/check", { error: code, code });

describe("isRefusal", () => {
  it("treats a 422 from the check as a refusal", () => {
    expect(isRefusal(refused(422, "employment_needs_page"))).toBe(true);
  });

  it("ignores flow_no_identity, which saving can still get past", () => {
    expect(isRefusal(refused(422, "flow_no_identity"))).toBe(false);
  });

  it("ignores a server failure", () => {
    expect(isRefusal(refused(500, "internal"))).toBe(false);
  });
});
