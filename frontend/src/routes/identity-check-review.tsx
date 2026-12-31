import { useState } from "react";
import { useTranslation } from "react-i18next";
import * as React from "react";
import { useMeQuery } from "../api/auth.queries";
import { useOrganizationQuery } from "../api/organization.queries";
import {
  useDecideReviewFor,
  useReviewResultQuery,
} from "../api/identity-proofing.queries";
import type {
  ProofingRequest,
  ProofingResult,
  ReviewTarget,
} from "../api/identity-proofing";
import { usePercentFormatter } from "../lib/format-percent";
import { useWhenFormatter } from "../lib/format-when";
import {
  ageOverFact,
  asksNationality,
  dutchNationalityLabel,
  registeredFacts,
  assuranceLevelLabel,
  zoneFieldName,
  proofingErrorMessage,
  proofingMethodLabel,
  requestSubject,
  REVIEW_REASON_MAX_CHARS,
} from "../lib/identity-proofing";
import { issuingCountryName } from "../lib/issuing-countries";
import { blockingError } from "../lib/query-state";
import { toast } from "../lib/toast";
import {
  automaticChecks,
  checkDecisionInput,
  checkDecisionProblems,
  checkReviewReasons,
  checkReviewText,
  DEFAULT_REJECT_REASON,
  evidenceDocumentLabel,
  nextPart,
  ownReview,
  REJECT_REASONS,
  reviewPath,
} from "../lib/proofing-reviews";
import type {
  AutomaticCheck,
  CheckDecisionDraft,
  OwnReview,
  RejectReasonKey,
} from "../lib/proofing-reviews";
import { Button, Select, StatusText, TopBar } from "../ui";
import { FindingsSection, PhotosSection } from "./document-evidence";
import {
  BackToReviews,
  WhyItWaits,
  ClosedNote,
  ReviewProgress,
  SessionDecisions,
  REVIEW_ERROR,
  REVIEW_FIELD_LABEL,
  REVIEW_HINT,
  REVIEW_TEXTAREA,
  ReviewFacts,
  ReviewSection,
} from "./proofing-review-parts";
import { useAfterDecision } from "../lib/use-after-decision";

// The colour of an automatic check's outcome.
const OUTCOME_TONES = {
  passed: "green",
  doubtful: "amber",
  failed: "red",
  notPerformed: "default",
} as const;
// The submit button's label per decision, before one is picked too.
const SUBMIT_KEYS = {
  approve: "approveSubmit",
  reject: "rejectSubmit",
} as const;

// An identity check that waits for a person: why, what the engine checked by
// itself, what the chip holds, and the decision.
export function IdentityCheckReview({
  target,
  request,
}: Readonly<{
  target: ReviewTarget;
  request: ProofingRequest;
}>): React.JSX.Element {
  const { t, i18n } = useTranslation();
  const formatWhen = useWhenFormatter();
  const me = useMeQuery();
  const waiting = request.status === "needs_review";
  // A check the reader sent or that is about them is another reviewer's.
  const own = ownReview(request, me.data);
  // Once decided, the result and photos are an admin's: the review is over.
  const isAdmin =
    useOrganizationQuery(target.kind === "org" ? target.slug : "").data
      ?.role === "admin";
  const readable =
    request.purgedAt === undefined &&
    (waiting ||
      (isAdmin &&
        (request.status === "approved" || request.status === "rejected")));
  const result = useReviewResultQuery(target, request.id, readable);
  const reasons = checkReviewReasons(request);
  const why = reasons.map((reason) =>
    reason.code === "flow_always_review"
      ? t("identityProofing.reviews.check.why.alwaysReview")
      : checkReviewText(reason, i18n.language, t),
  );
  const subject = requestSubject(request);
  const subtitle = [
    subject.name,
    `${request.flowName}${
      request.flowVersion === undefined
        ? ""
        : `, ${t("identityProofingFlows.versionShort", { version: request.flowVersion })}`
    }`,
    proofingMethodLabel(request.method, t),
    formatWhen(request.createdAt),
  ]
    .filter((part) => part !== "" && part !== "—")
    .join(" · ");

  return (
    <>
      <TopBar
        title={t("identityProofing.reviews.check.title")}
        subtitle={subtitle}
      />
      <div className="flex flex-wrap items-start gap-6 p-4 sm:p-8">
        <ReviewProgress request={request} className="basis-full" />
        <div className="flex min-w-0 flex-[1_1_34rem] flex-col gap-6">
          {waiting && (
            <WhyItWaits
              reasons={
                why.length > 0
                  ? why
                  : [t("identityProofing.reviews.check.why.body")]
              }
            />
          )}
          {/* Neither approved nor rejected: no decision to list below. */}
          {!waiting &&
            request.status !== "approved" &&
            request.status !== "rejected" && <ClosedNote request={request} />}
          <AutomaticChecks result={result} />
          <SessionDecisions
            request={request}
            except={waiting ? "identity" : undefined}
          />
          <ChipData request={request} result={result} />
          {waiting && result.data && (
            <FindingsSection
              reasons={reasons}
              result={result.data}
              expectedSubject={request.expectedSubject}
            />
          )}
          {result.data && <PhotosSection result={result.data} />}
        </div>
        {waiting &&
          (own ? (
            <OwnReviewNote target={target} own={own} />
          ) : (
            <CheckDecision
              target={target}
              request={request}
              name={subject.name}
            />
          ))}
      </div>
    </>
  );
}

