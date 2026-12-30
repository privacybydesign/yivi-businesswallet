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
  DOCUMENT_KINDS,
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

// A saved flow: the choices it was made with, how the wizard resolved them,
// and what it stores.
interface SavedFlow {
  state: WizardState;
  resolved: ReturnType<typeof resolveFlow>;
  modes: ReturnType<typeof wizardModes>;
  spec: ReturnType<typeof flowSpecFromDraft>;
}

// Every distinct flow the wizard saves at level: each set of items, document
// choice, selfie place and app choice, kept once per stored flow, as many
// choices store the same one.
function flowsAt(level: Level): SavedFlow[] {
  const flows = new Map<string, SavedFlow>();
  for (let mask = 0; mask < 1 << ITEMS.length; mask++) {
    const needs = new Set(ITEMS.filter((_item, i) => mask & (1 << i)));
    for (const docFork of DOC_FORKS)
      for (const faceWhere of ["app", "browser"] as const)
        for (const personalData of [false, true])
          for (const apps of APPS) {
            const base = newWizardState("empty");
            const state: WizardState = {
              ...base,
              draft: {
                ...base.draft,
                name: "Flow",
                documentKinds: new Set(DOCUMENT_KINDS),
                personalData,
              },
              choices: {
                ...base.choices,
                needs,
                level,
                docFork,
                faceWhere,
                countriesChosen: true,
                ...apps,
              },
            };
            const resolved = resolveFlow(state);
            const attributeReasons = Object.fromEntries(
              [...wizardDraft(state, resolved).requestedAttributes].map(
                (item) => [item, { en: "Why", nl: "Waarom" }],
              ),
            );
            const explained = {
              ...state,
              draft: { ...state.draft, attributeReasons },
            };
            if (wizardError(explained, ["en", "nl"]) !== null) continue;
            const modes = wizardModes(explained, resolved);
            const spec = flowSpecFromDraft(
              wizardDraft(explained, resolved),
              askedStepReasons(modes),
            );
            const key = JSON.stringify([spec, apps, modes]);
            if (!flows.has(key)) {
              flows.set(key, { state: explained, resolved, modes, spec });
            }
          }
  }
  return [...flows.values()];
}

// The flows for which wrong holds, named by their stored steps and items, so
// one assertion reports them all.
function failing(
  flows: SavedFlow[],
  wrong: (flow: SavedFlow) => boolean,
): string[] {
  return flows
    .filter(wrong)
    .map(({ spec }) =>
      JSON.stringify([spec.steps, spec.requestedAttributes, spec.apps]),
    );
}

describe.each(["low", "substantial"] as const)(
  "every eIDAS %s flow the wizard saves",
  (level) => {
    const flows = flowsAt(level);
    const needs = LEVEL_NEEDS[level];
    const floor = faceMatchFloor(level);

    it("exists for each app choice", () => {
      for (const apps of APPS) {
        expect(
          flows.some(
            ({ state }) =>
              state.choices.yivi === apps.yivi &&
              state.choices.idem === apps.idem,
          ),
        ).toBe(true);
      }
    });

    it("has the steps and checks the level needs", () => {
      expect(
        failing(
          flows,
          ({ spec }) =>
            spec.requiredAssuranceLevel !== level ||
            !needs.steps.every((step) => spec.steps.includes(step)) ||
            !needs.checks.every((check) =>
              (spec.requiredChecks ?? []).includes(check),
            ) ||
            (level === "substantial" &&
              (spec.faceProvider !== FACE_PROVIDERS[0] ||
                (spec.checkThresholds?.[CHECK_FACE_MATCH] ?? floor) < floor)),
        ),
      ).toEqual([]);
    });

    it("runs in exactly the apps the organisation chose", () => {
      expect(
        failing(
          flows,
          ({ state, resolved }) =>
            resolved.yivi !== state.choices.yivi ||
            resolved.idem !== state.choices.idem ||
            resolved.browserOnly,
        ),
      ).toEqual([]);
    });

    it("opens with the items its maker ticked", () => {
      expect(
        failing(flows, ({ spec, modes, resolved }) => {
          const opened = resolveFlow(
            wizardStateFromDraft(
              draftFromFlow(spec as unknown as EditableFlow),
              modes,
            ),
          );
          return (
            [...resolved.needs].sort().join() !==
            [...opened.needs].sort().join()
          );
        }),
      ).toEqual([]);
    });

    it("opens unchanged in the editor", () => {
      expect(
        failing(flows, ({ spec, modes }) => {
          const stored = spec as unknown as EditableFlow;
          const opened = wizardStateFromDraft(draftFromFlow(stored), modes);
          return wizardChanged(opened, opened);
        }),
      ).toEqual([]);
    });
  },
);
