import { useTranslation } from "react-i18next";
import * as React from "react";
import type { EditableFlow } from "../lib/identity-proofing";
import { WIZARD_STEPS } from "../lib/flow-wizard";
import type { WizardStep } from "../lib/flow-wizard";
import { Button } from "../ui";
import { LIST } from "./flow-wizard-parts";
import type { Problem } from "./flow-wizard-problems";

function StepBar({
  step,
  furthest,
  goTo,
  stepLabel,
}: Readonly<{
  step: WizardStep;
  furthest: number;
  goTo: (step: WizardStep) => void;
  stepLabel: (id: WizardStep) => string;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const position = WIZARD_STEPS.indexOf(step);
  return (
    <ol
      aria-label={t("identityProofingFlows.wizard.stepsLabel")}
      className="border-line hidden flex-wrap gap-x-4.5 gap-y-2 border-b px-6 py-4.5 sm:flex"
    >
      {WIZARD_STEPS.map((id, index) => {
        const current = id === step;
        const reached = current || index < position;
        return (
          <li key={id} className="flex">
            <button
              type="button"
              aria-current={current ? "step" : undefined}
              disabled={index > furthest}
              className={`inline-flex min-h-9 items-center gap-2 text-[13.5px] not-disabled:cursor-pointer ${
                current ? "font-bold" : "font-medium"
              } ${reached ? "text-ink" : "text-ink-soft"}`}
              onClick={() => goTo(id)}
            >
              <span
                aria-hidden="true"
                className={`inline-flex h-6 w-6 items-center justify-center rounded-full border-[1.5px] text-[12px] font-semibold ${
                  reached ? "border-ink" : "border-line-strong"
                } ${index < position ? "bg-ink text-surface" : "bg-surface text-ink"}`}
              >
                {index < position ? "✓" : index + 1}
              </span>
              {stepLabel(id)}
            </button>
          </li>
        );
      })}
    </ol>
  );
}

// Above the step: the step bar when creating; when editing, which version is
// edited and, inside a step, the way back to the overview.
export function WizardTop({
  editing,
  step,
  furthest,
  goTo,
  stepLabel,
}: Readonly<{
  editing: EditableFlow | null;
  step: WizardStep;
  // The last step opened so far: no step can be skipped on the way there.
  furthest: number;
  goTo: (step: WizardStep) => void;
  stepLabel: (id: WizardStep) => string;
}>): React.JSX.Element {
  const { t } = useTranslation();
  if (editing === null) {
    return (
      <>
        {/* On phones one line: the full bar takes five rows before the step. */}
        <p className="border-line border-b px-6 py-3.5 text-[13.5px] font-semibold sm:hidden">
          {t("identityProofingFlows.wizard.stepOf", {
            n: WIZARD_STEPS.indexOf(step) + 1,
            total: WIZARD_STEPS.length,
            name: stepLabel(step),
          })}
        </p>
        <StepBar
          step={step}
          furthest={furthest}
          goTo={goTo}
          stepLabel={stepLabel}
        />
      </>
    );
  }
  return (
    <>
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
            next: editing.version + 1,
          })}
        </span>
      </div>
      {step !== "review" && (
        <div className="border-line flex flex-wrap items-center gap-3 border-b px-6 py-3">
          <Button
            type="button"
            variant="ghost"
            icon="arrow_back"
            onClick={() => goTo("review")}
          >
            {t("identityProofingFlows.wizard.edit.overview")}
          </Button>
          <span className="text-ink-soft text-[13.5px]">
            {t("identityProofingFlows.wizard.edit.changing")}{" "}
            <span className="text-ink font-semibold">{stepLabel(step)}</span>
          </span>
        </div>
      )}
    </>
  );
}

// What saving an edit changes, or that nothing does yet.
export function ChangesBox({
  changes,
  version,
}: Readonly<{
  changes: readonly string[];
  version: number;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.edit.changes" as const;
  const changed = changes.length > 0;
  return (
    <div
      className={`rounded-yivi flex flex-col gap-2 border-[1.5px] px-4 py-3.5 ${
        changed ? "border-ink" : "border-line"
      }`}
    >
      <h3 className="text-[16px] font-bold">
        {changed
          ? t(`${key}.title`, { version: version + 1 })
          : t(`${key}.none`)}
      </h3>
      {changed && (
        <ul className={LIST}>
          {changes.map((change) => (
            <li key={change}>{change}</li>
          ))}
        </ul>
      )}
      <span className="text-ink-soft text-[13px] leading-[19px]">
        {changed ? t(`${key}.keep`, { version }) : t(`${key}.noneHint`)}
      </span>
    </div>
  );
}

// Every problem that blocks a save, each a link to where it is fixed.
export function ProblemList({
  problems,
}: Readonly<{ problems: readonly Problem[] }>): React.JSX.Element | null {
  const { t } = useTranslation();
  if (problems.length === 0) return null;
  return (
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
              className="inline cursor-pointer text-left underline"
              onClick={problem.fix}
            >
              {problem.text}
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}

// Cancel, Back, and the button that moves on: Continue, Done, or the save.
export function WizardFooter({
  editing,
  step,
  returning,
  goTo,
  onNext,
  onCancel,
  onSave,
  pending,
  blocked,
}: Readonly<{
  editing: EditableFlow | null;
  // The step was opened from the review, and leads back to it.
  returning: boolean;
  step: WizardStep;
  goTo: (step: WizardStep) => void;
  onNext: () => void;
  onCancel: () => void;
  onSave: () => void;
  pending: boolean;
  blocked: boolean;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard" as const;
  const position = WIZARD_STEPS.indexOf(step);
  let next: React.ReactNode = (
    <Button type="button" onClick={onNext}>
      {t(`${key}.continue`)}
    </Button>
  );
  if (step === "review") {
    next = (
      <Button
        type="button"
        loading={pending}
        disabled={blocked}
        onClick={onSave}
      >
        {editing
          ? t(`${key}.save`, { version: editing.version + 1 })
          : t(`${key}.create`)}
      </Button>
    );
  } else if (returning) {
    next = (
      <Button type="button" onClick={() => goTo("review")}>
        {t(`${key}.edit.done`)}
      </Button>
    );
  }
  return (
    <div className="border-line bg-surface-2 rounded-b-card flex flex-wrap items-center justify-between gap-3 border-t px-6 py-4">
      <Button type="button" variant="ghost" onClick={onCancel}>
        {t("common.cancel")}
      </Button>
      <div className="flex gap-2.5">
        {position > 0 && (step === "review" ? !editing : !returning) && (
          <Button
            type="button"
            variant="secondary"
            onClick={() => goTo(WIZARD_STEPS[position - 1])}
          >
            {t(`${key}.back`)}
          </Button>
        )}
        {next}
      </div>
    </div>
  );
}