type Result = ReturnType<typeof useReviewResultQuery>;

// The rows of a section that reads the result, or why they are not there.
function ResultState({
  result,
}: Readonly<{ result: Result }>): React.JSX.Element | null {
  const { t } = useTranslation();
  if (result.isPending && result.fetchStatus === "idle") return null;
  if (result.isPending) {
    return <p className={REVIEW_HINT}>{t("common.loading")}</p>;
  }
  const error = blockingError(result);
  if (error !== null) {
    return (
      <p role="alert" className={REVIEW_ERROR}>
        {proofingErrorMessage(error, t)}
      </p>
    );
  }
  return null;
}

function AutomaticChecks({
  result,
}: Readonly<{ result: Result }>): React.JSX.Element {
  const { t } = useTranslation();
  const checks = automaticChecks(result.data?.evidence.at(0));
  const diffs = result.data?.zoneDiffs;
  return (
    <ReviewSection
      id="review-auto"
      title={t("identityProofing.reviews.check.auto.title")}
    >
      <ResultState result={result} />
      {result.data &&
        (checks.length === 0 ? (
          <p className={REVIEW_HINT}>
            {t("identityProofing.reviews.check.auto.none")}
          </p>
        ) : (
          <ul className="divide-line border-line divide-y border-t">
            {checks.map((check) => (
              <li
                key={check.key}
                className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 py-2.5 text-[13.5px]"
              >
                <span>
                  {t(`identityProofing.reviews.check.auto.${check.key}`)}
                </span>
                <CheckOutcome check={check} />
                {result.data && check.key === "documentFields" && (
                  <FieldReadings
                    fields={documentCheckOf(result.data)?.fieldsInvalid}
                    diffs={diffs}
                  />
                )}
                {result.data && check.key === "documentZones" && (
                  <FieldReadings
                    fields={documentCheckOf(result.data)?.zonesMismatch}
                    diffs={diffs}
                  />
                )}
              </li>
            ))}
          </ul>
        ))}
    </ReviewSection>
  );
}

function documentCheckOf(
  result: ProofingResult,
): ProofingResult["evidence"][number]["documentCheck"] {
  return result.evidence.at(0)?.documentCheck;
}

// The fields a document check failed on, each with what the MRZ and the
// printed text read when the result carries it.
function FieldReadings({
  fields = [],
  diffs = [],
}: Readonly<{
  fields?: string[];
  diffs?: ProofingResult["zoneDiffs"];
}>): React.JSX.Element | null {
  const { t } = useTranslation();
  if (fields.length === 0) return null;
  return (
    <ul className={`${REVIEW_HINT} basis-full`}>
      {fields.map((field) => {
        const diff = diffs.find((d) => d.field === field);
        return (
          <li key={field} className="first-letter:uppercase">
            {zoneFieldName(field, t)}
            {diff &&
              `: ${t("identityProofing.sessions.identity.zoneValues", {
                mrz: diff.mrz || "—",
                printed: diff.printed || "—",
              })}`}
          </li>
        );
      })}
    </ul>
  );
}

