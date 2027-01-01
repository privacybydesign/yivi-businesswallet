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
  draftSteps,
  flowDraftError,
  flowSpecFromDraft,
  identityRequired,
  proofingErrorMessage,
  selectedLocales,
} from "../lib/identity-proofing";
import { useDebouncedValue } from "../lib/use-debounced-value";
import type { EditableFlow, ProofingFlowDraft } from "../lib/identity-proofing";
import {
  newWizardState,
  resolveFlow,
  wizardChanged,
  wizardDraft,
  wizardModes,
  wizardStateFromDraft,
  withBuiltDraft,
  withCheck,
  WIZARD_STEPS,
} from "../lib/flow-wizard";
import type {
  ErrorTarget,
  WizardChoices,
  WizardState,
  WizardStep,
} from "../lib/flow-wizard";
import { useOrganizationQuery } from "../api/organization.queries";
import { SUPPORTED_LANGUAGES } from "../i18n";
import { ConfirmDialog } from "../ui";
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
  isRefusal,
  noticeViews,
  useStepLabel,
} from "./flow-wizard-problems";
import { savedModesOf, useFlowSave } from "./flow-wizard-save";
import {
  ExplainStep,
  HowStep,
  LevelPart,
  NameField,
  NeedsStep,
  PrivacyPart,
  STEP_HEADING_ID,
  StartStep,
} from "./flow-wizard-steps";
import type { StepProps } from "./flow-wizard-steps";
import { UnsavedChanges } from "./unsaved-changes";

export type EditorMode = { kind: "new" } | { kind: "edit"; flow: EditableFlow };

// How long the wizard waits after a change before asking the service.
const CHECK_DELAY_MS = 300;

// Scrolls to an element once React has drawn it, and focuses a field.
function revealLater(id: string): void {
  requestAnimationFrame(() => {
    const element = document.getElementById(id);
    element?.scrollIntoView({ behavior: "smooth", block: "center" });
    element?.focus({ preventScroll: true });
  });
}

