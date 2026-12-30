import { describe, expect, it } from "vitest";
import {
  newWizardState,
  resolveFlow,
  scanTakesSelfie,
  withCheck,
  wizardDraft,
} from "./flow-wizard";
import type { WizardState } from "./flow-wizard";
import {
  draftDocumentProvider,
  emptyFlowDraft,
  draftFromFlow,
  flowSpecFromDraft,
} from "./identity-proofing";

// A flow that photographs the document and asks nothing of the face: the
// browser example without the holder check.
function photoOnly(): WizardState {
  const state = newWizardState("browser");
  return {
    ...state,
    choices: { ...state.choices, needs: new Set(["details"]) },
  };
}

function picking(
  state: WizardState,
  provider: "idscan" | "regula",
): WizardState {
  return { ...state, draft: { ...state.draft, documentProvider: provider } };
}

describe("the document scan service of a flow", () => {
  it("is saved only when picked, and only with the document photo", () => {
    const draft = { ...emptyFlowDraft(), name: "Photo", documentPhoto: true };
    expect(flowSpecFromDraft(draft).documentProvider).toBeUndefined();
    expect(
      flowSpecFromDraft({ ...draft, documentProvider: "regula" })
        .documentProvider,
    ).toBe("regula");
    expect(
      flowSpecFromDraft({
        ...draft,
        documentPhoto: false,
        documentProvider: "regula",
      }).documentProvider,
    ).toBeUndefined();
  });

  it("shows the deployment's first while none is picked", () => {
    const draft = emptyFlowDraft();
    expect(draftDocumentProvider(draft, undefined)).toBe("idscan");
    expect(draftDocumentProvider(draft, ["regula"])).toBe("regula");
    expect(draftDocumentProvider(draft, ["idscan", "regula"])).toBe("idscan");
    expect(
      draftDocumentProvider({ documentProvider: "regula" }, ["idscan"]),
    ).toBe("regula");
  });

  it("is read back from a stored flow, an unknown one as none", () => {
    const flow = {
      id: "f",
      version: 1,
      name: "Photo",
      steps: ["document_photo"],
    } as Parameters<typeof draftFromFlow>[0];
    expect(
      draftFromFlow({ ...flow, documentProvider: "regula" }).documentProvider,
    ).toBe("regula");
    expect(
      draftFromFlow({ ...flow, documentProvider: "acme" }).documentProvider,
    ).toBe("");
  });

  it("keeps Regula DocReader for a photo without a selfie", () => {
    const state = picking(photoOnly(), "regula");
    const resolved = resolveFlow(state);
    expect(resolved.photo).toBe(true);
    expect(scanTakesSelfie(resolved)).toBe(false);
    expect(wizardDraft(state).documentProvider).toBe("regula");
  });

  it("falls back to ID Scan when the scan takes the selfie too", () => {
    const state = picking(newWizardState("browser"), "regula");
    expect(scanTakesSelfie(resolveFlow(state))).toBe(true);
    expect(wizardDraft(state).documentProvider).toBe("idscan");
  });

  it("names none without the document photo", () => {
    const state = picking(newWizardState("kyc"), "regula");
    expect(resolveFlow(state).photo).toBe(false);
    expect(wizardDraft(state).documentProvider).toBe("");
  });

  it("offers the services the deployment answers", () => {
    const checked = withCheck(resolveFlow(photoOnly()), {
      browserOnly: true,
      yiviApp: false,
      idemApp: false,
      documentProviders: ["regula"],
    });
    expect(checked.documentProviders).toEqual(["regula"]);
  });
});