function CheckOutcome({
  check,
}: Readonly<{ check: AutomaticCheck }>): React.JSX.Element {
  const { t } = useTranslation();
  const formatPercent = usePercentFormatter();
  if (check.score !== undefined) {
    return <span className="font-semibold">{formatPercent(check.score)}</span>;
  }
  const outcome = check.outcome ?? "notPerformed";
  return (
    <StatusText tone={OUTCOME_TONES[outcome]}>
      {t(`identityProofing.reviews.check.auto.${outcome}`)}
    </StatusText>
  );
}

function ChipData({
  request,
  result,
}: Readonly<{
  request: ProofingRequest;
  result: Result;
}>): React.JSX.Element {
  const { t, i18n } = useTranslation();
  const { identity } = result.data ?? {};
  const evidence = result.data?.evidence.at(0);
  const none = "—";
  const document = evidenceDocumentLabel(evidence, i18n.language, t) ?? none;
  const ageOver = ageOverFact(identity, t);
  const level = request.eidasLevel
    ? t("identityProofing.reviews.check.data.levelOnceApproved", {
        level: assuranceLevelLabel(request.eidasLevel, t),
      })
    : none;

  return (
    <ReviewSection
      id="review-data"
      title={t("identityProofing.reviews.check.data.title")}
      hint={t("identityProofing.sessions.identity.audited")}
    >
      <ResultState result={result} />
      {result.data && (
        <ReviewFacts
          rows={[
            {
              label: t("identityProofing.sessions.identity.name"),
              value:
                [identity?.givenName, identity?.familyName]
                  .filter(Boolean)
                  .join(" ") || none,
            },
            {
              label: t("identityProofing.sessions.identity.birthDate"),
              value: identity?.birthDate || none,
            },
            ...(asksNationality(identity)
              ? [
                  {
                    label: t("identityProofing.sessions.identity.nationality"),
                    value: identity?.nationality
                      ? issuingCountryName(
                          identity.nationality,
                          i18n.language,
                          t,
                        )
                      : (dutchNationalityLabel(identity, t) ?? none),
                  },
                ]
              : []),
            ...registeredFacts(identity, t),
            ...(ageOver ? [ageOver] : []),
            {
              label: t("identityProofing.sessions.identity.document"),
              value: document,
            },
            {
              label: t("identityProofing.reviews.check.data.expires"),
              value: evidence?.expiryDate || none,
            },
            {
              label: t("identityProofing.reviews.check.data.level"),
              value: level,
            },
          ]}
        />
      )}
    </ReviewSection>
  );
}

// In place of the decision on a check the reader may not decide.
function OwnReviewNote({
  target,
  own,
}: Readonly<{
  target: ReviewTarget;
  own: OwnReview;
}>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <div className="border-line bg-surface rounded-yivi shadow-card flex min-w-72 flex-[0_1_21rem] flex-col gap-4 border p-5">
      <h2 className="font-display text-ink text-[18px] font-semibold">
        {t("identityProofing.reviews.check.decision.title")}
      </h2>
      <output className="block text-[13.5px]">
        {t(`identityProofing.reviews.check.own.${own}`)}
      </output>
      {target.kind === "org" && <BackToReviews to={reviewPath(target.slug)} />}
    </div>
  );
}

