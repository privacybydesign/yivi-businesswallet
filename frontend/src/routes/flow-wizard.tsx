import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import * as React from "react";
import {
  useProofingFlowCheckQuery,
  useProofingFlowHostedQuery,
  useProofingSettingsQuery,
} from "../api/identity-proofing.queries";
import type { ProofingFlow, ProofingFlowSpec } from "../api/identity-proofing";
import {
  askedStepReasons,
  draftFromFlow,
  flowDraftError,
  flowSpecFromDraft,
  identityRequired,
  proofingErrorMessage,
  selectedLocales,
} from "../lib/identity-proofing";
import { useDebouncedValue } from "../lib/use-debounced-value";
import { ApiError } from "../api/http";
import type { EditableFlow, ProofingFlowDraft } from "../lib/identity-proofing";
import {
  newWizardState,
  resolveFlow,
  wizardChanged,
  wizardDraft,
  wizardModes,
  wizardStateFromDraft,
  withCheck,
  WIZARD_STEPS,
} from "../lib/flow-wizard";
import type {
  ErrorTarget,
  ReviewSection,
  WizardChoices,
  WizardState,
  WizardStep,
} from "../lib/flow-wizard";
import { useOrganizationQuery } from "../api/organization.queries";
import { SUPPORTED_LANGUAGES } from "../i18n";
import { ERROR } from "./flow-editor-parts";
import {
  ChangesBox,
  ProblemList,
  WizardFooter,
  WizardTop,
} from "./flow-wizard-frame";
import {
  flowChanges,
  flowFacts,
  headingText,
  keepFor,
  storyText,
  useJourney,
} from "./flow-wizard-journey";
import { FlowSummary, Review } from "./flow-wizard-overview";
import { InfoTip, Notices } from "./flow-wizard-parts";
import {
  flowProblems,
  noticeViews,
  useStepLabel,
} from "./flow-wizard-problems";
import { savedModesOf, useFlowSave } from "./flow-wizard-save";
import {
  ExplainStep,
  LevelStep,
  NameField,
  NeedsStep,
  StartStep,
} from "./flow-wizard-steps";
import type { StepProps } from "./flow-wizard-steps";

export type EditorMode = { kind: "new" } | { kind: "edit"; flow: EditableFlow };

// How long the wizard waits after a change before asking the service.
const CHECK_DELAY_MS = 300;

// The statuses the service refuses a flow with, as saving would.
const REFUSAL_STATUSES: ReadonlySet<number> = new Set([400, 422]);

// Whether the check failed because the service refuses the flow; a network
// or server failure is no refusal, and leaves saving to find out.
function isRefusal(error: Error | null): error is ApiError {
  return error instanceof ApiError && REFUSAL_STATUSES.has(error.status);
}

// Scrolls to an element once React has drawn it, and focuses a field.
function revealLater(id: string, focus: boolean): void {
  requestAnimationFrame(() => {
    const element = document.getElementById(id);
    element?.scrollIntoView({ behavior: "smooth", block: "center" });
    if (focus) element?.focus({ preventScroll: true });
  });
}

// A new flow left unnamed takes its example's name.
function useDraft(state: WizardState): ProofingFlowDraft {
  const { t } = useTranslation();
  const built = wizardDraft(state);
  if (built.name.trim() !== "" || state.template === null) return built;
  return {
    ...built,
    name: t(
      `identityProofingFlows.wizard.start.templates.${state.template}.name`,
    ),
  };
}

