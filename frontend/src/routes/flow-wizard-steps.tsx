import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import * as React from "react";
import type { ProofingSettings } from "../api/identity-proofing";
import {
  AGE_OVER_CHOICES,
  BSN_POLICIES,
  BSN_POLICY_OMIT,
  DOCUMENT_KINDS,
  DOCUMENT_PROVIDERS,
  DOCUMENT_PROVIDER_REGULA,
  draftDocumentProvider,
  FOLLOW_ORG,
  MAX_ATTRIBUTE_REASON_CHARS,
  SESSION_TTL_OPTIONS_SECONDS,
  SUBSTANTIAL_FACE_MATCH_FLOOR,
  draftReason,
  formatFaceMatch,
  retentionChoices,
  ttlMinutes,
  wholeDays,
} from "../lib/identity-proofing";
import type {
  DocumentProvider,
  ProofingFlowDraft,
} from "../lib/identity-proofing";
import {
  FLOW_TEMPLATES,
  NEEDS,
  appsChoosable,
  scanTakesSelfie,
  askedBsnPolicy,
  choicesEdited,
  flowAddons,
  explainedNeeds,
  needReasonKey,
  needReasonRequired,
  requiredByLevel,
  templateLevel,
  withLevel,
  withTemplate,
  yiviCheckNotes,
} from "../lib/flow-wizard";
import type {
  Addon,
  DocFork,
  FaceWhere,
  FlowTemplate,
  Need,
  ResolvedFlow,
  WizardChoices,
  WizardState,
  WizardStep,
} from "../lib/flow-wizard";
import {
  issuingCountryChoices,
  issuingCountryName,
} from "../lib/issuing-countries";
import { SUPPORTED_LANGUAGES } from "../i18n";
import type { Language } from "../i18n";
import { ConfirmDialog, Icon, Input, Select } from "../ui";
import { ERROR, OptionRow } from "./flow-editor-parts";
import { FaceMatchThreshold } from "./flow-editor-threshold";
import {
  countriesText,
  photoShowsText,
  thresholdWords,
  useExtraChecks,
  worksInText,
} from "./flow-wizard-journey";
import type { ExtraCheck } from "./flow-wizard-journey";
import {
  BOX,
  InfoTip,
  LIST,
  OVERLINE,
  PILL,
  SMALL_HINT,
} from "./flow-wizard-parts";

export interface StepProps {
  state: WizardState;
  resolved: ResolvedFlow;
  // The draft the choices make, as it would be saved.
  draft: ProofingFlowDraft;
  setState: (next: (state: WizardState) => WizardState) => void;
  setChoices: (patch: Partial<WizardChoices>) => void;
  updateDraft: (patch: Partial<ProofingFlowDraft>) => void;
  settings: ProofingSettings | undefined;
  // The languages the hosted page offers: a reason is required in each.
  locales: readonly Language[];
  // Opens a step from its top, or at one of its parts.
  goTo: (step: WizardStep, part?: string) => void;
}

const RADIO = "accent-ink mt-0.5 h-[18px] w-[18px] flex-none";
const CHECKBOX = RADIO;
const FIELD_LABEL = "flex max-w-xs flex-col gap-1 text-[13px] font-semibold";
const LOCK_SIZE = 13;

function choiceCard(on: boolean, disabled = false): string {
  const border = on
    ? "border-ink bg-surface-3"
    : "border-line-strong bg-surface";
  return `rounded-yivi has-[:focus-visible]:ring-ink/10 flex items-start gap-3 border-2 p-4 has-[:focus-visible]:ring-3 ${border} ${
    disabled ? "cursor-default border-dashed" : "cursor-pointer"
  }`;
}

// The heading a step move focuses, so a screen reader reads the new step.
export const STEP_HEADING_ID = "flow-step-heading";

function StepHeading({
  title,
  hint,
}: Readonly<{ title: string; hint: string }>): React.JSX.Element {
  return (
    <div className="flex flex-col gap-1.5">
      <h2
        id={STEP_HEADING_ID}
        tabIndex={-1}
        className="font-display text-[20px] font-bold outline-none"
      >
        {title}
      </h2>
      <p className="text-ink-soft leading-[22px]">{hint}</p>
    </div>
  );
}

// The heading of a second part of a step.
function PartHeading({
  id,
  title,
  hint,
}: Readonly<{ id: string; title: string; hint: string }>): React.JSX.Element {
  return (
    <div className="border-line mt-2 flex flex-col gap-1 border-t pt-6">
      <h2
        id={id}
        tabIndex={-1}
        className="font-display scroll-mt-28 text-[20px] font-bold outline-none"
      >
        {title}
      </h2>
      <p className="text-ink-soft text-[13.5px] leading-5">{hint}</p>
    </div>
  );
}

function toggled<T>(set: ReadonlySet<T>, value: T): Set<T> {
  const next = new Set(set);
  if (!next.delete(value)) next.add(value);
  return next;
}

// The flow's name, on Start and, when editing, on the review.
export function NameField({
  draft,
  updateDraft,
  placeholder,
  error,
}: Readonly<{
  draft: ProofingFlowDraft;
  updateDraft: (patch: Partial<ProofingFlowDraft>) => void;
  placeholder?: string;
  error: string | null;
}>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <div className="flex max-w-md flex-col gap-1.5">
      <label htmlFor="flow-name" className="font-semibold">
        {t("identityProofingFlows.wizard.name")}
      </label>
      <Input
        id="flow-name"
        placeholder={placeholder}
        value={draft.name}
        aria-invalid={error !== null || undefined}
        aria-describedby="flow-name-hint"
        onChange={(event) => updateDraft({ name: event.target.value })}
      />
      <span id="flow-name-hint" className={`${SMALL_HINT} leading-[18px]`}>
        {t("identityProofingFlows.wizard.nameHint")}
      </span>
      {error && (
        <p role="alert" className={ERROR}>
          {error}
        </p>
      )}
    </div>
  );
}

