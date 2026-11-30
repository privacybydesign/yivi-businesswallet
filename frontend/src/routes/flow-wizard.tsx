import { useState } from "react";
import { useTranslation } from "react-i18next";
import * as React from "react";
import {
  useCreateProofingFlowMutation,
  useEditProofingFlowMutation,
  useProofingFlowHostedQuery,
  useProofingSettingsQuery,
  useSaveFlowAddressMutation,
  useSaveFlowDiplomasMutation,
  useSaveFlowEmploymentMutation,
} from "../api/identity-proofing.queries";
import type { ProofingFlow } from "../api/identity-proofing";
import {
  askedStepReasons,
  draftFromFlow,
  flowDraftError,
  flowSpecFromDraft,
  identityRequired,
  missingReasonLocales,
  proofingErrorMessage,
  selectedLocales,
} from "../lib/identity-proofing";
import type {
  EditableFlow,
  FlowDraftError,
  ProofingFlowDraft,
} from "../lib/identity-proofing";
import {
  errorTarget,
  needReasonKey,
  flowNotices,
  needsMissingReason,
  newWizardState,
  resolveFlow,
  wizardChanged,
  wizardDraft,
  wizardModes,
  wizardStateFromDraft,
  WIZARD_STEPS,
} from "../lib/flow-wizard";
import type {
  ErrorTarget,
  FlowModes,
  FlowNotice,
  Need,
  ReviewSection,
  WizardChoices,
  WizardState,
  WizardStep,
} from "../lib/flow-wizard";
import { useOrganizationQuery } from "../api/organization.queries";
import { SUPPORTED_LANGUAGES } from "../i18n";
import { Button } from "../ui";
import { ERROR } from "./flow-editor-parts";
import {
  flowChanges,
  flowFacts,
  headingText,
  keepFor,
  storyText,
  useJourney,
} from "./flow-wizard-journey";
import { FlowSummary, Review } from "./flow-wizard-overview";
import { InfoTip, LIST, Notices } from "./flow-wizard-parts";
import type { NoticeView } from "./flow-wizard-parts";
import {
  ExplainStep,
  LevelStep,
  NameField,
  NeedsStep,
  StartStep,
} from "./flow-wizard-steps";
import type { StepProps } from "./flow-wizard-steps";

// The field an error is fixed in, where it is one field.
const ERROR_FIELDS: Partial<Record<FlowDraftError, string>> = {
  name: "flow-name",
  ageOver: "flow-age-over",
  issuingCountries: "flow-country-add",
};

// Something that blocks a save, and what opens the place it is fixed.
interface Problem {
  text: string;
  fix: () => void;
}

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

