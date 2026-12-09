import { useState } from "react";
import { useTranslation } from "react-i18next";
import {
  useCreateProofingFlowMutation,
  useEditProofingFlowMutation,
  useSaveFlowAddressMutation,
  useSaveFlowDiplomasMutation,
  useSaveFlowEmploymentMutation,
  useSaveFlowVogMutation,
} from "../api/identity-proofing.queries";
import type { ProofingFlow } from "../api/identity-proofing";
import {
  askedStepReasons,
  flowSpecFromDraft,
  proofingErrorMessage,
} from "../lib/identity-proofing";
import type { EditableFlow, ProofingFlowDraft } from "../lib/identity-proofing";
import type { FlowModes } from "../lib/flow-wizard";

// Saves current when it differs from saved, then runs next; an unchanged
// setting goes straight to next.
function saveIfChanged<T>(
  current: T,
  saved: T,
  save: (value: T, onSuccess: () => void) => void,
  next: () => void,
): void {
  if (current === saved) {
    next();
    return;
  }
  save(current, next);
}

export function savedModesOf(editing: EditableFlow | null): FlowModes {
  return {
    address: editing?.addressMode ?? "off",
    diplomas: editing?.diplomaMode ?? "off",
    employment: editing?.employmentMode ?? "off",
    vog: editing?.vogMode ?? "off",
  };
}

export interface FlowSave {
  // The flow being edited or already saved, once there is one.
  flowId: string;
  pending: boolean;
  errors: string[];
  save: (
    draft: ProofingFlowDraft,
    modes: FlowModes,
    requiresIdentity: boolean,
    finish: (flow: ProofingFlow) => void,
  ) => void;
}

// Saves the flow, then its diploma, address, employment and VOG settings.
export function useFlowSave(
  slug: string,
  editing: EditableFlow | null,
): FlowSave {
  const { t } = useTranslation();
  const savedModes = savedModesOf(editing);
  // The flow this wizard already saved, with the spec it was saved with. When
  // a follow-up save (diplomas, address, employment, VOG) fails, a retry must not
  // save the flow again: a create would make a second flow, an edit another
  // version.
  const [saved, setSaved] = useState<{
    flow: ProofingFlow;
    spec: string;
  } | null>(null);
  const flowId = saved?.flow.id ?? editing?.id ?? "";
  const create = useCreateProofingFlowMutation(slug);
  const edit = useEditProofingFlowMutation(slug, flowId);
  const saveFlow = editing || saved ? edit : create;
  // Kept by the wallet, not the proofing service: saved after the flow.
  const saveDiplomas = useSaveFlowDiplomasMutation(slug);
  const saveAddress = useSaveFlowAddressMutation(slug);
  const saveEmployment = useSaveFlowEmploymentMutation(slug);
  const saveVog = useSaveFlowVogMutation(slug);
  const mutations = [
    saveFlow,
    saveDiplomas,
    saveAddress,
    saveEmployment,
    saveVog,
  ];

  function save(
    draft: ProofingFlowDraft,
    modes: FlowModes,
    requiresIdentity: boolean,
    finish: (flow: ProofingFlow) => void,
  ): void {
    const spec = flowSpecFromDraft(draft, askedStepReasons(modes));
    const specKey = JSON.stringify(spec);
    // The diploma mode, the address, the employment, then the VOG, each only
    // when it changed.
    const saveSettings = (id: string, then: () => void): void => {
      const vogThen = (): void =>
        saveIfChanged(
          modes.vog,
          savedModes.vog,
          (value, onSuccess) =>
            saveVog.mutate({ flowId: id, mode: value }, { onSuccess }),
          then,
        );
      const employmentThen = (): void =>
        saveIfChanged(
          modes.employment,
          savedModes.employment,
          (value, onSuccess) =>
            saveEmployment.mutate({ flowId: id, mode: value }, { onSuccess }),
          vogThen,
        );
      const addressThen = (): void =>
        saveIfChanged(
          modes.address,
          savedModes.address,
          (value, onSuccess) =>
            saveAddress.mutate({ flowId: id, mode: value }, { onSuccess }),
          employmentThen,
        );
      saveIfChanged(
        modes.diplomas,
        savedModes.diplomas,
        (value, onSuccess) =>
          saveDiplomas.mutate({ flowId: id, mode: value }, { onSuccess }),
        addressThen,
      );
    };
    const saveSpec = (then: (flow: ProofingFlow) => void): void => {
      if (saved !== null && saved.spec === specKey) {
        then(saved.flow);
        return;
      }
      saveFlow.mutate(spec, {
        onSuccess: (flow) => {
          setSaved({ flow, spec: specKey });
          then(flow);
        },
      });
    };
    // The service holds a required-diplomas, -employment or -VOG flow to
    // reading the name and date of birth, in each version and setting.
    // Settings that lift that go before a version that may drop it; otherwise
    // the version goes first, and the settings that need it check the version
    // that reads it.
    const existingId = saved?.flow.id ?? editing?.id;
    if (existingId !== undefined && !requiresIdentity) {
      saveSettings(existingId, () => saveSpec(finish));
      return;
    }
    saveSpec((flow) => saveSettings(flow.id, () => finish(flow)));
  }

  return {
    flowId,
    pending: mutations.some((mutation) => mutation.isPending),
    errors: mutations
      .filter((mutation) => mutation.isError)
      .map((mutation) => proofingErrorMessage(mutation.error, t)),
    save,
  };
}