export function StartStep({
  state,
  setState,
  updateDraft,
  nameError,
}: Readonly<StepProps & { nameError: string | null }>): React.JSX.Element {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.start" as const;
  const template = state.template ?? "empty";
  // The example picked while the choices hold edits, until the maker agrees
  // to replace them.
  const [replacing, setReplacing] = useState<FlowTemplate | null>(null);

  function pick(id: FlowTemplate): void {
    if (choicesEdited(state)) setReplacing(id);
    else setState((current) => withTemplate(current, id));
  }

  return (
    <>
      <StepHeading title={t(`${key}.title`)} hint={t(`${key}.hint`)} />
      <div className="grid grid-cols-[repeat(auto-fill,minmax(240px,1fr))] gap-3">
        {FLOW_TEMPLATES.map((id) => {
          const tag = t(`${key}.templates.${id}.tag`);
          return (
            <label
              key={id}
              aria-label={t(`${key}.templates.${id}.title`)}
              className={choiceCard(state.template === id)}
            >
              <input
                type="radio"
                name="flow-template"
                className={RADIO}
                checked={state.template === id}
                onChange={() => pick(id)}
              />
              <span className="flex flex-col gap-1">
                <span className="flex flex-wrap items-center gap-2">
                  <span className="text-[15px] font-bold">
                    {t(`${key}.templates.${id}.title`)}
                  </span>
                  {tag && <span className={PILL}>{tag}</span>}
                </span>
                <span className="text-ink-soft text-[13.5px] leading-5">
                  {t(`${key}.templates.${id}.hint`)}
                </span>
              </span>
            </label>
          );
        })}
      </div>
      <NameField
        draft={state.draft}
        updateDraft={updateDraft}
        placeholder={t(`${key}.templates.${template}.name`)}
        error={nameError}
      />
      {replacing !== null && (
        <ConfirmDialog
          title={t(`${key}.replace.title`)}
          message={t(`${key}.replace.message`)}
          confirmLabel={t(`${key}.replace.confirm`)}
          onClose={() => setReplacing(null)}
          onConfirm={() => {
            setState((current) => withTemplate(current, replacing));
            setReplacing(null);
          }}
        />
      )}
    </>
  );
}

const LEVEL_OPTIONS = ["none", "low", "substantial", "high"] as const;

export function LevelPart({
  state,
  resolved,
  draft,
  setState,
}: Readonly<StepProps>): React.JSX.Element {
  const { t, i18n } = useTranslation();
  const key = "identityProofingFlows.wizard.level" as const;
  const current = state.choices.level === "" ? "none" : state.choices.level;
  const recommended = templateLevel(state.template);
  const example =
    state.template === null
      ? ""
      : t(
          `identityProofingFlows.wizard.start.templates.${state.template}.title`,
        );

  return (
    <>
      <PartHeading
        id="flow-level"
        title={t(`${key}.title`)}
        hint={t(
          state.template !== null && state.template !== "empty"
            ? `${key}.hintExample`
            : `${key}.hint`,
        )}
      />
      <div className="flex flex-col gap-2.5">
        {LEVEL_OPTIONS.map((level) => {
          const disabled = level === "high";
          const on = current === level;
          const ref = t(`${key}.items.${level}.ref`);
          const asks = t(`${key}.items.${level}.asks`);
          const apps = t(`${key}.items.${level}.apps`);
          const yivi = t(`${key}.items.${level}.yivi`);
          const isRecommended =
            recommended !== null &&
            (recommended === "" ? "none" : recommended) === level;
          return (
            <div key={level} className="relative">
              <label className={`${choiceCard(on, disabled)} pr-12`}>
                <input
                  type="radio"
                  name="flow-level"
                  className={RADIO}
                  checked={on}
                  disabled={disabled}
                  onChange={() => {
                    if (level !== "high") {
                      setState((current) =>
                        withLevel(current, level === "none" ? "" : level),
                      );
                    }
                  }}
                />
                <span className="flex flex-col gap-1">
                  <span className="flex flex-wrap items-center gap-2">
                    <span
                      className={`rounded-md px-2.5 py-0.5 text-[12.5px] font-bold ${
                        disabled || level === "none"
                          ? "bg-surface-3 text-ink-soft"
                          : "bg-ink text-surface"
                      }`}
                    >
                      {ref}
                    </span>
                    <span
                      className={`text-[15px] font-bold ${disabled ? "text-ink-soft" : ""}`}
                    >
                      {t(`${key}.items.${level}.title`)}
                    </span>
                    {isRecommended && !disabled && (
                      <span className="bg-highlight text-link rounded-full px-2 py-0.5 text-[12px] font-semibold">
                        {t(`${key}.recommended`, { example })}
                      </span>
                    )}
                    {disabled && (
                      <span className="bg-surface-3 text-ink-soft rounded-full px-2 py-0.5 text-[12px] font-semibold">
                        {t(`${key}.notYet`)}
                      </span>
                    )}
                  </span>
                  <span className="text-[13.5px] leading-5">
                    {t(`${key}.items.${level}.plain`)}
                  </span>
                  {apps && (
                    <span className="flex">
                      <span className={PILL}>{apps}</span>
                    </span>
                  )}
                  {yivi && (
                    <span className="text-ink-soft text-[12.5px] leading-[18px]">
                      {yivi}
                    </span>
                  )}
                </span>
              </label>
              <span className="absolute top-4 right-4">
                <InfoTip
                  label={t("identityProofingFlows.wizard.info", { item: ref })}
                  align="end"
                >
                  {asks && (
                    <span>
                      <span className="font-semibold">{t(`${key}.asks`)}</span>{" "}
                      {asks}
                    </span>
                  )}
                  <span>
                    <span className="font-semibold">
                      {t(disabled ? `${key}.whyNot` : `${key}.does`)}
                    </span>{" "}
                    {t(`${key}.items.${level}.does`, {
                      min: formatFaceMatch(
                        SUBSTANTIAL_FACE_MATCH_FLOOR,
                        i18n.language,
                      ),
                    })}
                  </span>
                </InfoTip>
              </span>
            </div>
          );
        })}
      </div>
      <LevelBrings state={state} resolved={resolved} draft={draft} />
    </>
  );
}

