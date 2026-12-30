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
import { lowerFirst } from "./flow-wizard-journey";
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
  step: WizardStep;
  fix: () => void;
}

// Opens where an error is fixed: its step, and a field.
export type Fix = (target: ErrorTarget, field?: string) => void;

// The field an error is fixed in, where it is one field.
const ERROR_FIELDS: Partial<Record<FlowDraftError, string>> = {
  name: "flow-name",
  ageOver: "flow-age-over",
  issuingCountries: "flow-country-add",
  assuranceLevel: "flow-level",
  documentTypes: "flow-documents",
  apps: "flow-apps",
  appsNeeded: "flow-apps",
};

// A setting that does not work, as the problem that names it: a question the
// wizard still asks first, as the flow is not built until it is answered; then
// the service's refusal, as saving would refuse the same. Reasons still missing
// are listed as such (flowProblems), never as the service's raw refusal.
function conflictOf(
  resolved: ResolvedFlow,
  invalid: FlowDraftError | null,
  refusal: string | null,
  editing: boolean,
  t: TFunction,
  fix: Fix,
): Problem[] {
  if (resolved.methodOpen || resolved.faceWhereOpen) {
    const question = resolved.methodOpen ? "methodOpen" : "faceWhereOpen";
    return [
      {
        text: t(`identityProofingFlows.wizard.errors.${question}`),
        step: "how",
        fix: () =>
          fix(
            { step: "how" },
            resolved.methodOpen ? "flow-needs-how" : "flow-face-where",
          ),
      },
    ];
  }
  if (resolved.countriesOpen) {
    return [
      {
        text: t("identityProofingFlows.wizard.errors.countriesOpen"),
        step: "how",
        fix: () => fix({ step: "how" }, "flow-countries"),
      },
    ];
  }
  if (refusal !== null && invalid === null) {
    return [
      {
        text: t("identityProofingFlows.wizard.errors.refused", {
          reason: refusal,
        }),
        step: "review",
        fix: () => fix({ step: "review" }),
      },
    ];
  }
  if (resolved.noApp) {
    return [
      {
        text: t("identityProofingFlows.wizard.errors.noApp"),
        step: "how",
        fix: () => fix({ step: "how" }, "flow-documents"),
      },
    ];
  }
  if (invalid !== null && invalid !== "reasons") {
    const target = errorTarget(invalid, editing);
    return [
      {
        text: t(`identityProofingFlows.wizard.errors.${invalid}`),
        step: target.step,
        fix: () => fix(target, ERROR_FIELDS[invalid]),
      },
    ];
  }
  if (!resolved.appsOpen) return [];
  return [
    {
      text: t("identityProofingFlows.wizard.errors.appsOpen"),
      step: "how",
      fix: () => fix({ step: "how" }, "flow-apps"),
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
          item: lowerFirst(title),
        }),
        step: "explain",
        fix: () =>
          fix({ step: "explain" }, `flow-reason-${reasonKey}-${locale}`),
      };
    },
  );
  if (invalid === "reasons" && unexplained.length === 0) {
    unexplained.push({
      text: t("identityProofingFlows.wizard.errors.reasons"),
      step: "explain",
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
  const views: Record<FlowNotice, NoticeView> = {
    ageYivi: {
      text: t(`${key}.ageYivi`),
      action: { label: t(`${key}.ageYiviAction`), run: () => setAge("18") },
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

// The step's name: the review is "Check and create" or "Check and save", and
// an edit starts from no example, which leaves the first step the strength.
export function useStepLabel(editing: boolean): (id: WizardStep) => string {
  const { t } = useTranslation();
  return (id) => {
    if (id === "start" && editing)
      return t("identityProofingFlows.wizard.review.strength.title");
    if (id !== "review")
      return t(`identityProofingFlows.wizard.stepNames.${id}`);
    return t(
      editing
        ? "identityProofingFlows.wizard.stepNames.save"
        : "identityProofingFlows.wizard.stepNames.create",
    );
  };
}