// Shows a step from its top, its heading focused for a screen reader.
function revealStep(): void {
  requestAnimationFrame(() => {
    // The wizard opens the page, under a top bar that sticks: only the
    // page's top shows the wizard's top.
    window.scrollTo({ top: 0 });
    document.getElementById(STEP_HEADING_ID)?.focus({ preventScroll: true });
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
  const [opened] = useState(() =>
    editing ? original : withBuiltDraft(original),
  );
  const [saved, setSaved] = useState(false);
  const [cancelling, setCancelling] = useState(false);
  // Editing opens on the review; Change opens one step from there.
  const [step, setStep] = useState<WizardStep>(
    editing ? "review" : WIZARD_STEPS[0],
  );
  const last = WIZARD_STEPS.length - 1;
  const [furthest, setFurthest] = useState(editing ? last : 0);
  // The step Continue was refused on, which then lists what is missing.
  const [refusedOn, setRefusedOn] = useState<WizardStep | null>(null);
  const stepLabel = useStepLabel(editing !== null);
  const local = resolveFlow(state);
  const modes = wizardModes(state, local);
  const draft = useDraft(state);
  // The service checks the flow as saving would, so its rules live there
  // alone: its answer on the apps, and its refusal, win.
  // Debounced as text: a new object each render would re-arm the timer, and
  // its update re-render the wizard, for ever.
  // Not while a question is open or nothing is ticked: the service would
  // refuse the flow with the wizard's own problem, in raw text.
  const open =
    local.methodOpen ||
    local.faceWhereOpen ||
    local.countriesOpen ||
    local.appsOpen ||
    draftSteps(draft).length === 0;
  const specJson = useDebouncedValue(
    open
      ? ""
      : JSON.stringify(flowSpecFromDraft(draft, askedStepReasons(modes))),
    CHECK_DELAY_MS,
  );
  const spec = useMemo(
    () => (specJson === "" ? null : (JSON.parse(specJson) as ProofingFlowSpec)),
    [specJson],
  );
  const check = useProofingFlowCheckQuery(slug, saving.flowId, spec);
  // The answer kept while a question is open is an earlier flow's.
  const resolved = open ? local : withCheck(local, check.data);
  const refusal = isRefusal(check.error)
    ? proofingErrorMessage(check.error, t)
    : null;
  const requiresIdentity = identityRequired(
    modes.diplomas,
    modes.employment,
    modes.vog,
  );
  const invalid = flowDraftError(draft, requiresIdentity, locales);
  const keep = keepFor(draft, settings.data, t);
  const journey = useJourney(state, resolved, draft, keep);
  const onReview = step === "review";

  // Opens a step from its top, or at one of its parts.
  function goTo(next: WizardStep, part?: string): void {
    setStep(next);
    if (part === undefined) revealStep();
    else revealLater(part);
  }

  // Opens where a problem is fixed: its step, or the field itself.
  function fix(target: ErrorTarget, field?: string): void {
    goTo(target.step, field);
  }

  const { problems } = flowProblems({
    resolved,
    draft,
    invalid,
    refusal,
    locales,
    editing: editing !== null,
    t,
    fix,
  });
  // The aside names only what a step opened so far can fix.
  const counted = problems.filter(
    (problem) => WIZARD_STEPS.indexOf(problem.step) <= furthest,
  );
  const missing = problems.filter((problem) => problem.step === step);

  function next(): void {
    if (missing.length > 0) {
      setRefusedOn(step);
      return;
    }
    const index = WIZARD_STEPS.indexOf(step) + 1;
    setFurthest(Math.max(furthest, index));
    goTo(WIZARD_STEPS[index]);
  }

  // Once part is saved, going back to the flow as opened is a change too.
  const changed =
    editing !== null && (saving.started || wizardChanged(original, state));
  const dirty =
    !saving.pending &&
    !saved &&
    (saving.started || wizardChanged(opened, state));
  const changes = editing
    ? flowChanges(
        flowFacts(original, settings.data, t, i18n.language, original.draft),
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
    goTo,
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

  function cancel(): void {
    if (dirty) setCancelling(true);
    else onDone();
  }

  function submit(): void {
    if (problems.length > 0) {
      problems[0].fix();
      return;
    }
    saving.save(draft, modes, requiresIdentity, (flow) => {
      setSaved(true);
      onSaved?.(flow);
      onDone();
    });
  }

  return (
    <div className="@container flex flex-wrap items-start gap-6">
      <UnsavedChanges
        dirty={dirty}
        message={t("identityProofingFlows.wizard.unsaved")}
      />
      {cancelling && (
        <ConfirmDialog
          title={t("settings.unsaved.title")}
          message={t("identityProofingFlows.wizard.unsaved")}
          confirmLabel={t("settings.unsaved.leave")}
          onClose={() => setCancelling(false)}
          onConfirm={onDone}
        />
      )}
      <section
        aria-label={stepLabel(step)}
        className="bg-surface border-line rounded-card flex min-w-0 flex-[999_1_560px] flex-col border"
      >
        <WizardTop
          editing={editing}
          step={step}
          furthest={furthest}
          goTo={goTo}
          stepLabel={stepLabel}
        />
        <div className="flex flex-col gap-5.5 p-5 sm:p-7">
          <Notices notices={notices} />
          {step === "start" && editing === null && (
            <StartStep {...stepProps} nameError={nameError} />
          )}
          {step === "start" && <LevelPart {...stepProps} />}
          {step === "needs" && <NeedsStep {...stepProps} />}
          {step === "how" && <HowStep {...stepProps} />}
          {step === "explain" && (
            <ExplainStep {...stepProps} orgName={org.data?.name ?? ""} />
          )}
          {step === "explain" && <PrivacyPart {...stepProps} />}
          {onReview && editing && (
            <NameField
              draft={state.draft}
              updateDraft={updateDraft}
              error={nameError}
            />
          )}
          {onReview && (
            <div className="flex items-center gap-2">
              <h2
                id={STEP_HEADING_ID}
                tabIndex={-1}
                className="font-display text-[20px] font-bold outline-none"
              >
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
          {onReview && <Review {...stepProps} journey={journey} keep={keep} />}
          {!onReview && refusedOn === step && (
            <ProblemList problems={missing} />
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
          returning={furthest === last}
          goTo={goTo}
          onNext={next}
          onCancel={cancel}
          onSave={submit}
          pending={saving.pending}
          blocked={editing !== null && !changed}
        />
      </section>

      {!onReview && (
        <FlowSummary
          state={state}
          resolved={resolved}
          journey={journey}
          keep={keep}
          problems={counted}
        />
      )}
    </div>
  );
}