// What the picked level makes the flow check, apart from what the flow adds.
function LevelBrings({
  state,
  resolved,
  draft,
}: Readonly<
  Pick<StepProps, "state" | "resolved" | "draft">
>): React.JSX.Element {
  const { t, i18n } = useTranslation();
  const key = "identityProofingFlows.wizard.level" as const;
  const strength = "identityProofingFlows.wizard.review.strength" as const;
  const receive = "identityProofingFlows.wizard.review.receive" as const;
  const required = requiredByLevel(state.choices.level);
  if (required.length === 0) {
    return <p className={SMALL_HINT}>{t(`${key}.bringsNothing`)}</p>;
  }
  const yivi = yiviCheckNotes(resolved, state.choices.level === "substantial")
    .map((note) => t(`${receive}.yivi.${note}`))
    .join(" ");
  const apps = [
    ...(resolved.idem
      ? [{ app: "idem" as const, text: t(`${receive}.idem.checks`) }]
      : []),
    ...(resolved.yivi && yivi ? [{ app: "yivi" as const, text: yivi }] : []),
  ];
  return (
    <div className={`${BOX} gap-2 px-4 py-3`}>
      <span className="font-semibold">{t(`${key}.brings`)}</span>
      <ul className={LIST}>
        {required.map((check) => (
          <li key={check}>
            {t(`${strength}.${check}`, {
              threshold: thresholdWords(draft, i18n.language, t),
            })}{" "}
            <span className={`${PILL} inline-flex items-center gap-1`}>
              <Icon name="lock" size={LOCK_SIZE} />
              {t(`${strength}.required`)}
            </span>
          </li>
        ))}
      </ul>
      {apps.map(({ app, text }) => (
        <span key={app} className="text-ink-soft text-[13px] leading-[19px]">
          <span className="font-semibold">{t(`${receive}.apps.${app}`)}</span>{" "}
          {text}
        </span>
      ))}
    </div>
  );
}

type NeedNote =
  | "detailsAdded"
  | "ageOff"
  | "holderSubstantial"
  | "ageWithDetails"
  | "browserStep";

// The note under a need, or none.
function needNote(
  need: Need,
  state: WizardState,
  resolved: ResolvedFlow,
): NeedNote | null {
  const on = resolved.needs.has(need);
  if (need === "details" && resolved.uploads) return "detailsAdded";
  if (need === "age" && resolved.uploads) return "ageOff";
  if (need === "holder" && state.choices.level === "substantial") {
    return "holderSubstantial";
  }
  if (need === "age" && on && resolved.needs.has("details")) {
    return "ageWithDetails";
  }
  if (
    (need === "address" ||
      need === "diploma" ||
      need === "employment" ||
      need === "vog") &&
    on
  ) {
    return "browserStep";
  }
  return null;
}

const NEED_TAGS: Partial<Record<Need, "browser" | "chip" | "selfie">> = {
  address: "browser",
  diploma: "browser",
  employment: "browser",
  vog: "browser",
  docImages: "browser",
  bsn: "chip",
  chipChecks: "chip",
  chipPhoto: "chip",
  holder: "selfie",
  faceScores: "selfie",
  selfie: "selfie",
};

const RECORD_NEEDS: readonly Need[] = [
  "chipChecks",
  "faceScores",
  "chipPhoto",
  "selfie",
  "docImages",
];

function MinimumAge({
  draft,
  updateDraft,
}: Readonly<Pick<StepProps, "draft" | "updateDraft">>): React.JSX.Element {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.needs" as const;
  const listed = AGE_OVER_CHOICES.includes(Number(draft.ageOver));
  return (
    <div className="flex flex-wrap items-center gap-2.5 sm:ml-[30px]">
      <label htmlFor="flow-age-over" className="text-[13px] font-semibold">
        {t(`${key}.age`)}
      </label>
      <Select
        id="flow-age-over"
        size="compact"
        className="w-40"
        value={draft.ageOver}
        onChange={(event) => updateDraft({ ageOver: event.target.value })}
      >
        {AGE_OVER_CHOICES.map((age) => (
          <option key={age} value={String(age)}>
            {t(`${key}.ageOption`, { age })}
          </option>
        ))}
        {/* An older flow may keep an age the service no longer offers. */}
        {!listed && (
          <option value={draft.ageOver}>
            {t(`${key}.ageOption`, { age: draft.ageOver })}
          </option>
        )}
      </Select>
      {!listed && <span className={SMALL_HINT}>{t(`${key}.ageKept`)}</span>}
    </div>
  );
}

function BsnPolicy({
  draft,
  updateDraft,
  indent = false,
}: Readonly<
  Pick<StepProps, "draft" | "updateDraft"> & { indent?: boolean }
>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <label className={`${FIELD_LABEL} ${indent ? "sm:ml-[30px]" : ""}`}>
      {t("identityProofingFlows.wizard.needs.bsn")}
      <Select
        value={askedBsnPolicy(draft, true)}
        onChange={(event) =>
          updateDraft({
            bsnPolicy:
              BSN_POLICIES.find((policy) => policy === event.target.value) ??
              draft.bsnPolicy,
          })
        }
      >
        {BSN_POLICIES.filter((policy) => policy !== BSN_POLICY_OMIT).map(
          (policy) => (
            <option key={policy} value={policy}>
              {t(`identityProofingFlows.bsnPolicies.${policy}`)}
            </option>
          ),
        )}
      </Select>
    </label>
  );
}