export type EditorMode = { kind: "new" } | { kind: "edit"; flow: EditableFlow };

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
  const savedModes: FlowModes = {
    address: editing?.addressMode ?? "off",
    diplomas: editing?.diplomaMode ?? "off",
    employment: editing?.employmentMode ?? "off",
  };
  // The flow this wizard already saved, with the spec it was saved with. When
  // a follow-up save (diplomas, address, employment) fails, a retry must not
  // save the flow again: a create would make a second flow, an edit another
  // version.
  const [saved, setSaved] = useState<{
    flow: ProofingFlow;
    spec: string;
  } | null>(null);
  const create = useCreateProofingFlowMutation(slug);
  const edit = useEditProofingFlowMutation(
    slug,
    saved?.flow.id ?? editing?.id ?? "",
  );
  const save = editing || saved ? edit : create;
  const settings = useProofingSettingsQuery(slug);
  // The languages the flow's hosted page offers; a flow not saved yet has
  // every one. Each item the flow collects is explained in all of them.
  const hosted = useProofingFlowHostedQuery(
    slug,
    saved?.flow.id ?? editing?.id ?? "",
  );
  const offered = selectedLocales(hosted.data?.locales ?? []);
  const locales = SUPPORTED_LANGUAGES.filter((locale) =>
    offered.includes(locale),
  );
  // Kept by the wallet, not the proofing service: saved after the flow.
  const saveDiplomas = useSaveFlowDiplomasMutation(slug);
  const saveAddress = useSaveFlowAddressMutation(slug);
  const saveEmployment = useSaveFlowEmploymentMutation(slug);

  const org = useOrganizationQuery(slug);
  // The flow as stored, which an edit is compared with.
  const [original] = useState<WizardState>(() =>
    editing
      ? wizardStateFromDraft(draftFromFlow(editing), savedModes)
      : newWizardState(),
  );
  const [state, setState] = useState<WizardState>(original);
  // Editing opens on the review; Change opens one step from there.
  const [step, setStep] = useState<WizardStep>(
    editing ? "review" : WIZARD_STEPS[0],
  );
  const [openSection, setOpenSection] = useState<ReviewSection | null>(null);
  const resolved = resolveFlow(state);
  const modes = wizardModes(state, resolved);
  // A new flow left unnamed takes its example's name.
  const fallbackName =
    state.template === null
      ? ""
      : t(
          `identityProofingFlows.wizard.start.templates.${state.template}.name`,
        );
  const built = wizardDraft(state, resolved);
  const draft: ProofingFlowDraft =
    built.name.trim() === "" && fallbackName !== ""
      ? { ...built, name: fallbackName }
      : built;
  const requiresIdentity = identityRequired(modes.diplomas, modes.employment);
  const invalid = flowDraftError(draft, requiresIdentity, locales);
  const keep = keepFor(draft, settings.data, t);
  const journey = useJourney(state, resolved, draft, keep);
  const position = WIZARD_STEPS.indexOf(step);
  const onReview = step === "review";
  const version = (editing?.version ?? 0) + 1;

  function goTo(next: WizardStep): void {
    setStep(next);
  }

  // Opens where a problem is fixed: its step, its section of the review, or
  // the field itself.
  function fix(target: ErrorTarget, field?: string): void {
    setStep(target.step);
    setOpenSection(target.section ?? null);
    const id =
      field ?? (target.section ? `flow-section-${target.section}` : undefined);
    if (id === undefined) return;
    // After React has drawn the step or section.
    requestAnimationFrame(() => {
      const element = document.getElementById(id);
      element?.scrollIntoView({ behavior: "smooth", block: "center" });
      if (field) element?.focus({ preventScroll: true });
    });
  }

  // What blocks a save: a setting that does not work, then each item still
  // without a reason. Reasons count in the aside only from Explain on: before
  // that they are not written yet.
  const conflicts: Problem[] = resolved.noApp
    ? [
        {
          text: t("identityProofingFlows.wizard.errors.noApp"),
          fix: () => fix({ step: "review", section: "documents" }),
        },
      ]
    : invalid !== null && invalid !== "reasons"
      ? [
          {
            text: t(`identityProofingFlows.wizard.errors.${invalid}`),
            fix: () =>
              fix(errorTarget(invalid, editing !== null), ERROR_FIELDS[invalid]),
          },
        ]
      : [];
  const unexplained: Problem[] = needsMissingReason(
    draft,
    resolved,
    locales,
  ).map((need: Need): Problem => {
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
  });
  if (invalid === "reasons" && unexplained.length === 0) {
    unexplained.push({
      text: t("identityProofingFlows.wizard.errors.reasons"),
      fix: () => fix({ step: "explain" }),
    });
  }
  const problems = [...conflicts, ...unexplained];
  const counted =
    step === "explain" || onReview ? problems : conflicts;

  const changes = editing
    ? flowChanges(
        flowFacts(original, settings.data, t, i18n.language),
        flowFacts(state, settings.data, t, i18n.language),
        t,
      )
    : [];
  const changed = editing !== null && wizardChanged(original, state);
  if (changed && changes.length === 0) {
    changes.push(t("identityProofingFlows.wizard.edit.changes.other"));
  }

  const stepProps: StepProps = {
    state,
    resolved,
    draft,
    setState,
    setChoices: (patch: Partial<WizardChoices>) =>
      setState((current) => ({
        ...current,
        choices: { ...current.choices, ...patch },
      })),
    updateDraft: (patch: Partial<ProofingFlowDraft>) =>
      setState((current) => ({
        ...current,
        draft: { ...current.draft, ...patch },
      })),
    settings: settings.data,
    locales,
    goTo,
  };
  const nameError =
    invalid === "name" ? t("identityProofingFlows.wizard.errors.name") : null;

  const noticeKey = "identityProofingFlows.wizard.notices" as const;
  const noticeViews: Record<FlowNotice, NoticeView> = {
    substantialYivi: {
      text: t(`${noticeKey}.substantialYivi`),
      action: {
        label: t(`${noticeKey}.substantialYiviAction`),
        run: () => stepProps.setChoices({ level: "low" }),
      },
    },
    ageYivi: {
      text: t(`${noticeKey}.ageYivi`),
      action: {
        label: t(`${noticeKey}.ageYiviAction`),
        run: () => stepProps.updateDraft({ ageOver: "18" }),
      },
    },
    appStepYivi: {
      text: t(`${noticeKey}.appStepYivi`),
      // Only the selfie can move: a chip-only item keeps the chip.
      action:
        resolved.face && resolved.photo && resolved.chipReason !== "items"
          ? {
              label: t(`${noticeKey}.appStepYiviAction`),
              run: () => stepProps.setChoices({ faceWhere: "browser" }),
            }
          : undefined,
    },
    ageNoSelfie: {
      text: t(`${noticeKey}.ageNoSelfie`),
      action: {
        label: t(`${noticeKey}.ageNoSelfieAction`),
        run: () =>
          stepProps.setChoices({
            needs: new Set([...state.choices.needs, "holder"]),
          }),
      },
    },
    noMail: {
      text: t(
        resolved.photo ? `${noticeKey}.noMailPhoto` : `${noticeKey}.noMailStep`,
      ),
    },
  };
  const notices =
    step === "start"
      ? []
      : flowNotices(state, resolved).map((notice) => noticeViews[notice]);

  function stepLabel(id: WizardStep): string {
    if (id === "review") {
      return t(
        editing
          ? "identityProofingFlows.wizard.stepNames.save"
          : "identityProofingFlows.wizard.stepNames.create",
      );
    }
    return t(`identityProofingFlows.wizard.stepNames.${id}`);
  }

  function submit(): void {
    if (problems.length > 0) {
      problems[0].fix();
      return;
    }
    const spec = flowSpecFromDraft(draft, askedStepReasons(modes));
    const specKey = JSON.stringify(spec);
    const finish = (flow: ProofingFlow): void => {
      onSaved?.(flow);
      onDone();
    };
    // The diploma mode, the address, then the employment, each only when it
    // changed.
    const saveSettings = (flowId: string, then: () => void): void => {
      const employmentThen = (): void =>
        saveIfChanged(
          modes.employment,
          savedModes.employment,
          (value, onSuccess) =>
            saveEmployment.mutate({ flowId, mode: value }, { onSuccess }),
          then,
        );
      const addressThen = (): void =>
        saveIfChanged(
          modes.address,
          savedModes.address,
          (value, onSuccess) =>
            saveAddress.mutate({ flowId, mode: value }, { onSuccess }),
          employmentThen,
        );
      saveIfChanged(
        modes.diplomas,
        savedModes.diplomas,
        (value, onSuccess) =>
          saveDiplomas.mutate({ flowId, mode: value }, { onSuccess }),
        addressThen,
      );
    };
    const saveSpec = (then: (flow: ProofingFlow) => void): void => {
      if (saved !== null && saved.spec === specKey) {
        then(saved.flow);
        return;
      }
      save.mutate(spec, {
        onSuccess: (flow) => {
          setSaved({ flow, spec: specKey });
          then(flow);
        },
      });
    };
    // The service holds a required-diplomas or required-employment flow to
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

  const saveErrors = [save, saveDiplomas, saveAddress, saveEmployment]
    .filter((mutation) => mutation.isError)
    .map((mutation) => proofingErrorMessage(mutation.error, t));
  const pending =
    save.isPending ||
    saveDiplomas.isPending ||
    saveAddress.isPending ||
    saveEmployment.isPending;
  const blocked = problems.length > 0 || (editing !== null && !changed);

  return (
    <div className="flex flex-wrap items-start gap-6">
      <section
        aria-label={stepLabel(step)}
        className="bg-surface border-line rounded-card flex min-w-0 flex-[999_1_560px] flex-col border"
      >
        {editing && (
          <div className="bg-highlight text-link border-highlight-border rounded-t-card flex flex-col gap-0.5 border-b px-6 py-3.5">
            <span className="font-bold">
              {t("identityProofingFlows.wizard.editing.title", {
                name: editing.name,
                version: editing.version,
              })}
            </span>
            <span className="text-[13px] leading-[19px]">
              {t("identityProofingFlows.wizard.editing.hint", {
                version: editing.version,
                next: version,
              })}
            </span>
          </div>
        )}
        {editing && !onReview && (
          <div className="border-line flex flex-wrap items-center gap-3 border-b px-6 py-3">
            <Button
              type="button"
              variant="ghost"
              icon="arrow_back"
              onClick={() => setStep("review")}
            >
              {t("identityProofingFlows.wizard.edit.overview")}
            </Button>
            <span className="text-ink-soft text-[13.5px]">
              {t("identityProofingFlows.wizard.edit.changing")}{" "}
              <span className="text-ink font-semibold">{stepLabel(step)}</span>
            </span>
          </div>
        )}
        {!editing && (
          <ol
            aria-label={t("identityProofingFlows.wizard.stepsLabel")}
            className="border-line flex flex-wrap gap-x-4.5 gap-y-2 border-b px-6 py-4.5"
          >
            {WIZARD_STEPS.map((id, index) => {
              const current = id === step;
              const done = index < position;
              return (
                <li key={id} className="flex">
                  <button
                    type="button"
                    aria-current={current ? "step" : undefined}
                    className={`inline-flex min-h-9 cursor-pointer items-center gap-2 text-[13.5px] ${
                      current ? "font-bold" : "font-medium"
                    } ${current || done ? "text-ink" : "text-ink-soft"}`}
                    onClick={() => goTo(id)}
                  >
                    <span
                      aria-hidden="true"
                      className={`inline-flex h-6 w-6 items-center justify-center rounded-full border-[1.5px] text-[12px] font-semibold ${
                        current || done ? "border-ink" : "border-line-strong"
                      } ${done ? "bg-ink text-surface" : "bg-surface text-ink"}`}
                    >
                      {done ? "✓" : index + 1}
                    </span>
                    {stepLabel(id)}
                  </button>
                </li>
              );
            })}
          </ol>
        )}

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
          {onReview && (
            <>
              {editing && (
                <NameField
                  draft={state.draft}
                  updateDraft={stepProps.updateDraft}
                  error={nameError}
                />
              )}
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
              {editing && (
                <div
                  className={`rounded-yivi flex flex-col gap-2 border-[1.5px] px-4 py-3.5 ${
                    changed ? "border-ink" : "border-line"
                  }`}
                >
                  <h3 className="text-[16px] font-bold">
                    {changed
                      ? t("identityProofingFlows.wizard.edit.changes.title", {
                          version,
                        })
                      : t("identityProofingFlows.wizard.edit.changes.none")}
                  </h3>
                  {changed ? (
                    <>
                      <ul className={LIST}>
                        {changes.map((change) => (
                          <li key={change}>{change}</li>
                        ))}
                      </ul>
                      <span className="text-ink-soft text-[13px] leading-[19px]">
                        {t("identityProofingFlows.wizard.edit.changes.keep", {
                          version: editing.version,
                        })}
                      </span>
                    </>
                  ) : (
                    <span className="text-ink-soft text-[13px] leading-[19px]">
                      {t("identityProofingFlows.wizard.edit.changes.noneHint")}
                    </span>
                  )}
                </div>
              )}
              {problems.length > 0 && (
                <div
                  role="alert"
                  className="bg-error-bg text-error rounded-yivi flex flex-col gap-1.5 px-4 py-3.5"
                >
                  <span className="font-bold">
                    {t("identityProofingFlows.wizard.review.problems")}
                  </span>
                  <ul className={LIST}>
                    {problems.map((problem) => (
                      <li key={problem.text}>
                        <button
                          type="button"
                          className="cursor-pointer text-left underline"
                          onClick={problem.fix}
                        >
                          {problem.text}
                        </button>
                      </li>
                    ))}
                  </ul>
                </div>
              )}
              <Review
                {...stepProps}
                journey={journey}
                keep={keep}
                openSection={openSection}
                setOpenSection={setOpenSection}
              />
            </>
          )}
        </div>

        {saveErrors.map((message) => (
          <p
            key={message}
            role="alert"
            className={`${ERROR} border-line border-t px-6 py-3`}
          >
            {message}
          </p>
        ))}
        <div className="border-line bg-surface-2 rounded-b-card flex flex-wrap items-center justify-between gap-3 border-t px-6 py-4">
          <Button type="button" variant="ghost" onClick={onDone}>
            {t("common.cancel")}
          </Button>
          <div className="flex gap-2.5">
            {!editing && position > 0 && (
              <Button
                type="button"
                variant="secondary"
                onClick={() => goTo(WIZARD_STEPS[position - 1])}
              >
                {t("identityProofingFlows.wizard.back")}
              </Button>
            )}
            {editing && !onReview && (
              <Button type="button" onClick={() => setStep("review")}>
                {t("identityProofingFlows.wizard.edit.done")}
              </Button>
            )}
            {!editing && !onReview && (
              <Button
                type="button"
                onClick={() => goTo(WIZARD_STEPS[position + 1])}
              >
                {t("identityProofingFlows.wizard.continue")}
              </Button>
            )}
            {onReview && (
              <Button
                type="button"
                loading={pending}
                disabled={blocked}
                onClick={submit}
              >
                {editing
                  ? t("identityProofingFlows.wizard.save", { version })
                  : t("identityProofingFlows.wizard.create")}
              </Button>
            )}
          </div>
        </div>
      </section>

      {!onReview && (
        <FlowSummary
          state={state}
          resolved={resolved}
          journey={journey}
          keep={keep}
          problem={
            counted.length === 0
              ? null
              : {
                  text: t(
                    editing
                      ? "identityProofingFlows.wizard.review.problemCountEdit"
                      : "identityProofingFlows.wizard.review.problemCount",
                    { count: counted.length },
                  ),
                  fix: counted[0].fix,
                }
          }
        />
      )}
    </div>
  );
}
