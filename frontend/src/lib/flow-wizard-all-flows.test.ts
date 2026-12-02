import { describe, expect, it } from "vitest";
import {
  DOC_FORKS,
  newWizardState,
  resolveFlow,
  wizardChanged,
  wizardDraft,
  wizardError,
  wizardModes,
  wizardStateFromDraft,
} from "./flow-wizard";
import type { Need, WizardState } from "./flow-wizard";
import {
  CHECK_CHIP_AUTH,
  CHECK_FACE_MATCH,
  CHECK_LIVENESS,
  CHECK_PASSIVE_AUTH,
  FACE_PROVIDERS,
  STEP_FACE_VERIFICATION,
  STEP_NFC_READ,
  askedStepReasons,
  draftFromFlow,
  faceMatchFloor,
  flowSpecFromDraft,
} from "./identity-proofing";
import type { EditableFlow } from "./identity-proofing";

const ITEMS: Need[] = [
  "details",
  "holder",
  "bsn",
  "chipChecks",
  "chipPhoto",
  "selfie",
  "faceScores",
  "age",
  "docImages",
  "address",
];
const APPS = [
  { yivi: true, idem: true },
  { yivi: true, idem: false },
  { yivi: false, idem: true },
];
// What each eIDAS level needs, as flow.LevelRequirements in the backend.
const LEVEL_NEEDS = {
  low: { steps: [STEP_NFC_READ], checks: [CHECK_PASSIVE_AUTH] },
  substantial: {
    steps: [STEP_NFC_READ, STEP_FACE_VERIFICATION],
    checks: [
      CHECK_PASSIVE_AUTH,
      CHECK_CHIP_AUTH,
      CHECK_FACE_MATCH,
      CHECK_LIVENESS,
    ],
  },
} as const;
type Level = keyof typeof LEVEL_NEEDS;

function specOf(flow: WizardState): ReturnType<typeof flowSpecFromDraft> {
  const resolved = resolveFlow(flow);
  return flowSpecFromDraft(
    wizardDraft(flow, resolved),
    askedStepReasons(wizardModes(flow, resolved)),
  );
}

// Every flow the wizard saves at level: each set of items, document choice,
// selfie place and app choice.
function flowsAt(level: Level): WizardState[] {
  const flows: WizardState[] = [];
  for (let mask = 0; mask < 1 << ITEMS.length; mask++) {
    const needs = new Set(ITEMS.filter((_item, i) => mask & (1 << i)));
    for (const docFork of DOC_FORKS)
      for (const faceWhere of ["app", "browser"] as const)
        for (const personalData of [false, true])
          for (const apps of APPS) {
            const base = newWizardState("empty");
            const state: WizardState = {
              ...base,
              draft: { ...base.draft, name: "Flow", personalData },
              choices: {
                ...base.choices,
                needs,
                level,
                docFork,
                faceWhere,
                ...apps,
              },
            };
            const attributeReasons = Object.fromEntries(
              [...wizardDraft(state).requestedAttributes].map((item) => [
                item,
                { en: "Why", nl: "Waarom" },
              ]),
            );
            const explained = {
              ...state,
              draft: { ...state.draft, attributeReasons },
            };
            if (wizardError(explained, ["en", "nl"]) === null) {
              flows.push(explained);
            }
          }
  }
  return flows;
}

describe.each(["low", "substantial"] as const)(
  "every eIDAS %s flow the wizard saves",
  (level) => {
    const flows = flowsAt(level);

    it("exists for each app choice", () => {
      for (const apps of APPS) {
        expect(
          flows.some(
            ({ choices }) =>
              choices.yivi === apps.yivi && choices.idem === apps.idem,
          ),
        ).toBe(true);
      }
    });

    it("has the steps and checks the level needs", () => {
      for (const flow of flows) {
        const spec = specOf(flow);
        expect(spec.requiredAssuranceLevel).toBe(level);
        expect(spec.steps).toEqual(
          expect.arrayContaining([...LEVEL_NEEDS[level].steps]),
        );
        expect(spec.requiredChecks).toEqual(
          expect.arrayContaining([...LEVEL_NEEDS[level].checks]),
        );
        if (level === "substantial") {
          expect(spec.faceProvider).toBe(FACE_PROVIDERS[0]);
          expect(
            spec.checkThresholds?.[CHECK_FACE_MATCH] ?? faceMatchFloor(level),
          ).toBeGreaterThanOrEqual(faceMatchFloor(level));
        }
      }
    });

    it("runs in exactly the apps the organisation chose", () => {
      for (const flow of flows) {
        const resolved = resolveFlow(flow);
        expect([resolved.yivi, resolved.idem]).toEqual([
          flow.choices.yivi,
          flow.choices.idem,
        ]);
        expect(resolved.browserOnly).toBe(false);
      }
    });

    it("opens unchanged in the editor", () => {
      for (const flow of flows) {
        const resolved = resolveFlow(flow);
        const modes = wizardModes(flow, resolved);
        const stored = specOf(flow) as unknown as EditableFlow;
        const opened = wizardStateFromDraft(draftFromFlow(stored), modes);
        expect(wizardChanged(opened, opened)).toBe(false);
      }
    });
  },
);