function NeedRow(
  props: Readonly<StepProps & { need: Need }>,
): React.JSX.Element {
  const { need, state, resolved, setChoices, draft, updateDraft, goTo } = props;
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.needs" as const;
  const substantial = state.choices.level === "substantial";
  const byLevel = need === "holder" && substantial;
  const on = resolved.needs.has(need) || byLevel;
  const locked =
    ((need === "details" || need === "age") && resolved.uploads) || byLevel;
  const note = needNote(need, state, resolved);
  const tag = NEED_TAGS[need];
  const id = `flow-need-${need}`;
  return (
    <div className="border-line flex flex-col gap-2.5 border-t p-4">
      <div className="flex items-start gap-3">
        <input
          id={id}
          type="checkbox"
          className={CHECKBOX}
          checked={on}
          disabled={locked}
          aria-describedby={`${id}-hint`}
          onChange={() =>
            setChoices({ needs: toggled(state.choices.needs, need) })
          }
        />
        <label
          htmlFor={id}
          className={`flex flex-col gap-0.5 ${locked ? "cursor-default" : "cursor-pointer"}`}
        >
          <span className="flex flex-wrap items-center gap-2">
            <span className="font-semibold">
              {t(`${key}.items.${need}.title`)}
            </span>
            {tag && <span className={PILL}>{t(`${key}.tags.${tag}`)}</span>}
          </span>
          <span
            id={`${id}-hint`}
            className="text-ink-soft text-[13px] leading-[19px]"
          >
            {t(`${key}.items.${need}.hint`)}
          </span>
        </label>
      </div>
      {note && (
        <p className="bg-highlight text-link flex flex-wrap items-center gap-1 rounded-lg px-3 py-2 text-[13px] leading-[19px] sm:ml-[30px]">
          {byLevel && <Icon name="lock" size={LOCK_SIZE} />}
          {t(`${key}.notes.${note}`)}
          {byLevel && (
            <button
              type="button"
              className="cursor-pointer font-semibold underline"
              onClick={() => goTo("start", "flow-level")}
            >
              {t(`${key}.changeStrength`)}
            </button>
          )}
        </p>
      )}
      {need === "age" && on && (
        <MinimumAge draft={draft} updateDraft={updateDraft} />
      )}
      {need === "bsn" && on && (
        <BsnPolicy draft={draft} updateDraft={updateDraft} indent />
      )}
    </div>
  );
}

export function NeedsStep(props: Readonly<StepProps>): React.JSX.Element {
  const { state, resolved, setChoices, updateDraft, goTo } = props;
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.needs" as const;
  const { draft } = state;
  const settled = requiredByLevel(state.choices.level);
  const stepReviews = flowAddons(state, resolved).filter(
    ({ addon }) => addon !== "review" && addon.startsWith("review"),
  );
  const reviewToggles: Partial<Record<Addon, () => void>> = {
    reviewAddress: () =>
      setChoices({ reviewAddress: !state.choices.reviewAddress }),
    reviewDiploma: () =>
      setChoices({ reviewDiploma: !state.choices.reviewDiploma }),
    reviewEmployment: () =>
      setChoices({ reviewEmployment: !state.choices.reviewEmployment }),
  };

  return (
    <>
      <StepHeading title={t(`${key}.title`)} hint={t(`${key}.hint`)} />
      <p className="bg-highlight text-link flex flex-wrap items-center gap-1 rounded-lg px-3 py-2 text-[13px] leading-[19px]">
        {settled.length > 0
          ? t(`${key}.levelSettles.some`, {
              list: settled
                .map((item) => t(`${key}.levelSettles.items.${item}`))
                .join(", "),
            })
          : t(`${key}.levelSettles.none`)}
        {state.choices.level !== "" && (
          <button
            type="button"
            className="cursor-pointer font-semibold underline"
            onClick={() => goTo("start", "flow-level")}
          >
            {t(`${key}.changeStrength`)}
          </button>
        )}
      </p>
      <div className={BOX}>
        <div className="bg-surface-2 rounded-t-yivi flex gap-3 p-4">
          <input
            type="checkbox"
            className={CHECKBOX}
            checked
            disabled
            aria-label={t(`${key}.outcome.title`)}
          />
          <span className="flex flex-col gap-0.5">
            <span className="font-semibold">{t(`${key}.outcome.title`)}</span>
            <span className="text-ink-soft text-[13px]">
              {t(`${key}.outcome.hint`)}
            </span>
          </span>
        </div>
        <div className="border-line border-t px-4 pt-4">
          <span className={`${OVERLINE} text-[12px]`}>
            {t(`${key}.groups.person`)}
          </span>
        </div>
        {NEEDS.filter((need) => !RECORD_NEEDS.includes(need)).map((need) => (
          <NeedRow key={need} {...props} need={need} />
        ))}
      </div>
      <div className={BOX}>
        <div className="bg-surface-2 rounded-t-yivi flex flex-col gap-0.5 px-4 py-3">
          <h3 className="font-bold">{t(`${key}.records.title`)}</h3>
          <span className="text-ink-soft text-[13px]">
            {t(`${key}.records.hint`)}
          </span>
        </div>
        {RECORD_NEEDS.map((need) => (
          <NeedRow key={need} {...props} need={need} />
        ))}
      </div>
      <fieldset className="border-line rounded-yivi flex flex-col gap-2.5 border p-4">
        <legend className="px-1.5 text-[15px] font-bold">
          {t(`${key}.decides.legend`)}
        </legend>
        {(["auto", "colleague"] as const).map((who) => (
          <RadioRow
            key={who}
            name="flow-decides"
            checked={draft.alwaysReview === (who === "colleague")}
            title={t(`${key}.decides.${who}.title`)}
            hint={t(`${key}.decides.${who}.hint`)}
            onPick={() => updateDraft({ alwaysReview: who === "colleague" })}
          />
        ))}
        {stepReviews.length > 0 && (
          <div className="border-line flex flex-col gap-2 border-t pt-2.5">
            <span className="text-[13px] font-semibold">
              {t(`${key}.decides.alsoApprove`)}
            </span>
            {stepReviews.map(({ addon, on }) => (
              <OptionRow
                key={addon}
                id={`flow-${addon}`}
                checked={on}
                label={t(
                  `identityProofingFlows.wizard.how.addons.${addon}.title`,
                )}
                hint={t(
                  `identityProofingFlows.wizard.how.addons.${addon as "reviewAddress"}.hint`,
                )}
                onChange={reviewToggles[addon]}
              />
            ))}
          </div>
        )}
      </fieldset>
    </>
  );
}

