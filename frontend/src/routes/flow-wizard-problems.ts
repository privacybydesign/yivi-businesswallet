import type { TFunction } from "i18next";
import { useTranslation } from "react-i18next";
import { ApiError } from "../api/http";
import { errorCode } from "../lib/api-error";
import { missingReasonLocales } from "../lib/identity-proofing";
import type {
  FlowDraftError,
  ProofingFlowDraft,
} from "../lib/identity-proofing";
import {
  errorTarget,
  flowNotices,
  needReasonKey,
  needsMissingReason,
} from "../lib/flow-wizard";
import type {
  ErrorTarget,
  FlowNotice,
  ResolvedFlow,
  WizardChoices,
  WizardState,
  WizardStep,
} from "../lib/flow-wizard";
import type { NoticeView } from "./flow-wizard-parts";

// The statuses the service refuses a flow with, as saving would.
const REFUSAL_STATUSES: ReadonlySet<number> = new Set([400, 422]);

// Whether the check failed because the service refuses the flow; a network
// or server failure is no refusal, and leaves saving to find out.
// flow_no_identity is judged on the stored modes, which saving changes first;
// flowDraftError covers it from the wizard's own modes.
export function isRefusal(error: Error | null): error is ApiError {
  return (
    error instanceof ApiError &&
    REFUSAL_STATUSES.has(error.status) &&
    errorCode(error) !== "flow_no_identity"
  );
}

// Something that blocks a save, and what opens the place it is fixed.
export interface Problem {
  text: string;
  fix: () => void;
}

// Opens where an error is fixed: its step or review section, and a field.
export type Fix = (target: ErrorTarget, field?: string) => void;

// The field an error is fixed in, where it is one field.
const ERROR_FIELDS: Partial<Record<FlowDraftError, string>> = {
  name: "flow-name",
  ageOver: "flow-age-over",
  issuingCountries: "flow-country-add",
};

// A setting that does not work, as the problem that names it: the service's
// refusal first, as saving would refuse the same. Reasons still missing are
// listed as such (flowProblems), never as the service's raw refusal.
function conflictOf(
  resolved: ResolvedFlow,
  invalid: FlowDraftError | null,
  refusal: string | null,
  editing: boolean,
  t: TFunction,
  fix: Fix,
): Problem[] {
  if (refusal !== null && invalid === null) {
    return [{ text: refusal, fix: () => fix({ step: "review" }) }];
  }
  if (resolved.noApp) {
    return [
      {
        text: t("identityProofingFlows.wizard.errors.noApp"),
        fix: () => fix({ step: "review", section: "documents" }),
      },
    ];
  }
  if (invalid === null || invalid === "reasons") return [];
  return [
    {
      text: t(`identityProofingFlows.wizard.errors.${invalid}`),
      fix: () => fix(errorTarget(invalid, editing), ERROR_FIELDS[invalid]),
    },
  ];
}

// What blocks a save: a setting that does not work (the conflicts), then each
// item still without a reason.
export function flowProblems({
  resolved,
  draft,
  invalid,
  refusal,
  locales,
  editing,
  t,
  fix,
}: {
  resolved: ResolvedFlow;
  draft: ProofingFlowDraft;
  invalid: FlowDraftError | null;
  // Why the service refuses the flow as it stands, or null.
  refusal: string | null;
  locales: readonly string[];
  editing: boolean;
  t: TFunction;
  fix: Fix;
}): { conflicts: Problem[]; problems: Problem[] } {
  const conflicts = conflictOf(resolved, invalid, refusal, editing, t, fix);
  const unexplained = needsMissingReason(draft, resolved, locales).map(
    (need): Problem => {
      const title = t(`identityProofingFlows.wizard.needs.items.${need}.title`);
      const reasonKey = needReasonKey(need) ?? need;
      const locale = missingReasonLocales(draft, reasonKey, locales)[0];
      return {
        text: t("identityProofingFlows.wizard.review.problemReason", {
          item: title.charAt(0).toLowerCase() + title.slice(1),
        }),
        fix: () =>
          fix({ step: "explain" }, `flow-reason-${reasonKey}-${locale}`),
      };
    },
  );
  if (invalid === "reasons" && unexplained.length === 0) {
    unexplained.push({
      text: t("identityProofingFlows.wizard.errors.reasons"),
      fix: () => fix({ step: "explain" }),
    });
  }
  return { conflicts, problems: [...conflicts, ...unexplained] };
}

// The notices the choices call for, each with its way back.
export function noticeViews(
  state: WizardState,
  resolved: ResolvedFlow,
  setChoices: (patch: Partial<WizardChoices>) => void,
  setAge: (age: string) => void,
  t: TFunction,
): NoticeView[] {
  const key = "identityProofingFlows.wizard.notices" as const;
  // Only the selfie can move: a chip-only item keeps the chip.
  const selfieMoves =
    resolved.face && resolved.photo && resolved.chipReason !== "items";
  const views: Record<FlowNotice, NoticeView> = {
    substantialYivi: {
      text: t(`${key}.substantialYivi`),
      action: {
        label: t(`${key}.substantialYiviAction`),
        run: () => setChoices({ level: "low" }),
      },
    },
    ageYivi: {
      text: t(`${key}.ageYivi`),
      action: { label: t(`${key}.ageYiviAction`), run: () => setAge("18") },
    },
    appStepYivi: {
      text: t(`${key}.appStepYivi`),
      action: selfieMoves
        ? {
            label: t(`${key}.appStepYiviAction`),
            run: () => setChoices({ faceWhere: "browser" }),
          }
        : undefined,
    },
    ageNoSelfie: {
      text: t(`${key}.ageNoSelfie`),
      action: {
        label: t(`${key}.ageNoSelfieAction`),
        run: () =>
          setChoices({ needs: new Set([...state.choices.needs, "holder"]) }),
      },
    },
    noMail: {
      text: t(resolved.photo ? `${key}.noMailPhoto` : `${key}.noMailStep`),
    },
  };
  return flowNotices(state, resolved).map((notice) => views[notice]);
}

// The step's name: the review is "Check and create" or "Check and save".
export function useStepLabel(editing: boolean): (id: WizardStep) => string {
  const { t } = useTranslation();
  return (id) => {
    if (id !== "review")
      return t(`identityProofingFlows.wizard.stepNames.${id}`);
    return t(
      editing
        ? "identityProofingFlows.wizard.stepNames.save"
        : "identityProofingFlows.wizard.stepNames.create",
    );
  };
}
