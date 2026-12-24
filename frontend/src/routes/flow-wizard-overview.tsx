import { useTranslation } from "react-i18next";
import type { TFunction } from "i18next";
import * as React from "react";
import { DOCUMENT_KINDS, draftReason } from "../lib/identity-proofing";
import type { ProofingFlowDraft } from "../lib/identity-proofing";
import {
  NEEDS,
  flowAddons,
  untouchedSettings,
  explainedNeeds,
  flowDelivery,
  needReasonKey,
  yiviCannotGive,
  yiviCheckNotes,
  yiviDifferences,
  yiviSkipsFaceCheck,
} from "../lib/flow-wizard";
import type { Need, ResolvedFlow, WizardState } from "../lib/flow-wizard";
import {
  countriesText,
  lifetimeText,
  photoShowsText,
  privacyLines,
  thresholdWords,
  worksInText,
} from "./flow-wizard-journey";
import type { JourneyView } from "./flow-wizard-journey";
import {
  InfoTip,
  LIST,
  OVERLINE,
  PILL,
  ReviewSection,
  SMALL_HINT,
} from "./flow-wizard-parts";
import { Icon } from "../ui";
import type { StepProps } from "./flow-wizard-steps";

const JOURNEY_LABEL_WIDTH = 128;
const JOURNEY_COLUMN_MIN = 190;
const JOURNEY_GAP = 8;
const LOCK_SIZE = 13;