function ReasonFields({
  need,
  reasonKey,
  draft,
  updateDraft,
  locales,
}: Readonly<
  Pick<StepProps, "draft" | "updateDraft" | "locales"> & {
    need: Need;
    reasonKey: string;
  }
>): React.JSX.Element {
  const { t, i18n } = useTranslation();
  const key = "identityProofingFlows.wizard.explain" as const;
  const required = needReasonRequired(need);
  const example = t(`identityProofingFlows.wizard.needs.items.${need}.example`);
  return (
    <div className="grid grid-cols-[repeat(auto-fit,minmax(min(220px,100%),1fr))] gap-2.5">
      {SUPPORTED_LANGUAGES.map((locale) => {
        const id = `flow-reason-${reasonKey}-${locale}`;
        const language = t(`common.languageName.${locale}`);
        const needed = required && locales.includes(locale);
        return (
          <div key={locale} className="flex flex-col gap-1">
            <label htmlFor={id} className="text-[12.5px] font-semibold">
              {t(needed ? `${key}.reason` : `${key}.reasonOptional`, {
                language,
              })}
            </label>
            <Input
              id={id}
              value={draft.attributeReasons[reasonKey]?.[locale] ?? ""}
              maxLength={MAX_ATTRIBUTE_REASON_CHARS}
              placeholder={locale === i18n.language ? example : undefined}
              aria-required={needed || undefined}
              onChange={(event) =>
                updateDraft({
                  attributeReasons: {
                    ...draft.attributeReasons,
                    [reasonKey]: {
                      ...draft.attributeReasons[reasonKey],
                      [locale]: event.target.value,
                    },
                  },
                })
              }
            />
          </div>
        );
      })}
    </div>
  );
}

// The page the person sees before they start, written as you type.
export function ExplainStep(
  props: Readonly<StepProps & { orgName: string }>,
): React.JSX.Element {
  const { resolved, draft, locales, orgName } = props;
  const { t, i18n } = useTranslation();
  const key = "identityProofingFlows.wizard.explain" as const;
  const items = explainedNeeds(resolved);
  const shown =
    locales.find((locale) => locale === i18n.language) ?? locales[0];

  return (
    <>
      <StepHeading title={t(`${key}.title`)} hint={t(`${key}.hint`)} />
      {items.length === 0 ? (
        <p className="bg-surface-2 text-ink-soft rounded-yivi px-4 py-3.5">
          {t(`${key}.nothing`)}
        </p>
      ) : (
        <div className="border-line-strong rounded-card flex max-w-[720px] flex-col border-[1.5px] border-dashed">
          <div className="bg-surface-2 border-line rounded-t-card flex flex-col gap-0.5 border-b px-4.5 py-3.5">
            <span className="flex flex-wrap items-center gap-2">
              <span className="bg-highlight text-link rounded-full px-2 py-0.5 text-[12px] font-semibold">
                {t(`${key}.preview`)}
              </span>
              <span className={`${OVERLINE} text-[12px]`}>
                {t(`${key}.reads`)}
              </span>
            </span>
            <span className="text-[16px] font-bold">
              {t(`${key}.mockTitle`, { org: orgName })}
            </span>
            <span className="text-ink-soft text-[13px] leading-[19px]">
              {t(`${key}.mockHint`)}
            </span>
          </div>
          {items.map((need, index) => {
            const reasonKey = needReasonKey(need) ?? need;
            const reason =
              shown === undefined ? "" : draftReason(draft, reasonKey, shown);
            const missing = reason === "" && needReasonRequired(need);
            let tone = "";
            if (missing) tone = "text-error";
            else if (reason === "") tone = "text-ink-soft";
            return (
              <div
                key={need}
                className={`flex flex-col gap-2.5 px-4.5 py-3.5 ${
                  index > 0 ? "border-line border-t" : ""
                }`}
              >
                <span className="flex flex-col gap-0.5">
                  <span className="font-semibold">
                    {t(
                      `identityProofingFlows.wizard.needs.items.${need}.title`,
                    )}
                  </span>
                  <span className={`text-[13.5px] leading-5 italic ${tone}`}>
                    {reason ? `“${reason}”` : t(`${key}.noReason`)}
                  </span>
                </span>
                <ReasonFields {...props} need={need} reasonKey={reasonKey} />
              </div>
            );
          })}
        </div>
      )}
    </>
  );
}

function Fork({
  legend,
  id,
  children,
}: Readonly<{
  legend: string;
  id?: string;
  children: React.ReactNode;
}>): React.JSX.Element {
  return (
    <fieldset
      id={id}
      className="border-line rounded-yivi flex flex-col gap-2.5 border p-4"
    >
      <legend className="px-1.5 text-[15px] font-bold">{legend}</legend>
      {children}
    </fieldset>
  );
}

function RadioRow({
  name,
  checked,
  disabled,
  title,
  tag,
  hint,
  onPick,
}: Readonly<{
  name: string;
  checked: boolean;
  disabled?: boolean;
  title: string;
  tag?: string;
  hint: string;
  onPick: () => void;
}>): React.JSX.Element {
  return (
    <label
      aria-label={title}
      className={`flex items-start gap-3 ${disabled ? "text-muted cursor-default" : "cursor-pointer"}`}
    >
      <input
        type="radio"
        name={name}
        className={RADIO}
        checked={checked}
        disabled={disabled}
        onChange={onPick}
      />
      <span className="flex flex-col gap-0.5">
        <span className="flex flex-wrap items-center gap-2">
          <span className="font-semibold">{title}</span>
          {tag && <span className={PILL}>{tag}</span>}
        </span>
        <span className="text-ink-soft text-[13px] leading-[19px]">{hint}</span>
      </span>
    </label>
  );
}

