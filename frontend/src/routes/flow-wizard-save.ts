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

// The order the settings are saved in, after or before the flow.
const SETTINGS = ["diplomas", "address", "employment", "vog"] as const;
type Setting = (typeof SETTINGS)[number];

// Saves each setting that differs from saved, one after the other, then runs
// then. onSaved hears of each one kept, so that a retry after a later one
// failed compares with what is stored by now.
export function saveModes(
  modes: FlowModes,
  saved: FlowModes,
  save: (setting: Setting, onSuccess: () => void) => void,
  onSaved: (setting: Setting) => void,
  then: () => void,
): void {
  const from = (index: number): void => {
    const setting = SETTINGS.at(index);
    if (setting === undefined) {
      then();
    } else if (modes[setting] === saved[setting]) {
      from(index + 1);
    } else {
      save(setting, () => {
        onSaved(setting);
        from(index + 1);
      });
    }
  };
  from(0);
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
  // Part of the flow is saved: a later save failed.
  started: boolean;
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
  // The settings this wizard already saved.
  const [kept, setKept] = useState<Partial<FlowModes>>({});
  const savedModes = { ...savedModesOf(editing), ...kept };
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
    const saveSettings = (id: string, then: () => void): void =>
      saveModes(
        modes,
        savedModes,
        (setting, onSuccess) => {
          if (setting === "diplomas") {
            saveDiplomas.mutate(
              { flowId: id, mode: modes.diplomas },
              { onSuccess },
            );
          } else if (setting === "address") {
            saveAddress.mutate(
              { flowId: id, mode: modes.address },
              { onSuccess },
            );
          } else if (setting === "employment") {
            saveEmployment.mutate(
              { flowId: id, mode: modes.employment },
              { onSuccess },
            );
          } else {
            saveVog.mutate({ flowId: id, mode: modes.vog }, { onSuccess });
          }
        },
        (setting) =>
          setKept((current) => ({ ...current, [setting]: modes[setting] })),
        then,
      );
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
    started: saved !== null || Object.keys(kept).length > 0,
    errors: mutations
      .filter((mutation) => mutation.isError)
      .map((mutation) => proofingErrorMessage(mutation.error, t)),
    save,
  };
}
