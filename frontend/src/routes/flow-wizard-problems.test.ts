import { describe, expect, it } from "vitest";
import type { TFunction } from "i18next";
import {
  newWizardState,
  resolveFlow,
  wizardDraft,
  wizardError,
} from "../lib/flow-wizard";
import type { WizardState } from "../lib/flow-wizard";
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
    expect(conflicts.map((problem) => problem.text)).toEqual([
      "identityProofingFlows.wizard.errors.refused",
    ]);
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

describe("flowProblems of a flow without a level", () => {
  const fresh = newWizardState("empty");
  const empty = { ...fresh, draft: { ...fresh.draft, name: "Flow" } };
  const conflictsOf = (state: WizardState): string[] =>
    flowProblems({
      resolved: resolveFlow(state),
      draft: wizardDraft(state),
      invalid: wizardError(state, ["en"]),
      refusal: null,
      locales: ["en"],
      editing: false,
      t,
      fix: () => undefined,
    }).conflicts.map((problem) => problem.text);
  const withChoices = (
    patch: Partial<WizardState["choices"]>,
  ): WizardState => ({
    ...empty,
    choices: { ...empty.choices, ...patch },
  });

  it("asks how the person shows the document while it is open", () => {
    expect(conflictsOf(withChoices({ needs: new Set(["details"]) }))).toEqual([
      "identityProofingFlows.wizard.errors.methodOpen",
    ]);
  });

  it("asks where the selfie is taken while it is open", () => {
    const both = withChoices({
      needs: new Set(["details", "holder"]),
      docFork: "both",
    });
    expect(conflictsOf(both)).toEqual([
      "identityProofingFlows.wizard.errors.faceWhereOpen",
    ]);
    expect(
      conflictsOf({
        ...both,
        choices: { ...both.choices, faceWhere: "browser" },
      }),
    ).not.toContain("identityProofingFlows.wizard.errors.faceWhereOpen");
  });

  it("opens the question on the how step", () => {
    const targets: unknown[] = [];
    const open = withChoices({ needs: new Set(["details"]) });
    const { conflicts } = flowProblems({
      resolved: resolveFlow(open),
      draft: wizardDraft(open),
      invalid: wizardError(open, ["en"]),
      refusal: null,
      locales: ["en"],
      editing: false,
      t,
      fix: (target, field) => targets.push([target, field]),
    });
    conflicts[0].fix();
    expect(targets).toEqual([[{ step: "how" }, "flow-needs-how"]]);
  });

  const targetOf = (state: WizardState): unknown[] => {
    const targets: unknown[] = [];
    const { conflicts } = flowProblems({
      resolved: resolveFlow(state),
      draft: wizardDraft(state),
      invalid: wizardError(state, ["en"]),
      refusal: null,
      locales: ["en"],
      editing: false,
      t,
      fix: (target, field) => targets.push([target, field]),
    });
    conflicts[0].fix();
    return targets;
  };

  it("opens the selfie question itself while where is open", () => {
    const both = withChoices({
      needs: new Set(["details", "holder"]),
      docFork: "both",
    });
    expect(targetOf(both)).toEqual([[{ step: "how" }, "flow-face-where"]]);
  });

  it("asks how the person shows the document for an address alone", () => {
    expect(conflictsOf(withChoices({ needs: new Set(["address"]) }))).toEqual([
      "identityProofingFlows.wizard.errors.methodOpen",
    ]);
  });

  it("asks the countries, the documents, then the apps", () => {
    const chip = {
      needs: new Set(["details"] as const),
      docFork: "chip",
    } as const;
    expect(conflictsOf(withChoices(chip))).toEqual([
      "identityProofingFlows.wizard.errors.countriesOpen",
    ]);
    const countries = { ...chip, countriesChosen: true };
    expect(conflictsOf(withChoices(countries))).toEqual([
      "identityProofingFlows.wizard.errors.documentTypes",
    ]);
    const documents = withChoices(countries);
    expect(
      conflictsOf({
        ...documents,
        draft: { ...documents.draft, documentKinds: new Set(["passport"]) },
      }),
    ).toEqual(["identityProofingFlows.wizard.errors.appsOpen"]);
  });

  it("names the step a problem is fixed in", () => {
    const { conflicts } = flowProblems({
      resolved: resolveFlow(empty),
      draft: wizardDraft(empty),
      invalid: wizardError(empty, ["en"]),
      refusal: null,
      locales: ["en"],
      editing: false,
      t,
      fix: () => undefined,
    });
    expect(conflicts.map((problem) => problem.step)).toEqual(["needs"]);
  });

  it("asks to tick something when nothing is", () => {
    expect(conflictsOf(empty)).toEqual([
      "identityProofingFlows.wizard.errors.steps",
    ]);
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