function DocForkChoice({
  resolved,
  setChoices,
}: Readonly<Pick<StepProps, "resolved" | "setChoices">>): React.JSX.Element {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.how.docFork" as const;
  const { chipForced, photoForced, docDataNeeded, methodOrigin } = resolved;
  const noneReason = t(
    photoForced ? `${key}.reasons.photos` : `${key}.reasons.data`,
  );
  const forks: { id: DocFork; disabled: boolean; reason: string }[] = [
    { id: "chip", disabled: photoForced, reason: t(`${key}.reasons.photos`) },
    {
      id: "photo",
      disabled: chipForced,
      reason: t(`${key}.reasons.${methodOrigin}`),
    },
    { id: "both", disabled: false, reason: "" },
    {
      id: "none",
      disabled: chipForced || photoForced || docDataNeeded,
      reason: chipForced ? t(`${key}.reasons.${methodOrigin}`) : noneReason,
    },
  ];
  return (
    <Fork id="flow-needs-how" legend={t(`${key}.legend`)}>
      {resolved.methodOpen && <p className={SMALL_HINT}>{t(`${key}.open`)}</p>}
      {forks.map((fork) => (
        <RadioRow
          key={fork.id}
          name="flow-doc-fork"
          // A "none" no one chose is no answer: no step, no sender's photo.
          checked={
            resolved.docFork === fork.id &&
            (fork.id !== "none" || resolved.refOnly)
          }
          disabled={fork.disabled}
          title={t(`${key}.${fork.id}.title`)}
          tag={t(`${key}.${fork.id}.app`)}
          hint={[
            t(`${key}.${fork.id}.hint`),
            fork.disabled
              ? t(`${key}.notPossible`, { reason: fork.reason })
              : "",
          ]
            .filter(Boolean)
            .join(" ")}
          onPick={() => setChoices({ docFork: fork.id })}
        />
      ))}
    </Fork>
  );
}

// Which service takes the document photo: the ones the deployment has can be
// picked. Regula DocReader reads the document only, so not when the scan
// takes the selfie too.
function DocumentProviderChoice({
  resolved,
  draft,
  updateDraft,
}: Readonly<
  Pick<StepProps, "resolved" | "draft" | "updateDraft">
>): React.JSX.Element {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.how.documentProvider" as const;
  const available = resolved.documentProviders;
  const picked = draftDocumentProvider(draft, available);
  function reason(provider: DocumentProvider): string {
    if (provider === DOCUMENT_PROVIDER_REGULA && scanTakesSelfie(resolved)) {
      return t(`${key}.reasons.selfie`);
    }
    return available !== undefined && !available.includes(provider)
      ? t(`${key}.reasons.notSetUp`)
      : "";
  }
  return (
    <Fork id="flow-document-provider" legend={t(`${key}.legend`)}>
      {DOCUMENT_PROVIDERS.map((provider) => {
        const why = reason(provider);
        return (
          <RadioRow
            key={provider}
            name="flow-document-provider"
            checked={picked === provider}
            disabled={why !== "" && picked !== provider}
            title={t(`${key}.${provider}.title`)}
            hint={[
              t(`${key}.${provider}.hint`),
              why ? t(`${key}.notPossible`, { reason: why }) : "",
            ]
              .filter(Boolean)
              .join(" ")}
            onPick={() => updateDraft({ documentProvider: provider })}
          />
        );
      })}
    </Fork>
  );
}

function AppsChoice({
  state,
  resolved,
  setChoices,
}: Readonly<
  Pick<StepProps, "state" | "resolved" | "setChoices">
>): React.JSX.Element {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.how.apps" as const;
  const { choices } = state;
  // A stored flow that chose no app runs in both.
  const both = !choices.yivi && !choices.idem && !resolved.appsOpen;
  const on = { yivi: choices.yivi || both, idem: choices.idem || both };
  return (
    <Fork id="flow-apps" legend={t(`${key}.legend`)}>
      <p className="bg-highlight text-link rounded-lg px-3 py-2 text-[13px] leading-[19px]">
        {worksInText(state, resolved, t)}
      </p>
      {appsChoosable(resolved) && !resolved.methodOpen && (
        <>
          {(["yivi", "idem"] as const).map((app) => (
            <OptionRow
              key={app}
              id={`flow-app-${app}`}
              checked={on[app]}
              disabled={on[app] && !(on.yivi && on.idem)}
              label={t(`${key}.${app}.title`)}
              hint={t(`${key}.${app}.hint`)}
              onChange={() => setChoices({ ...on, [app]: !on[app] })}
            />
          ))}
          <span className={SMALL_HINT}>{t(`${key}.both`)}</span>
        </>
      )}
    </Fork>
  );
}

// The step on how the person does it. The document, its kind and the place of
// the selfie each decide which app can run the flow, so the apps close it.
export function HowStep(props: Readonly<StepProps>): React.JSX.Element {
  const { state, resolved, draft, setChoices, updateDraft } = props;
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.how" as const;
  const extraChecks = useExtraChecks(props);
  // A stored flow may match the app selfie against the sender's photo instead
  // of the photographed document.
  const photoReference =
    state.choices.photoReference && resolved.photo && !resolved.chip;
  const showFaceFork =
    resolved.face &&
    state.choices.level !== "substantial" &&
    resolved.photo &&
    (resolved.chip || photoReference);
  const faceWheres: FaceWhere[] = ["app", "browser"];
  return (
    <>
      <StepHeading title={t(`${key}.title`)} hint={t(`${key}.hint`)} />
      <DocForkChoice resolved={resolved} setChoices={setChoices} />
      {resolved.photo && (
        <DocumentProviderChoice
          resolved={resolved}
          draft={draft}
          updateDraft={updateDraft}
        />
      )}
      <ExtraChecks rows={extraChecks} />
      {!resolved.refOnly && (
        <Fork id="flow-documents" legend={t(`${key}.documents`)}>
          <DocumentsEditor {...props} />
        </Fork>
      )}
      {showFaceFork && (
        <Fork id="flow-face-where" legend={t(`${key}.faceFork.legend`)}>
          {resolved.faceWhereOpen && (
            <p className={SMALL_HINT}>{t(`${key}.docFork.open`)}</p>
          )}
          {faceWheres.map((where) => (
            <RadioRow
              key={where}
              name="flow-face-where"
              checked={!resolved.faceWhereOpen && resolved.faceWhere === where}
              title={t(
                `${key}.faceFork.${where === "app" && photoReference ? "appReference" : where}.title`,
              )}
              hint={t(
                `${key}.faceFork.${where === "app" && photoReference ? "appReference" : where}.hint`,
              )}
              onPick={() => setChoices({ faceWhere: where })}
            />
          ))}
        </Fork>
      )}
      {resolved.face && resolved.faceWhere === "app" && (
        <div className="border-line rounded-yivi border px-4 py-3.5">
          <FaceMatchThreshold draft={draft} update={updateDraft} />
        </div>
      )}
      <AppsChoice state={state} resolved={resolved} setChoices={setChoices} />
    </>
  );
}