// The flow as a table: a column per step, a row for the person, the outside
// service and the business wallet, and what reaches the organisation below.
export function JourneyTable({
  journey,
  keep,
  alwaysReview,
}: Readonly<{
  journey: readonly JourneyView[];
  keep: string;
  alwaysReview: boolean;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.journey" as const;
  const columns = `${JOURNEY_LABEL_WIDTH}px repeat(${journey.length}, minmax(${JOURNEY_COLUMN_MIN}px, 1fr))`;
  const minWidth = `${JOURNEY_LABEL_WIDTH + journey.length * (JOURNEY_COLUMN_MIN + JOURNEY_GAP)}px`;
  const outputs = ["reviews", "api", "webhook"] as const;

  return (
    <>
      <div className="flex flex-col gap-3 px-4 py-3.5 sm:hidden">
        {journey.map((step) => (
          <div
            key={step.n}
            className="border-line flex flex-col gap-2 rounded-lg border p-3 text-[12.5px] leading-[18px]"
          >
            <div className="border-ink bg-surface flex flex-col gap-1 rounded-lg border-[1.5px] px-3 py-2.5">
              <span className="flex items-center gap-1.5">
                <span
                  aria-hidden="true"
                  className="bg-ink text-surface inline-flex h-5 w-5 flex-none items-center justify-center rounded-full text-[11px] font-bold"
                >
                  {step.n}
                </span>
                <span className="text-ink-soft text-[11.5px] font-semibold">
                  {step.actor}
                </span>
              </span>
              <span className="text-[13px] font-semibold">{step.action}</span>
              {step.why && <span className="text-ink-soft">{step.why}</span>}
            </div>
            {step.service ? (
              <div className="border-highlight-border bg-highlight text-link flex flex-col gap-1 rounded-lg border px-3 py-2.5">
                <span className="flex items-center gap-1.5 text-[13px] font-bold">
                  ↓ {step.service.name}
                  {step.service.info && (
                    <InfoTip
                      label={t("identityProofingFlows.wizard.info", {
                        item: step.service.name,
                      })}
                    >
                      {step.service.info}
                    </InfoTip>
                  )}
                </span>
                {step.service.only && (
                  <span className="text-[11.5px] font-semibold">
                    {step.service.only}
                  </span>
                )}
                <span>
                  <span className="font-semibold">{t(`${key}.gets`)}</span>{" "}
                  {step.service.gets}
                </span>
                <span>
                  <span className="font-semibold">{t(`${key}.returns`)}</span>{" "}
                  {step.service.returns}
                </span>
                {step.service.keeps && (
                  <span>
                    <span className="font-semibold">{t(`${key}.keeps`)}</span>{" "}
                    {step.service.keeps}
                  </span>
                )}
              </div>
            ) : (
              <div className="border-line-strong text-muted flex items-center rounded-lg border border-dashed px-3 py-2.5">
                ↓ {t(`${key}.noService`)}
              </div>
            )}
            <div className="border-line-strong bg-surface-3 flex flex-col gap-1 rounded-lg border px-3 py-2.5">
              <span className="text-[13px] font-bold">
                ↓ {t(`${key}.serverName`)}
              </span>
              {step.serverApps &&
                (["idem", "yivi"] as const).map((app) => (
                  <span key={app}>
                    <span className="font-semibold">
                      {t(`${RECEIVE_KEY}.apps.${app}`)}
                    </span>{" "}
                    {step.serverApps?.[app]}
                  </span>
                ))}
              {step.server && <span>{step.server}</span>}
            </div>
          </div>
        ))}
      </div>
      <div className="hidden overflow-x-auto px-4 py-3.5 sm:block">
        <div
          className="grid gap-2 text-[12.5px] leading-[18px]"
          style={{ gridTemplateColumns: columns, minWidth }}
        >
          <span className={`${OVERLINE} self-center`}>
            {t(`${key}.rows.person`)}
          </span>
          {journey.map((step) => (
            <div
              key={`person-${step.n}`}
              className="border-ink bg-surface flex flex-col gap-1 rounded-lg border-[1.5px] px-3 py-2.5"
            >
              <span className="flex items-center gap-1.5">
                <span
                  aria-hidden="true"
                  className="bg-ink text-surface inline-flex h-5 w-5 flex-none items-center justify-center rounded-full text-[11px] font-bold"
                >
                  {step.n}
                </span>
                <span className="text-ink-soft text-[11.5px] font-semibold">
                  {step.actor}
                </span>
              </span>
              <span className="text-[13px] font-semibold">{step.action}</span>
              {step.why && <span className="text-ink-soft">{step.why}</span>}
            </div>
          ))}
          <span className={`${OVERLINE} self-center`}>
            {t(`${key}.rows.service`)}
          </span>
          {journey.map((step) =>
            step.service ? (
              <div
                key={`service-${step.n}`}
                className="border-highlight-border bg-highlight text-link flex flex-col gap-1 rounded-lg border px-3 py-2.5"
              >
                <span className="flex items-center gap-1.5 text-[13px] font-bold">
                  ↓ {step.service.name}
                  {step.service.info && (
                    <InfoTip
                      label={t("identityProofingFlows.wizard.info", {
                        item: step.service.name,
                      })}
                    >
                      {step.service.info}
                    </InfoTip>
                  )}
                </span>
                {step.service.only && (
                  <span className="text-[11.5px] font-semibold">
                    {step.service.only}
                  </span>
                )}
                <span>
                  <span className="font-semibold">{t(`${key}.gets`)}</span>{" "}
                  {step.service.gets}
                </span>
                <span>
                  <span className="font-semibold">{t(`${key}.returns`)}</span>{" "}
                  {step.service.returns}
                </span>
                {step.service.keeps && (
                  <span>
                    <span className="font-semibold">{t(`${key}.keeps`)}</span>{" "}
                    {step.service.keeps}
                  </span>
                )}
              </div>
            ) : (
              <div
                key={`service-${step.n}`}
                className="border-line-strong text-muted flex items-center rounded-lg border border-dashed px-3 py-2.5"
              >
                ↓ {t(`${key}.noService`)}
              </div>
            ),
          )}
          <span className={`${OVERLINE} self-center`}>
            {t(`${key}.rows.server`)}
          </span>
          {journey.map((step) => (
            <div
              key={`server-${step.n}`}
              className="border-line-strong bg-surface-3 flex flex-col gap-1 rounded-lg border px-3 py-2.5"
            >
              <span className="text-[13px] font-bold">
                ↓ {t(`${key}.serverName`)}
              </span>
              {step.serverApps &&
                (["idem", "yivi"] as const).map((app) => (
                  <span key={app}>
                    <span className="font-semibold">
                      {t(`${RECEIVE_KEY}.apps.${app}`)}
                    </span>{" "}
                    {step.serverApps?.[app]}
                  </span>
                ))}
              {step.server && <span>{step.server}</span>}
            </div>
          ))}
        </div>
      </div>
      <div className="border-ink mx-4 mb-4 flex flex-col gap-2 rounded-lg border-[1.5px] px-3.5 py-3">
        <span className="font-bold">↓ {t(`${key}.you`)}</span>
        <div className="grid grid-cols-[repeat(auto-fit,minmax(min(180px,100%),1fr))] gap-2.5 text-[12.5px] leading-[18px]">
          {outputs.map((output) => (
            <span key={output} className="flex flex-col gap-0.5">
              <span className="flex items-center gap-1.5 font-semibold">
                {t(`${key}.outputs.${output}.title`)}
                {output === "webhook" && (
                  <InfoTip
                    label={t("identityProofingFlows.wizard.info", {
                      item: t(`${key}.outputs.webhook.title`),
                    })}
                  >
                    {t(`${key}.outputs.webhook.info`)}
                  </InfoTip>
                )}
              </span>
              <span className="text-ink-soft">
                {output === "reviews" && alwaysReview
                  ? t(`${key}.outputs.reviews.textReview`)
                  : t(`${key}.outputs.${output}.text`)}
              </span>
            </span>
          ))}
        </div>
        <span className={SMALL_HINT}>{t(`${key}.youNote`, { keep })}</span>
      </div>
    </>
  );
}

// The detail of one item the organisation receives.
function receiveDetail(
  need: Need,
  resolved: ResolvedFlow,
  draft: ProofingFlowDraft,
  t: TFunction,
): string {
  const key = "identityProofingFlows.wizard.review.receive.details" as const;
  if (need === "details" && resolved.needs.has("age")) {
    return t(`${key}.detailsNoBirthDate`);
  }
  if (need === "chipChecks" && draft.chipAuthentication) {
    return t(`${key}.chipChecksCopy`);
  }
  if (need === "docImages") {
    return [t(`${key}.docImages`), photoShowsText(draft, t)].join(" ");
  }
  return t(`${key}.${need}`);
}

const RECEIVE_KEY = "identityProofingFlows.wizard.review.receive" as const;

// The Yivi app's text for need; empty when it gives what the Idem app does.
function yiviDetail(
  need: Need,
  resolved: ResolvedFlow,
  draft: ProofingFlowDraft,
  t: TFunction,
): string {
  const text = {
    personalData: "personalData",
    faceCheck: resolved.personalData ? "holder" : "holderDocument",
    registeredAddress: "address",
    noSelfie: "noSelfie",
    notShared: "notShared",
    bsnBrp: "bsnBrp",
    appPhoto: "appPhoto",
    issuerChecks: "issuerChecks",
  } as const;
  const differences: string[] = yiviDifferences(
    need,
    resolved,
    draft.keepFacePhotos,
  ).map((difference) => t(`${RECEIVE_KEY}.yivi.${text[difference]}`));
  // A flow that also accepts documents gives a document's details as well.
  if (
    need === "details" &&
    differences.length > 0 &&
    resolved.idemBlock !== "personalData"
  ) {
    differences.unshift(receiveDetail(need, resolved, draft, t));
  }
  return differences.join(" ");
}

// PerApp says idem and yivi each for its app where both run and they differ,
// and only the text of the app that runs otherwise.
function PerApp({
  idem,
  yivi,
  resolved,
}: Readonly<{
  idem: string;
  yivi: string;
  resolved: ResolvedFlow;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const text = "text-ink-soft text-[13px] leading-[19px]";
  if (yivi === "") return <span className={text}>{idem}</span>;
  if (!resolved.idem) return <span className={text}>{yivi}</span>;
  return (
    <>
      <span className={text}>
        <span className="font-semibold">{t(`${RECEIVE_KEY}.apps.idem`)}</span>{" "}
        {idem}
      </span>
      <span className={text}>
        <span className="font-semibold">{t(`${RECEIVE_KEY}.apps.yivi`)}</span>{" "}
        {yivi}
      </span>
    </>
  );
}

function notReceived(resolved: ResolvedFlow, t: TFunction): string[] {
  const key = "identityProofingFlows.wizard.review.receive" as const;
  const { needs } = resolved;
  const items: string[] = [];
  if (!needs.has("details") && !needs.has("age")) {
    items.push(t(`${key}.nothing`));
  } else if (!needs.has("details")) {
    items.push(t(`${key}.onlyAge`));
  }
  // idemBlock "personalData": no document, so no selfie or chip to keep.
  const document = resolved.idemBlock !== "personalData";
  if (resolved.face && document && !needs.has("selfie")) {
    items.push(t(`${key}.selfie`));
  }
  if (resolved.photo && !needs.has("docImages")) items.push(t(`${key}.photos`));
  if (resolved.chip && document && !needs.has("chipPhoto")) {
    items.push(t(`${key}.chipPhoto`));
  }
  return items;
}

// Each item the organisation receives, with its detail, and what it does not.
function ReceiveRows({
  state,
  resolved,
  draft,
}: Readonly<{
  state: WizardState;
  resolved: ResolvedFlow;
  draft: ProofingFlowDraft;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.review.receive" as const;
  const level = state.choices.level;
  const outcome = [
    t(draft.alwaysReview ? `${key}.outcomeReview` : `${key}.outcomeDetail`),
    level === ""
      ? ""
      : t(`${key}.levelMust`, {
          level: t(`identityProofingFlows.wizard.level.items.${level}.title`),
        }),
  ]
    .filter(Boolean)
    .join(" ");
  const missing = notReceived(resolved, t);
  return (
    <>
      <div className="border-line flex flex-col gap-0.5 border-t px-4 py-3">
        <span className="font-semibold">{t(`${key}.outcome`)}</span>
        <span className="text-ink-soft text-[13px] leading-[19px]">
          {outcome}
        </span>
      </div>
      {NEEDS.filter((need) => resolved.needs.has(need)).map((need) => (
        <div
          key={need}
          className="border-line flex flex-col gap-0.5 border-t px-4 py-3"
        >
          <span className="font-semibold">
            {t(`identityProofingFlows.wizard.needs.items.${need}.title`)}
          </span>
          <PerApp
            idem={receiveDetail(need, resolved, draft, t)}
            yivi={yiviDetail(need, resolved, draft, t)}
            resolved={resolved}
          />
        </div>
      ))}
      {missing.length > 0 && (
        <div className="border-line bg-surface-2 rounded-b-yivi flex flex-col gap-1 border-t px-4 py-3">
          <span className={`${OVERLINE} text-[12px]`}>
            {t(`${key}.notReceived`)}
          </span>
          <ul className="text-ink-soft flex list-disc flex-col gap-0.5 pl-[18px] text-[13px] leading-[19px]">
            {missing.map((item) => (
              <li key={item}>{item}</li>
            ))}
          </ul>
        </div>
      )}
    </>
  );
}

// What each app that runs cannot give of this flow, in red.
function AppLimits({
  state,
  resolved,
  draft,
}: Readonly<{
  state: WizardState;
  resolved: ResolvedFlow;
  draft: ProofingFlowDraft;
}>): React.JSX.Element | null {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.review.apps" as const;
  const items = yiviCannotGive(resolved, draft.keepFacePhotos)
    .map((need) => t(`identityProofingFlows.wizard.needs.items.${need}.title`))
    .join(", ");
  const lines: string[] = [];
  if (yiviSkipsFaceCheck(state, resolved))
    lines.push(t(`${key}.yiviNoFaceCheck`));
  if (items) lines.push(t(`${key}.yiviCannot`, { items }));
  if (resolved.idem && resolved.personalData)
    lines.push(t(`${key}.idemCannot`));
  if (lines.length === 0) return null;
  return (
    <ul className="text-error flex flex-col gap-0.5 px-4 pb-3 text-[13px] leading-[19px]">
      {lines.map((line) => (
        <li key={line}>{line}</li>
      ))}
    </ul>
  );
}

// The checks that run, each marked when the strength requires it.
function StrengthChecks({
  state,
  resolved,
  draft,
}: Readonly<{
  state: WizardState;
  resolved: ResolvedFlow;
  draft: ProofingFlowDraft;
}>): React.JSX.Element {
  const { t, i18n } = useTranslation();
  const key = "identityProofingFlows.wizard.review.strength" as const;
  const level = state.choices.level;
  const substantial = level === "substantial";
  // idemBlock "personalData": no document, so no chip, expiry or face check.
  const document = resolved.idemBlock !== "personalData";
  const rows: { text: string; locked: boolean }[] = [
    ...(resolved.chip && document
      ? [{ text: t(`${key}.passiveAuth`), locked: level !== "" }]
      : []),
    ...(document ? [{ text: t(`${key}.expired`), locked: false }] : []),
    ...(draft.chipAuthentication && document
      ? [{ text: t(`${key}.chipAuth`), locked: substantial }]
      : []),
    ...(resolved.face && document
      ? [
          {
            text: t(`${key}.faceMatch`, {
              threshold: thresholdWords(draft, i18n.language, t),
            }),
            locked: substantial,
          },
        ]
      : []),
    ...(resolved.face && draft.liveness
      ? [{ text: t(`${key}.liveness`), locked: substantial }]
      : []),
  ];
  const yivi = yiviCheckNotes(resolved, substantial)
    .map((note) => t(`${RECEIVE_KEY}.yivi.${note}`))
    .join(" ");
  return (
    <>
      <ul className={LIST}>
        {rows.map((row) => (
          <li key={row.text}>
            {row.text}{" "}
            {row.locked && (
              <span className={`${PILL} inline-flex items-center gap-1`}>
                <Icon name="lock" size={LOCK_SIZE} />
                {t(`${key}.required`)}
              </span>
            )}
          </li>
        ))}
      </ul>
      {yivi && (
        <div className="flex flex-col gap-0.5">
          <PerApp
            idem={t(`${RECEIVE_KEY}.idem.checks`)}
            yivi={yivi}
            resolved={resolved}
          />
        </div>
      )}
    </>
  );
}

// The review: what the flow does, each part with the button that changes it.
// The same page when creating and when editing.
export function Review(
  props: Readonly<
    StepProps & {
      journey: readonly JourneyView[];
      keep: string;
    }
  >,
): React.JSX.Element {
  const { state, resolved, draft, settings, journey, keep, goTo } = props;
  const { t, i18n } = useTranslation();
  const key = "identityProofingFlows.wizard.review" as const;
  const level = state.choices.level === "" ? "none" : state.choices.level;
  const stepReviewsOn = flowAddons(state, resolved).filter(
    ({ addon, on }) => on && addon !== "review" && addon.startsWith("review"),
  );
  const documents = [
    ...DOCUMENT_KINDS.filter((kind) => draft.documentKinds.has(kind)).map(
      (kind) => t(`identityProofingFlows.editor.documents.${kind}`),
    ),
    ...(resolved.personalData
      ? [t("identityProofingFlows.wizard.documents.personalData")]
      : []),
  ];
  const delivery = flowDelivery(resolved);
  let deliveryText: string = t(`${key}.sending.any`);
  if (delivery === "api") deliveryText = t(`${key}.sending.api`);
  else if (delivery === "page") {
    deliveryText = t(
      resolved.photo ? `${key}.sending.pagePhoto` : `${key}.sending.pageStep`,
    );
  }
  const explained = explainedNeeds(resolved);
  // Nothing an empty flow holds is a default: its maker picked it.
  const defaultDocuments =
    state.template !== "empty" && untouchedSettings(draft).has("documents");
  const untouched = untouchedSettings(draft);
  const shownLocale =
    props.locales.find((locale) => locale === i18n.language) ??
    props.locales[0];

  return (
    <>
      <section className="flex flex-col gap-3">
        <h2 className="text-[13px] font-bold tracking-wide">
          {t(`${key}.bands.required`)}
        </h2>
        <ReviewSection
          title={t(`${key}.strength.title`)}
          onChange={() => goTo("start", "flow-level")}
        >
          <div className="flex flex-col gap-1.5 px-4 py-3">
            <span className="font-semibold">
              {t(`identityProofingFlows.wizard.level.names.${level}`)}
            </span>
            {level === "none" ? (
              <span className="text-ink-soft text-[13px]">
                {t(`${key}.strength.noneRequired`)}
              </span>
            ) : (
              <StrengthChecks state={state} resolved={resolved} draft={draft} />
            )}
          </div>
        </ReviewSection>
      </section>

      <section className="flex flex-col gap-3">
        <h2 className="text-[13px] font-bold tracking-wide">
          {t(`${key}.bands.choices`)}
        </h2>
        <ReviewSection
          title={t(`${key}.receive.title`)}
          hint={t(`${key}.receive.hint`)}
          strong
          onChange={() => goTo("needs")}
        >
          <ReceiveRows state={state} resolved={resolved} draft={draft} />
        </ReviewSection>

        <ReviewSection
          title={t(`${key}.apps.title`)}
          onChange={() => goTo("how")}
        >
          <p className="px-4 py-3 text-[14px] font-semibold">
            {worksInText(state, resolved, t)}
          </p>
          <AppLimits state={state} resolved={resolved} draft={draft} />
        </ReviewSection>

        <ReviewSection
          title={t(`${key}.person.title`)}
          onChange={() => goTo("how")}
        >
          <div className="flex flex-col gap-1 px-4 pt-3">
            <p className="text-ink-soft text-[13px] leading-[19px]">
              {t("identityProofingFlows.wizard.journey.hint")}
            </p>
          </div>
          <JourneyTable
            journey={journey}
            keep={keep}
            alwaysReview={draft.alwaysReview}
          />
        </ReviewSection>

        <ReviewSection
          title={t(`${key}.decides.title`)}
          onChange={() => goTo("needs")}
        >
          <div className="flex flex-col gap-1 px-4 py-3">
            <span className="font-semibold">
              {t(
                draft.alwaysReview
                  ? `${key}.decides.colleague`
                  : `${key}.decides.auto`,
              )}
            </span>
            {stepReviewsOn.length > 0 && (
              <span className="text-ink-soft text-[13px] leading-[19px]">
                {t(`${key}.decides.alsoApproved`, {
                  items: stepReviewsOn
                    .map(({ addon }) =>
                      t(
                        `${key}.decides.items.${addon as "reviewAddress" | "reviewDiploma" | "reviewEmployment"}`,
                      ),
                    )
                    .join(", "),
                })}
              </span>
            )}
          </div>
        </ReviewSection>

        <ReviewSection
          title={t(`${key}.explain.title`)}
          onChange={() => goTo("explain")}
        >
          <div className="px-4 py-3">
            {explained.length === 0 ? (
              <span className="text-ink-soft text-[13px]">
                {t(`${key}.explain.none`)}
              </span>
            ) : (
              <ul className={LIST}>
                {explained.map((need) => {
                  const reason =
                    shownLocale === undefined
                      ? ""
                      : draftReason(
                          draft,
                          needReasonKey(need) ?? need,
                          shownLocale,
                        );
                  return (
                    <li key={need}>
                      <span className="font-semibold">
                        {t(
                          `identityProofingFlows.wizard.needs.items.${need}.title`,
                        )}
                        :
                      </span>{" "}
                      <span
                        className={`italic ${reason ? "" : "text-ink-soft"}`}
                      >
                        {reason
                          ? `“${reason}”`
                          : t("identityProofingFlows.wizard.explain.noReason")}
                      </span>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>
        </ReviewSection>
      </section>

      <section className="flex flex-col gap-3">
        <h2 className="text-[13px] font-bold tracking-wide">
          {t(`${key}.bands.settings`)}
        </h2>
        <ReviewSection
          tag={defaultDocuments ? t(`${key}.default`) : undefined}
          title={t(`${key}.documents.title`)}
          onChange={() => goTo("how")}
        >
          <div className="px-4 py-3">
            <p className="text-[13.5px] leading-5">
              {documents.length > 0
                ? documents.join(", ")
                : t(`${key}.documents.none`)}
            </p>
            <p className="text-ink-soft mt-1 text-[13px]">
              {t(`${key}.documents.issuedBy`, {
                countries: countriesText(draft, i18n.language, t),
              })}
            </p>
          </div>
        </ReviewSection>

        <ReviewSection
          tag={untouched.has("privacy") ? t(`${key}.default`) : undefined}
          title={t(`${key}.privacy.title`)}
          onChange={() => goTo("explain", "flow-privacy")}
        >
          <div className="px-4 py-3">
            <ul className={LIST}>
              {privacyLines(resolved, draft, keep, t).map((line) => (
                <li key={line}>{line}</li>
              ))}
            </ul>
          </div>
        </ReviewSection>

        <ReviewSection
          tag={untouched.has("sending") ? t(`${key}.default`) : undefined}
          title={t(`${key}.sending.title`)}
          onChange={() => goTo("explain", "flow-privacy")}
        >
          <div className="px-4 py-3">
            <p className="text-[13.5px] leading-5">{deliveryText}</p>
            <p className="text-ink-soft mt-1 text-[13px]">
              {lifetimeText(draft, settings, t)}
            </p>
          </div>
        </ReviewSection>
      </section>
    </>
  );
}

// The aside beside every step but the review: the flow as it stands.
export function FlowSummary({
  state,
  resolved,
  journey,
  keep,
  problems,
}: Readonly<{
  state: WizardState;
  resolved: ResolvedFlow;
  journey: readonly JourneyView[];
  keep: string;
  // What blocks creating the flow, each with what opens it.
  problems: readonly { text: string; fix: () => void }[];
}>): React.JSX.Element {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.summary" as const;
  const level = state.choices.level === "" ? "none" : state.choices.level;

  return (
    <aside
      aria-label={t(`${key}.title`)}
      className="bg-surface border-line rounded-card flex max-w-[380px] min-w-0 flex-[1_1_300px] flex-col gap-4.5 border p-5 @[884px]:sticky @[884px]:top-28 @[884px]:max-h-[calc(100vh-8rem)] @[884px]:self-start @[884px]:overflow-y-auto"
    >
      <div className="flex flex-col gap-0.5">
        <h2 className="font-display text-[16px] font-bold">
          {t(`${key}.title`)}
        </h2>
        <span className={SMALL_HINT}>{t(`${key}.hint`)}</span>
      </div>
      <div className="flex flex-col gap-2">
        <h3 className={`${OVERLINE} text-[12px]`}>{t(`${key}.journey`)}</h3>
        {journey.map((step) => (
          <div
            key={step.n}
            className="border-ink flex flex-col gap-1 border-l-2 pl-2.5"
          >
            <span className="text-[13px] font-semibold">
              {step.n}. {step.short}
            </span>
            <span className="flex flex-wrap items-center gap-1 text-[11.5px]">
              <span className="text-ink-soft">{step.actor}</span>
              {step.service && (
                <>
                  <span aria-hidden="true" className="text-muted">
                    →
                  </span>
                  <span className="bg-highlight text-link rounded-full px-1.5 font-semibold">
                    {step.service.name}
                    {step.service.only && ` · ${step.service.only}`}
                  </span>
                </>
              )}
              <span aria-hidden="true" className="text-muted">
                →
              </span>
              <span className="bg-surface-3 rounded-full px-1.5 font-semibold">
                {t(`${key}.server`)}
              </span>
            </span>
          </div>
        ))}
        <div className="border-ink flex flex-col gap-0.5 rounded-lg border-[1.5px] px-2.5 py-2 text-[12.5px]">
          <span className="font-bold">→ {t(`${key}.you`)}</span>
          <span className="text-ink-soft">{t(`${key}.youNote`, { keep })}</span>
        </div>
      </div>
      <div className="flex flex-col gap-1.5">
        <h3 className={`${OVERLINE} text-[12px]`}>{t(`${key}.receive`)}</h3>
        <ul className={LIST}>
          <li>{t(`${key}.outcome`)}</li>
          {NEEDS.filter((need) => resolved.needs.has(need)).map((need) => (
            <li key={need}>
              {t(`identityProofingFlows.wizard.needs.items.${need}.title`)}
            </li>
          ))}
        </ul>
      </div>
      <div className="flex flex-col gap-1.5">
        <h3 className={`${OVERLINE} text-[12px]`}>{t(`${key}.worksIn`)}</h3>
        <span className="text-[13.5px] leading-5">
          {worksInText(state, resolved, t)}
        </span>
      </div>
      <div className="border-line flex flex-col gap-1 border-t pt-3.5">
        <h3 className={`${OVERLINE} text-[12px]`}>{t(`${key}.strength`)}</h3>
        <span className="text-[13.5px] font-semibold">
          {t(`identityProofingFlows.wizard.level.names.${level}`)}
        </span>
      </div>
      {problems.length > 0 && (
        <div className="bg-error-bg text-error flex flex-col gap-1 rounded-lg px-3 py-2.5 text-[13px] leading-[19px]">
          <span className="font-semibold">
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
      )}
    </aside>
  );
}