// The flow wizard: onDone closes it (after a save or a cancel), onSaved gets
// the saved flow first.
export function FlowWizard({
  slug,
  mode,
  onDone,
  onSaved,
}: Readonly<{
  slug: string;
  mode: EditorMode;
  onDone: () => void;
  onSaved?: (flow: ProofingFlow) => void;
}>): React.JSX.Element {
  const { t, i18n } = useTranslation();
  const editing = mode.kind === "edit" ? mode.flow : null;
  const saving = useFlowSave(slug, editing);
  const settings = useProofingSettingsQuery(slug);
  // The languages the flow's hosted page offers; a flow not saved yet has
  // every one. Each item the flow collects is explained in all of them.
  const hosted = useProofingFlowHostedQuery(slug, saving.flowId);
  const offered = selectedLocales(hosted.data?.locales ?? []);
  const locales = SUPPORTED_LANGUAGES.filter((locale) =>
    offered.includes(locale),
  );
  const org = useOrganizationQuery(slug);
  // The flow as stored, which an edit is compared with.
  const [original] = useState<WizardState>(() =>
    editing
      ? wizardStateFromDraft(draftFromFlow(editing), savedModesOf(editing))
      : newWizardState(),
  );
  const [state, setState] = useState<WizardState>(original);
  // Editing opens on the review; Change opens one step from there.
  const [step, setStep] = useState<WizardStep>(
    editing ? "review" : WIZARD_STEPS[0],
  );
  const [openSection, setOpenSection] = useState<ReviewSection | null>(null);
  const stepLabel = useStepLabel(editing !== null);
  const local = resolveFlow(state);
  const modes = wizardModes(state, local);
  const draft = useDraft(state);
  // The service checks the flow as saving would, so its rules live there
  // alone: its answer on the apps, and its refusal, win.
  // Debounced as text: a new object each render would re-arm the timer, and
  // its update re-render the wizard, for ever.
  const specJson = useDebouncedValue(
    JSON.stringify(flowSpecFromDraft(draft, askedStepReasons(modes))),
    CHECK_DELAY_MS,
  );
  const spec = useMemo(
    () => JSON.parse(specJson) as ProofingFlowSpec,
    [specJson],
  );
  const check = useProofingFlowCheckQuery(slug, saving.flowId, spec);
  const resolved = withCheck(local, check.data);
  const refusal = isRefusal(check.error)
    ? proofingErrorMessage(check.error, t)
    : null;
  const requiresIdentity = identityRequired(modes.diplomas, modes.employment);
  const invalid = flowDraftError(draft, requiresIdentity, locales);
  const keep = keepFor(draft, settings.data, t);
  const journey = useJourney(state, resolved, draft, keep);
  const onReview = step === "review";

  // Opens where a problem is fixed: its step, its section of the review, or
  // the field itself.
  function fix(target: ErrorTarget, field?: string): void {
    setStep(target.step);
    setOpenSection(target.section ?? null);
    const section = target.section && `flow-section-${target.section}`;
    const id = field ?? section;
    if (id) revealLater(id, field !== undefined);
  }

  const { conflicts, problems } = flowProblems({
    resolved,
    draft,
    invalid,
    refusal,
    locales,
    editing: editing !== null,
    t,
    fix,
  });
  // Reasons count in the aside only from Explain on: before that they are
  // not written yet.
  const counted = step === "explain" || onReview ? problems : conflicts;

  const changed = editing !== null && wizardChanged(original, state);
  const changes = editing
    ? flowChanges(
        flowFacts(original, settings.data, t, i18n.language),
        flowFacts(state, settings.data, t, i18n.language),
        t,
      )
    : [];
  if (changed && changes.length === 0) {
    changes.push(t("identityProofingFlows.wizard.edit.changes.other"));
  }

  const setChoices = (patch: Partial<WizardChoices>): void =>
    setState((current) => ({
      ...current,
      choices: { ...current.choices, ...patch },
    }));
  const updateDraft = (patch: Partial<ProofingFlowDraft>): void =>
    setState((current) => ({
      ...current,
      draft: { ...current.draft, ...patch },
    }));
  const stepProps: StepProps = {
    state,
    resolved,
    draft,
    setState,
    setChoices,
    updateDraft,
    settings: settings.data,
    locales,
    goTo: setStep,
  };
  const nameError =
    invalid === "name" ? t("identityProofingFlows.wizard.errors.name") : null;
  const notices =
    step === "start"
      ? []
      : noticeViews(
          state,
          resolved,
          setChoices,
          (age) => updateDraft({ ageOver: age }),
          t,
        );

  function submit(): void {
    if (problems.length > 0) {
      problems[0].fix();
      return;
    }
    saving.save(draft, modes, requiresIdentity, (flow) => {
      onSaved?.(flow);
      onDone();
    });
  }

  const countKey = editing
    ? "identityProofingFlows.wizard.review.problemCountEdit"
    : "identityProofingFlows.wizard.review.problemCount";
  const sideProblem =
    counted.length === 0
      ? null
      : {
          text: t(countKey, { count: counted.length }),
          fix: counted[0].fix,
        };

  return (
    <div className="flex flex-wrap items-start gap-6">
      <section
        aria-label={stepLabel(step)}
        className="bg-surface border-line rounded-card flex min-w-0 flex-[999_1_560px] flex-col border"
      >
        <WizardTop
          editing={editing}
          step={step}
          goTo={setStep}
          stepLabel={stepLabel}
        />
        <div className="flex flex-col gap-5.5 p-5 sm:p-7">
          <Notices notices={notices} />
          {step === "start" && (
            <StartStep {...stepProps} nameError={nameError} />
          )}
          {step === "level" && <LevelStep {...stepProps} />}
          {step === "needs" && <NeedsStep {...stepProps} />}
          {step === "explain" && (
            <ExplainStep {...stepProps} orgName={org.data?.name ?? ""} />
          )}
          {onReview && editing && (
            <NameField
              draft={state.draft}
              updateDraft={updateDraft}
              error={nameError}
            />
          )}
          {onReview && (
            <div className="flex items-center gap-2">
              <h2 className="font-display text-[20px] font-bold">
                {headingText(resolved, editing !== null, t)}
              </h2>
              <InfoTip
                label={t("identityProofingFlows.wizard.review.story.label")}
                wide
              >
                <span className="font-semibold">
                  {t("identityProofingFlows.wizard.review.story.label")}
                </span>
                <span>{storyText(resolved, draft, journey, keep, t)}</span>
              </InfoTip>
            </div>
          )}
          {onReview && editing && (
            <ChangesBox changes={changes} version={editing.version} />
          )}
          {onReview && <ProblemList problems={problems} />}
          {onReview && (
            <Review
              {...stepProps}
              journey={journey}
              keep={keep}
              openSection={openSection}
              setOpenSection={setOpenSection}
            />
          )}
        </div>
        {saving.errors.map((message) => (
          <p
            key={message}
            role="alert"
            className={`${ERROR} border-line border-t px-6 py-3`}
          >
            {message}
          </p>
        ))}
        <WizardFooter
          editing={editing}
          step={step}
          goTo={setStep}
          onCancel={onDone}
          onSave={submit}
          pending={saving.pending}
          blocked={problems.length > 0 || (editing !== null && !changed)}
        />
      </section>

      {!onReview && (
        <FlowSummary
          state={state}
          resolved={resolved}
          journey={journey}
          keep={keep}
          problem={sideProblem}
        />
      )}
    </div>
  );
}