function ExtraChecks({
  rows,
}: Readonly<{ rows: readonly ExtraCheck[] }>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <>
      {rows.map((addon) => (
        <label
          key={addon.id}
          className={`rounded-yivi flex cursor-pointer items-start gap-3 border px-3.5 py-3 ${
            addon.on ? "border-ink bg-surface-2" : "border-line bg-surface"
          }`}
        >
          <input
            type="checkbox"
            className={CHECKBOX}
            checked={addon.on}
            onChange={addon.toggle}
          />
          <span className="flex flex-col gap-0.5">
            <span className="font-semibold">{addon.title}</span>
            <span className="text-ink-soft text-[13px] leading-[19px]">
              {addon.hint}
            </span>
            {addon.cost && (
              <span className="text-[12.5px] leading-[18px]">
                <span className="font-semibold">
                  {t("identityProofingFlows.wizard.how.addons.costLabel")}
                </span>{" "}
                {addon.cost}
              </span>
            )}
          </span>
        </label>
      ))}
    </>
  );
}

// The kinds whose hint names the countries they come from.
const COUNTRY_KINDS: ReadonlySet<string> = new Set([
  "passport",
  "identity_card",
]);

function DocumentsEditor({
  state,
  resolved,
  setChoices,
  updateDraft,
}: Readonly<StepProps>): React.JSX.Element {
  const { t, i18n } = useTranslation();
  const key = "identityProofingFlows.wizard.documents" as const;
  const { draft } = state;
  const { countriesChosen } = state.choices;
  function pickScope(countryScope: "any" | "only"): void {
    updateDraft({ countryScope });
    setChoices({ countriesChosen: true });
  }
  const choices = useMemo(
    () => issuingCountryChoices(i18n.language, t),
    [i18n.language, t],
  );
  const open = choices.filter(
    (choice) => !draft.issuingCountries.includes(choice.code),
  );
  const physical =
    draft.documentKinds.size > 0 || draft.otherDocumentTypes.length > 0;
  let personalNote: { text: string; muted: boolean } | null = null;
  if (resolved.yiviBlock !== null) {
    personalNote = {
      text: t(`${key}.personalDataBlocked`, {
        reason: t(
          `identityProofingFlows.wizard.how.apps.yiviBlocks.${resolved.yiviBlock}`,
        ),
      }),
      muted: true,
    };
  } else if (draft.personalData) {
    personalNote = {
      text: t(
        physical
          ? `${key}.personalDataWithDocuments`
          : `${key}.personalDataAlone`,
      ),
      muted: false,
    };
  }

  return (
    <>
      <div className={`${BOX} divide-line divide-y`}>
        {DOCUMENT_KINDS.map((kind) => (
          <div key={kind} className="px-4 py-3.5">
            <OptionRow
              id={`flow-doc-${kind}`}
              checked={draft.documentKinds.has(kind)}
              label={t(`identityProofingFlows.editor.documents.${kind}`)}
              hint={
                COUNTRY_KINDS.has(kind) && draft.countryScope === "only"
                  ? countriesText(draft, i18n.language, t)
                  : t(`${key}.hints.${kind}`)
              }
              onChange={() =>
                updateDraft({
                  documentKinds: toggled(draft.documentKinds, kind),
                })
              }
            />
          </div>
        ))}
        <div className="flex flex-col gap-2 px-4 py-3.5">
          <div className="flex items-start gap-2">
            <OptionRow
              id="flow-doc-personal-data"
              checked={resolved.personalData}
              disabled={resolved.yiviBlock !== null}
              label={t(`${key}.personalData`)}
              hint={t(`${key}.personalDataHint`)}
              onChange={() =>
                updateDraft({ personalData: !draft.personalData })
              }
            />
            <InfoTip
              label={t("identityProofingFlows.wizard.info", {
                item: t(`${key}.personalData`),
              })}
            >
              {t(`${key}.personalDataInfo`)}
            </InfoTip>
          </div>
          {personalNote && (
            <p
              className={`rounded-lg px-3 py-2 text-[13px] leading-[19px] sm:ml-[30px] ${
                personalNote.muted
                  ? "bg-surface-3 text-ink-soft"
                  : "bg-highlight text-link"
              }`}
            >
              {personalNote.text}
            </p>
          )}
        </div>
      </div>
      <fieldset id="flow-countries" className="flex flex-col gap-2">
        <legend className="mb-1.5 font-semibold">{t(`${key}.issuedBy`)}</legend>
        <label className="flex cursor-pointer items-center gap-2.5">
          <input
            type="radio"
            name="flow-country-scope"
            className={RADIO}
            checked={countriesChosen && draft.countryScope === "any"}
            onChange={() => pickScope("any")}
          />
          {t("identityProofingFlows.editor.documents.any")}
        </label>
        <label className="flex cursor-pointer items-center gap-2.5">
          <input
            type="radio"
            name="flow-country-scope"
            className={RADIO}
            checked={countriesChosen && draft.countryScope === "only"}
            onChange={() => pickScope("only")}
          />
          {t("identityProofingFlows.editor.documents.only")}
        </label>
        {draft.countryScope === "only" && (
          <div className="ml-7 flex max-w-md flex-col gap-2">
            {draft.issuingCountries.length > 0 && (
              <ul className="border-line rounded-yivi divide-line divide-y border">
                {draft.issuingCountries.map((code) => {
                  const name = issuingCountryName(code, i18n.language, t);
                  return (
                    <li
                      key={code}
                      className="flex items-center justify-between py-1 pr-1.5 pl-3.5"
                    >
                      {name}
                      <button
                        type="button"
                        aria-label={t(
                          "identityProofingFlows.editor.documents.remove",
                          { country: name },
                        )}
                        className="text-ink hover:bg-surface-3 rounded-yivi h-9 cursor-pointer px-2.5 font-semibold"
                        onClick={() =>
                          updateDraft({
                            issuingCountries: draft.issuingCountries.filter(
                              (kept) => kept !== code,
                            ),
                          })
                        }
                      >
                        {t(
                          "identityProofingFlows.editor.documents.removeLabel",
                        )}
                      </button>
                    </li>
                  );
                })}
              </ul>
            )}
            <label htmlFor="flow-country-add" className="sr-only">
              {t("identityProofingFlows.editor.documents.add")}
            </label>
            <Select
              id="flow-country-add"
              value=""
              onChange={(event) => {
                const code = event.target.value;
                if (code === "") {
                  return;
                }
                updateDraft({
                  issuingCountries: [...draft.issuingCountries, code],
                });
              }}
            >
              <option value="">{t(`${key}.addPlaceholder`)}</option>
              {open.map((choice) => (
                <option key={choice.code} value={choice.code}>
                  {choice.name}
                </option>
              ))}
            </Select>
            <span className={SMALL_HINT}>{t(`${key}.addHint`)}</span>
          </div>
        )}
      </fieldset>
    </>
  );
}