// Approve, or reject with what is wrong, and always a reason the audit log keeps.
function CheckDecision({
  target,
  request,
  name,
}: Readonly<{
  target: ReviewTarget;
  request: ProofingRequest;
  name: string;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const afterDecision = useAfterDecision(target);
  const decide = useDecideReviewFor(target, request.id);
  const [draft, setDraft] = useState<CheckDecisionDraft>({
    choice: undefined,
    rejectReason: DEFAULT_REJECT_REASON,
    reason: "",
  });
  const [touched, setTouched] = useState(false);
  const problems = checkDecisionProblems(draft);
  const idPrefix = `review-${request.id}`;

  function submit(event: React.SyntheticEvent): void {
    event.preventDefault();
    setTouched(true);
    if (draft.choice === undefined || problems.length > 0) return;

    const decision = draft.choice;
    decide.mutate(checkDecisionInput({ ...draft, choice: decision }), {
      onSuccess: () => {
        toast.success(
          t(
            decision === "approve"
              ? "identityProofing.reviews.check.decision.approved"
              : "identityProofing.reviews.check.decision.rejected",
          ),
        );
        afterDecision(nextPart(request, "identity"));
      },
    });
  }

  const submitKey =
    draft.choice === undefined ? "submit" : SUBMIT_KEYS[draft.choice];

  return (
    <form
      onSubmit={submit}
      noValidate
      aria-labelledby={`${idPrefix}-title`}
      className="border-line bg-surface rounded-yivi shadow-card flex min-w-72 flex-[0_1_21rem] flex-col gap-4 border p-5"
    >
      <h2
        id={`${idPrefix}-title`}
        className="font-display text-ink text-[18px] font-semibold"
      >
        {t("identityProofing.reviews.check.decision.title")}
      </h2>
      <fieldset className="flex flex-col gap-2.5">
        <legend className={`${REVIEW_FIELD_LABEL} mb-2`}>
          {t("identityProofing.reviews.check.decision.question", { name })}
        </legend>
        {(["approve", "reject"] as const).map((choice) => (
          <label
            key={choice}
            className="flex items-center gap-2.5 text-[13.5px]"
          >
            <input
              type="radio"
              name={`${idPrefix}-choice`}
              value={choice}
              checked={draft.choice === choice}
              onChange={() => setDraft({ ...draft, choice })}
              className="h-4 w-4"
            />
            {t(`identityProofing.reviews.check.decision.${choice}`)}
          </label>
        ))}
        {touched && problems.includes("choice") && (
          <p className={REVIEW_ERROR}>
            {t("identityProofing.reviews.check.decision.choiceRequired")}
          </p>
        )}
      </fieldset>
      {draft.choice === "reject" && (
        <div className="flex flex-col gap-1.5">
          <label htmlFor={`${idPrefix}-wrong`} className={REVIEW_FIELD_LABEL}>
            {t("identityProofing.reviews.check.decision.wrong")}
          </label>
          <Select
            id={`${idPrefix}-wrong`}
            value={draft.rejectReason}
            onChange={(event) =>
              setDraft({
                ...draft,
                rejectReason: event.target.value as RejectReasonKey,
              })
            }
          >
            {REJECT_REASONS.map(({ key }) => (
              <option key={key} value={key}>
                {t(
                  `identityProofing.reviews.check.decision.wrongOptions.${key}`,
                )}
              </option>
            ))}
          </Select>
        </div>
      )}
      <div className="flex flex-col gap-1.5">
        <label htmlFor={`${idPrefix}-reason`} className={REVIEW_FIELD_LABEL}>
          {t("identityProofing.reviews.check.decision.reason")}
        </label>
        <textarea
          id={`${idPrefix}-reason`}
          value={draft.reason}
          aria-invalid={touched && problems.some((p) => p !== "choice")}
          aria-describedby={`${idPrefix}-reason-hint`}
          onChange={(event) =>
            setDraft({ ...draft, reason: event.target.value })
          }
          className={REVIEW_TEXTAREA}
        />
        <p id={`${idPrefix}-reason-hint`} className={REVIEW_HINT}>
          {t("identityProofing.reviews.check.decision.reasonHint")}
        </p>
        {touched && problems.includes("reason") && (
          <p className={REVIEW_ERROR}>
            {t("identityProofing.sessions.review.reasonRequired")}
          </p>
        )}
        {problems.includes("reasonTooLong") && (
          <p className={REVIEW_ERROR}>
            {t("identityProofing.sessions.review.reasonTooLong", {
              max: REVIEW_REASON_MAX_CHARS,
            })}
          </p>
        )}
      </div>
      {decide.isError && (
        <p role="alert" className={REVIEW_ERROR}>
          {proofingErrorMessage(decide.error, t)}
        </p>
      )}
      <Button type="submit" size="lg" loading={decide.isPending}>
        {t(`identityProofing.reviews.check.decision.${submitKey}`)}
      </Button>
      {target.kind === "org" && <BackToReviews to={reviewPath(target.slug)} />}
    </form>
  );
}