// The settings an organisation default fills in, shown before the flow is made.
export function PrivacyPart(props: Readonly<StepProps>): React.JSX.Element {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.privacy" as const;
  return (
    <>
      <PartHeading
        id="flow-privacy"
        title={t(`${key}.title`)}
        hint={t(`${key}.hint`)}
      />
      <PrivacyEditor {...props} />
      <SendingEditor {...props} />
    </>
  );
}

// Whether one thing on the document photos is blurred.
function BlurChoice({
  id,
  label,
  hint,
  checked,
  onChange,
}: Readonly<{
  id: string;
  label: string;
  hint: string;
  checked: boolean;
  onChange: (checked: boolean) => void;
}>): React.JSX.Element {
  return (
    <div className="flex items-start gap-3 text-[13px]">
      <input
        id={id}
        type="checkbox"
        className={CHECKBOX}
        checked={checked}
        aria-describedby={`${id}-hint`}
        onChange={(event) => onChange(event.target.checked)}
      />
      <div className="flex flex-col gap-0.5">
        <label htmlFor={id} className="cursor-pointer font-semibold">
          {label}
        </label>
        <span id={`${id}-hint`} className={SMALL_HINT}>
          {hint}
        </span>
      </div>
    </div>
  );
}

function PrivacyEditor({
  draft,
  resolved,
  updateDraft,
  settings,
}: Readonly<StepProps>): React.JSX.Element {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.how" as const;
  const orgDays = settings?.dataRetentionDays;

  function retentionLabel(seconds: number): string {
    if (seconds === FOLLOW_ORG) {
      return orgDays === undefined
        ? t("identityProofingFlows.editor.orgDefault")
        : t(`${key}.retentionDefault`, { days: orgDays });
    }
    const days = wholeDays(seconds);
    return days === undefined
      ? t("identityProofingFlows.editor.privacy.retentionSeconds", {
          count: seconds,
        })
      : t("identityProofing.settings.days", { count: days });
  }

  return (
    <div className="flex flex-col gap-4">
      <label className={FIELD_LABEL}>
        {t(`${key}.retention`)}
        <Select
          value={String(draft.retentionSeconds)}
          onChange={(event) =>
            updateDraft({ retentionSeconds: Number(event.target.value) })
          }
        >
          {retentionChoices(draft.retentionSeconds).map((seconds) => (
            <option key={seconds} value={seconds}>
              {retentionLabel(seconds)}
            </option>
          ))}
        </Select>
        <span className={`${SMALL_HINT} font-normal`}>
          {t(`${key}.retentionHint`)}
        </span>
      </label>
      {resolved.photo && (
        <fieldset className="flex flex-col gap-3">
          <legend className="mb-2 text-[13px] font-semibold">
            {t(`${key}.photos`)}
          </legend>
          <BlurChoice
            id="flow-blur-bsn"
            label={t(`${key}.blur`)}
            hint={t(`${key}.blurHint`)}
            checked={draft.blackOutBsn}
            onChange={(blackOutBsn) => updateDraft({ blackOutBsn })}
          />
          <BlurChoice
            id="flow-blur-portrait"
            label={t(`${key}.blurPortrait`)}
            hint={t(`${key}.blurPortraitHint`)}
            checked={draft.blackOutPortrait}
            onChange={(blackOutPortrait) => updateDraft({ blackOutPortrait })}
          />
          <output className="border-line bg-surface-2 rounded-yivi border px-3 py-2 text-[13px] leading-[19px]">
            {photoShowsText(draft, t)}
          </output>
        </fieldset>
      )}
    </div>
  );
}

function SendingEditor({
  draft,
  updateDraft,
  settings,
}: Readonly<StepProps>): React.JSX.Element {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.how" as const;
  const orgTtl = settings?.sessionTtlSeconds;
  return (
    <label className={FIELD_LABEL}>
      {t(`${key}.lifetime`)}
      <Select
        value={String(draft.sessionTtlSeconds)}
        onChange={(event) =>
          updateDraft({ sessionTtlSeconds: Number(event.target.value) })
        }
      >
        <option value={FOLLOW_ORG}>
          {orgTtl === undefined
            ? t("identityProofingFlows.editor.orgDefault")
            : t(`${key}.lifetimeDefault`, { minutes: ttlMinutes(orgTtl) })}
        </option>
        {SESSION_TTL_OPTIONS_SECONDS.map((seconds) => (
          <option key={seconds} value={seconds}>
            {t("identityProofingFlows.editor.steps.minutes", {
              count: ttlMinutes(seconds),
            })}
          </option>
        ))}
      </Select>
      <span className={`${SMALL_HINT} font-normal`}>
        {t(`${key}.lifetimeHint`)}
      </span>
    </label>
  );
}
