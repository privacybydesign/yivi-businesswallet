import { useState } from "react";
import { Link, useParams, useSearchParams } from "react-router";
import { useTranslation } from "react-i18next";
import * as React from "react";
import { useOrganizationQuery } from "../api/organization.queries";
import {
  useExternalRequestsQuery,
  useProofingRequestEventsQuery,
  useProofingFlowsQuery,
  useProofingRequestResultQuery,
  useProofingSettingsQuery,
} from "../api/identity-proofing.queries";
import type {
  ProofingFlow,
  ProofingImage,
  ProofingRequest,
  ProofingResult,
  ProofingSettings,
  StepReviewKind,
} from "../api/identity-proofing";
import { EMPLOYMENT_KIND, isDataRequest } from "../api/identity-proofing";
import type { UseQueryResult } from "@tanstack/react-query";
import type { TFunction } from "i18next";
import {
  AUDIT_TONE_CLASSES,
  auditActionLabel,
  auditVisual,
} from "../lib/audit-event";
import {
  useDateFormatter,
  useMonthFormatter,
  useWhenFormatter,
} from "../lib/format-when";
import { reviewOfStep, reviewPath } from "../lib/proofing-reviews";
import {
  PART_TONES,
  SUMMARY_TONES,
  isPartKind,
  partState,
  sessionSummary,
} from "../lib/session-parts";
import { legalPeriodLabel } from "../lib/legal-retention";
import {
  isDocumentVerdict,
  zoneFieldName,
  documentKindOf,
  addressVerificationNote,
  assuranceLevelLabel,
  flowPurgeDays,
  proofingErrorMessage,
  proofingMethodLabel,
  requestRejectionReason,
  requestSubject,
  latestStepDecision,
  sessionEventDetail,
  SESSION_FILTERS,
  formatDuration,
  listedCount,
  matchesSessionFilter,
  peopleRetentionOf,
  requestFlows,
  requestListCapped,
  requestedBy,
  sessionDurationSeconds,
  sessionFilterCounts,
  shortRequestId,
  imageSource,
  isCheckOutcome,
  showsSessionIdentity,
  timelineActor,
  ageOverFact,
  asksNationality,
  dutchNationalityLabel,
  registeredFacts,
} from "../lib/identity-proofing";
import type { SessionFilter } from "../lib/identity-proofing";
import { blockingError } from "../lib/query-state";
import {
  PAGE_SIZE,
  clampPage,
  pageCount,
  pageOfIndex,
  pageSlice,
} from "../lib/paging";
import {
  Card,
  Icon,
  Modal,
  Pager,
  Select,
  StatusText,
  Table,
  TopBar,
} from "../ui";
import { PostalAddress, ResultText, SessionSummaryLine } from "./proofing-ui";
import { DataRequestNote } from "./data-request-review";
import { PRIMARY_LINK, SECONDARY_LINK } from "./proofing-review-parts";
import { VerifyPerson } from "./proofing-send";

const HINT = "text-ink-soft text-[12px]";
const ERROR = "text-error text-[12.5px]";
const LABEL = "text-ink text-[13px] font-semibold";
// Person, result, app, started and the details button; the flow and who
// requested it come on top.
const BASE_COLUMNS = 5;
const OPEN_ICON_SIZE = 18;
const TIMELINE_ICON_SIZE = 14;
// A face match score is 0 to 1; shown as a percentage.
const PERCENT = 100;

// Whose sessions the list shows: an admin sees every one, a member their own.
type SessionScope = "all" | "own";

// Where the list sits: on one flow's People tab, or across every flow.
type PeopleScope = "flow" | "all";

// How long the checks' personal data is kept: the legal retention when the org
// has one, else the flow's retention (the org's, across every flow).
function retentionNote(
  settings: ProofingSettings,
  scope: SessionScope,
  flow: ProofingFlow | undefined,
  t: TFunction,
): string {
  if (settings.legalRetention && !isDataRequest(flow?.kind)) {
    const period = legalPeriodLabel(settings.legalRetention.months, t);
    return scope === "all"
      ? t("identityProofing.sessions.retentionLegal", { period })
      : t("identityProofing.sessions.retentionOwnLegal", { period });
  }
  const count = flow
    ? flowPurgeDays(flow, settings)
    : settings.dataRetentionDays;
  return scope === "all"
    ? t("identityProofing.sessions.retention", { count })
    : t("identityProofing.sessions.retentionOwn", { count });
}

// Everyone the org sent a check to, on any flow. A member sees the ones they
// sent, an admin every one; an admin also decides the ones waiting for review.
export default function ProofingPeople(): React.JSX.Element {
  const { t } = useTranslation();
  const { orgSlug } = useParams();
  // Guaranteed by the ":orgSlug" route segment this component mounts under.
  const slug = orgSlug!;
  const org = useOrganizationQuery(slug);
  const isAdmin = org.data?.role === "admin";

  return (
    <>
      <TopBar
        title={t("identityProofing.people.title")}
        subtitle={t("identityProofing.people.subtitle")}
        actions={<VerifyPerson slug={slug} isAdmin={isAdmin} />}
      />
      <div className="flex flex-col gap-4 p-4 sm:p-8">
        <PeopleList slug={slug} isAdmin={isAdmin} />
      </div>
    </>
  );
}

// The external people checks were sent to (an admin's; a member's own),
// filterable by outcome, and by flow unless the list is one flow's. A row opens
// to its details: who sent it, and why it failed; ?session= opens one.
export function PeopleList({
  slug,
  isAdmin,
  flow,
}: Readonly<{
  slug: string;
  isAdmin: boolean;
  flow?: ProofingFlow;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const [flowFilter, setFlowFilter] = useState("");
  const scope: PeopleScope = flow ? "flow" : "all";
  const flowId = flow?.id ?? flowFilter;
  // The backend narrows to the flow before its cap, so a quiet flow on a busy
  // org lists its own people; every flow's list names what the filter offers.
  const requests = useExternalRequestsQuery(slug, flowId);
  const everyone = useExternalRequestsQuery(slug, "", scope === "all");
  // A member reads the flows offered to them; another flow's retention is
  // then not stated.
  const flows = useProofingFlowsQuery(
    slug,
    scope === "all" && flowFilter !== "",
  );
  const settings = useProofingSettingsQuery(slug);
  const formatWhen = useWhenFormatter();
  const [searchParams] = useSearchParams();
  const [filter, setFilter] = useState<SessionFilter>("all");
  const [open, setOpen] = useState<string | null>(searchParams.get("session"));
  // Unset until the reader pages: the page holding ?session= then.
  const [pickedPage, setPickedPage] = useState<number | null>(null);
  const columns = BASE_COLUMNS + (scope === "all" ? 1 : 0) + (isAdmin ? 1 : 0);
  const onFlow = requests.data ?? [];
  const capped = requestListCapped(onFlow);
  const counts = sessionFilterCounts(onFlow);
  const shown = onFlow.filter((r) => matchesSessionFilter(r.status, filter));
  const page = clampPage(
    pickedPage ?? pageOfIndex(shown.findIndex((r) => r.id === open)),
    shown.length,
  );
  const pageRows = pageSlice(shown, page);
  const requestsError = blockingError(requests);
  const retentionOf = flow
    ? ({ kind: "flow", flow } as const)
    : peopleRetentionOf(flowFilter, flows.data);

  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex w-full flex-col gap-3 sm:w-auto sm:flex-row sm:flex-wrap sm:gap-x-4">
          {scope === "all" && (
            <div className="flex items-center gap-2.5">
              <label htmlFor="people-flow-filter" className={LABEL}>
                {t("identityProofing.requests.flow")}
              </label>
              <Select
                id="people-flow-filter"
                value={flowFilter}
                onChange={(event) => {
                  setFlowFilter(event.target.value);
                  setPickedPage(0);
                }}
                className="min-w-0 flex-1 sm:w-64 sm:flex-none"
              >
                <option value="">
                  {t("identityProofing.people.allFlows")}
                </option>
                {requestFlows(everyone.data ?? []).map((option) => (
                  <option key={option.id} value={option.id}>
                    {option.name}
                  </option>
                ))}
              </Select>
            </div>
          )}
          <div className="flex items-center gap-2.5">
            <label htmlFor="people-result-filter" className={LABEL}>
              {t("identityProofing.sessions.result")}
            </label>
            <Select
              id="people-result-filter"
              value={filter}
              onChange={(event) => {
                setFilter(
                  SESSION_FILTERS.find((key) => key === event.target.value) ??
                    "all",
                );
                setPickedPage(0);
              }}
              className="min-w-0 flex-1 sm:w-56 sm:flex-none"
            >
              {SESSION_FILTERS.map((key) => (
                <option key={key} value={key}>
                  {t(`identityProofing.sessions.filters.${key}`, {
                    number: listedCount(counts[key], capped, t),
                  })}
                </option>
              ))}
            </Select>
          </div>
        </div>
        {settings.data && retentionOf.kind !== "unknown" && (
          <p className="text-muted text-[12px]">
            {retentionNote(
              settings.data,
              isAdmin ? "all" : "own",
              retentionOf.kind === "flow" ? retentionOf.flow : undefined,
              t,
            )}
          </p>
        )}
      </div>
      <Card>
        <Table>
          <Table.Head>
            <Table.HeaderCell scope="col">
              {t("identityProofing.requests.subject")}
            </Table.HeaderCell>
            {scope === "all" && (
              <Table.HeaderCell scope="col">
                {t("identityProofing.requests.flow")}
              </Table.HeaderCell>
            )}
            <Table.HeaderCell scope="col">
              {t("identityProofing.sessions.result")}
            </Table.HeaderCell>
            <Table.HeaderCell scope="col">
              {t("identityProofing.sessions.method")}
            </Table.HeaderCell>
            {isAdmin && (
              <Table.HeaderCell scope="col">
                {t("identityProofing.requests.requestedBy")}
              </Table.HeaderCell>
            )}
            <Table.HeaderCell scope="col">
              {t("identityProofing.sessions.started")}
            </Table.HeaderCell>
            <Table.HeaderCell scope="col" srOnly>
              {t("identityProofing.people.details")}
            </Table.HeaderCell>
          </Table.Head>
          <Table.Body>
            {requests.isPending && (
              <Table.State colSpan={columns}>{t("common.loading")}</Table.State>
            )}
            {requestsError !== null && (
              <Table.State colSpan={columns}>
                {proofingErrorMessage(requestsError, t)}
              </Table.State>
            )}
            {requests.data !== undefined && shown.length === 0 && (
              <Table.State colSpan={columns}>
                {t("identityProofing.requests.empty")}
              </Table.State>
            )}
            {requests.data !== undefined &&
              pageRows.map((request) => (
                <SessionRow
                  key={request.id}
                  slug={slug}
                  request={request}
                  isAdmin={isAdmin}
                  scope={scope}
                  columns={columns}
                  expanded={open === request.id}
                  onToggle={() => {
                    setPickedPage(page);
                    setOpen((current) =>
                      current === request.id ? null : request.id,
                    );
                  }}
                  formatWhen={formatWhen}
                />
              ))}
          </Table.Body>
        </Table>
        <Pager
          page={page}
          pages={pageCount(shown.length)}
          from={page * PAGE_SIZE + 1}
          to={page * PAGE_SIZE + pageRows.length}
          total={listedCount(shown.length, capped, t)}
          onPage={setPickedPage}
        />
      </Card>
    </>
  );
}

function SessionRow({
  slug,
  request,
  isAdmin,
  scope,
  columns,
  expanded,
  onToggle,
  formatWhen,
}: Readonly<{
  slug: string;
  request: ProofingRequest;
  isAdmin: boolean;
  scope: PeopleScope;
  columns: number;
  expanded: boolean;
  onToggle: () => void;
  formatWhen: (iso: string) => string;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const subject = requestSubject(request);
  const duration = sessionDurationSeconds(request);
  const detailsId = `session-details-${request.id}`;
  const dataRequest = isDataRequest(request.flowKind);
  // A session in review shows who it is and what the checks found: that is
  // what the reviewer decides on (a data request: who asks). A purged session
  // has no identity left to read, so nothing is fetched.
  const showIdentity = showsSessionIdentity(request, isAdmin);
  const result = useProofingRequestResultQuery(
    slug,
    request.id,
    expanded && showIdentity,
  );

  return (
    <>
      <Table.Row
        className="hover:bg-surface-2 cursor-pointer transition-colors"
        onClick={onToggle}
      >
        <Table.Cell>
          {subject.name ? (
            <div
              className="max-w-56 truncate font-semibold"
              title={subject.name}
            >
              {subject.name}
            </div>
          ) : (
            <div className="text-muted italic">
              {request.purgedAt
                ? t("identityProofing.sessions.purgedSubject")
                : t("identityProofing.requests.noName")}
            </div>
          )}
          {subject.verifiedAs && (
            <div className="text-[12px]">
              {t("identityProofing.requests.verifiedAs", {
                name: subject.verifiedAs,
              })}
            </div>
          )}
          <div className="text-ink-soft font-mono text-[11.5px]">
            {shortRequestId(request.id)}
          </div>
        </Table.Cell>
        {scope === "all" && <Table.Cell>{request.flowName}</Table.Cell>}
        <Table.Cell>
          <ResultText request={request} compact />
          <SessionSummaryLine request={request} />
          <DataRequestNote request={request} />
        </Table.Cell>
        <Table.Cell className="text-ink-soft whitespace-nowrap">
          {proofingMethodLabel(request.method, t)}
        </Table.Cell>
        {isAdmin && <Table.Cell>{requestedBy(request, t) || "—"}</Table.Cell>}
        <Table.Cell className="whitespace-nowrap">
          {formatWhen(request.createdAt)}
        </Table.Cell>
        <Table.Cell className="w-10 text-right">
          <button
            type="button"
            aria-expanded={expanded}
            aria-controls={detailsId}
            aria-label={t("identityProofing.sessions.details", {
              id: shortRequestId(request.id),
            })}
            onClick={(event) => {
              event.stopPropagation();
              onToggle();
            }}
            className="text-muted hover:text-ink"
          >
            <Icon
              name={expanded ? "chevron_down" : "chevron_right"}
              size={OPEN_ICON_SIZE}
            />
          </button>
        </Table.Cell>
      </Table.Row>
      {expanded && (
        <tr id={detailsId}>
          <td
            colSpan={columns}
            className="border-line bg-surface-2 border-b px-5 py-4"
          >
            <div className="grid gap-8 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.2fr)]">
              <div className="flex min-w-0 flex-col gap-4">
                {(request.steps ?? []).length > 0 && (
                  <SessionParts
                    request={request}
                    review={isAdmin ? reviewPath(slug, request.id) : undefined}
                  />
                )}
                <dl className="grid content-start gap-x-8 gap-y-2 text-[13px] sm:grid-cols-[auto_1fr]">
                  <dt className="text-muted">
                    {t("identityProofing.sessions.method")}
                  </dt>
                  <dd>{proofingMethodLabel(request.method, t)}</dd>
                  <dt className="text-muted">
                    {t("identityProofing.send.email")}
                  </dt>
                  <dd>{request.subjectEmail || "—"}</dd>
                  {isAdmin && (
                    <>
                      <dt className="text-muted">
                        {t("identityProofing.requests.requestedBy")}
                      </dt>
                      <dd>{requestedBy(request, t) || "—"}</dd>
                    </>
                  )}
                  <dt className="text-muted">
                    {t("identityProofing.sessions.flowVersion")}
                  </dt>
                  <dd>
                    {request.flowVersion === undefined
                      ? "—"
                      : t("identityProofingFlows.versionShort", {
                          version: request.flowVersion,
                        })}
                  </dd>
                  <dt className="text-muted">
                    {t("identityProofing.requests.assurance")}
                  </dt>
                  <dd>
                    {request.eidasLevel
                      ? assuranceLevelLabel(request.eidasLevel, t)
                      : "—"}
                  </dd>
                  <dt className="text-muted">
                    {t("identityProofing.sessions.fullId")}
                  </dt>
                  <dd className="font-mono text-[12px] break-all">
                    {request.id}
                  </dd>
                  {request.expectedSubject && (
                    <>
                      <dt className="text-muted">
                        {t("identityProofing.sessions.expectedSubject")}
                      </dt>
                      <dd>
                        {t("identityProofing.sessions.expectedSubjectValue")}
                      </dd>
                    </>
                  )}
                  {request.errorCode && (
                    <>
                      <dt className="text-muted">
                        {t("identityProofing.sessions.reason")}
                      </dt>
                      <dd>{requestRejectionReason(request, t)}</dd>
                    </>
                  )}
                  {request.completedAt && (
                    <>
                      <dt className="text-muted">
                        {t("identityProofing.sessions.completed")}
                      </dt>
                      <dd>{formatWhen(request.completedAt)}</dd>
                    </>
                  )}
                  {duration !== undefined && (
                    <>
                      <dt className="text-muted">
                        {t("identityProofing.sessions.duration")}
                      </dt>
                      <dd>{formatDuration(duration)}</dd>
                    </>
                  )}
                  {request.purgedAt ? (
                    <>
                      <dt className="text-muted">
                        {t("identityProofing.sessions.purged")}
                      </dt>
                      <dd>{formatWhen(request.purgedAt)}</dd>
                    </>
                  ) : (
                    request.purgeAt && (
                      <>
                        <dt className="text-muted">
                          {t("identityProofing.sessions.purgeAt")}
                        </dt>
                        <dd>{formatWhen(request.purgeAt)}</dd>
                      </>
                    )
                  )}
                  {showIdentity && <IdentityRows result={result} />}
                </dl>
                {showIdentity && result.data && (
                  // Keyed by the session, so a photo revealed in one session is
                  // blurred again in the next.
                  <IdentityPhotos key={request.id} result={result.data} />
                )}
                {showIdentity && (
                  <p className={HINT}>
                    {t("identityProofing.sessions.identity.audited")}
                  </p>
                )}
                {request.addressMode !== "off" && (
                  <SessionAddress
                    slug={slug}
                    request={request}
                    isAdmin={isAdmin}
                  />
                )}
                {request.diplomaMode !== "off" && (
                  <div className="flex flex-col gap-2">
                    <SessionDiplomas request={request} />
                    <StepReviewNote
                      slug={slug}
                      request={request}
                      kind="diplomas"
                      isAdmin={isAdmin}
                    />
                  </div>
                )}
                {request.employmentMode !== "off" && (
                  <div className="flex flex-col gap-2">
                    <SessionEmployment request={request} />
                    <StepReviewNote
                      slug={slug}
                      request={request}
                      kind="employment"
                      isAdmin={isAdmin}
                    />
                  </div>
                )}
                {(request.vogMode ?? "off") !== "off" && (
                  <SessionVog request={request} />
                )}
              </div>
              <SessionTimeline slug={slug} request={request} />
            </div>
            {isAdmin && (dataRequest || request.status === "needs_review") && (
              <div className="border-line mt-4 border-t pt-4">
                <Link
                  to={reviewPath(slug, request.id)}
                  className={
                    request.status === "needs_review"
                      ? PRIMARY_LINK
                      : SECONDARY_LINK
                  }
                >
                  {t(
                    request.status === "needs_review"
                      ? "identityProofing.reviews.review"
                      : "identityProofing.reviews.view",
                  )}
                </Link>
              </div>
            )}
          </td>
        </tr>
      )}
    </>
  );
}

// The session's identity and each step its flow asks for, in the same words
// for every step, under where the session stands as a whole. review links a
// step that waits to its review.
function SessionParts({
  request,
  review,
}: Readonly<{
  request: ProofingRequest;
  review?: string;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const steps = request.steps ?? [];
  if (steps.length === 0) {
    return <ResultText request={request} compact />;
  }
  const summary = sessionSummary(request);
  return (
    <div className="flex flex-col items-start gap-1 text-[12.5px]">
      {summary && (
        <StatusText tone={SUMMARY_TONES[summary]}>
          {t(`identityProofing.sessions.parts.summary.${summary}`)}
        </StatusText>
      )}
      <span>
        {t("identityProofing.sessions.parts.identity")} ·{" "}
        <ResultText request={request} compact />
      </span>
      {steps.map((step) => {
        const state = partState(step);
        return (
          <span key={step.kind}>
            {isPartKind(step.kind)
              ? t(`identityProofing.sessions.parts.kinds.${step.kind}`)
              : step.kind}{" "}
            ·{" "}
            <StatusText tone={PART_TONES[state]}>
              {t(`identityProofing.sessions.parts.state.${state}`)}
            </StatusText>
            {review && state === "to_review" && (
              <>
                {" "}
                <Link to={review} className="text-link underline">
                  {t("identityProofing.sessions.address.openReview")}
                </Link>
              </>
            )}
          </span>
        );
      })}
    </div>
  );
}

// The postal address the subject entered, how it was checked, and where a
// self-declared one stands with a reviewer.
function SessionAddress({
  slug,
  request,
  isAdmin,
}: Readonly<{
  slug: string;
  request: ProofingRequest;
  isAdmin: boolean;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const a = request.address;
  return (
    <div className="flex flex-col gap-2">
      <h3 className="text-ink text-[13.5px] font-bold">
        {t("identityProofing.sessions.address.title")}
      </h3>
      {a === undefined ? (
        <p className={HINT}>{t("identityProofing.sessions.address.none")}</p>
      ) : (
        <PostalAddress address={a} />
      )}
      <p className={HINT}>{addressVerificationNote(a?.verification, t)}</p>
      {a?.registered !== undefined && (
        <>
          <h4 className="text-ink text-[13px] font-semibold">
            {t("identityProofing.sessions.address.registeredTitle")}
          </h4>
          <PostalAddress address={a.registered} />
        </>
      )}
      {request.addressReview !== undefined && (
        <AddressReviewNote slug={slug} request={request} isAdmin={isAdmin} />
      )}
    </div>
  );
}

// Where an address waiting for a reviewer stands. It is decided on the
// Reviews page, which an admin opens from here while it waits.
function AddressReviewNote({
  slug,
  request,
  isAdmin,
}: Readonly<{
  slug: string;
  request: ProofingRequest;
  isAdmin: boolean;
}>): React.JSX.Element | null {
  const { t } = useTranslation();
  const review = request.addressReview;
  if (review === undefined) {
    return null;
  }
  return (
    <div className="flex flex-col gap-1">
      <p className={HINT}>
        {t(`identityProofing.sessions.address.review.${review}`)}
        {isAdmin && review === "pending" && (
          <>
            {" "}
            <Link
              to={reviewPath(slug, request.id)}
              className="text-link underline"
            >
              {t("identityProofing.sessions.address.openReview")}
            </Link>
          </>
        )}
      </p>
      {review !== "pending" && (
        <StepDecisionNote slug={slug} request={request} kind="address" />
      )}
    </div>
  );
}

// Where a Verzekeringsbericht or the diplomas waiting for a reviewer stand,
// as the address's note does.
function StepReviewNote({
  slug,
  request,
  kind,
  isAdmin,
}: Readonly<{
  slug: string;
  request: ProofingRequest;
  kind: "employment" | "diplomas";
  isAdmin: boolean;
}>): React.JSX.Element | null {
  const { t } = useTranslation();
  const review = reviewOfStep(request, kind);
  if (review === undefined) {
    return null;
  }
  return (
    <div className="flex flex-col gap-1">
      <p className={HINT}>
        {t(`identityProofing.sessions.${kind}.review.${review}`)}
        {isAdmin && review === "pending" && (
          <>
            {" "}
            <Link
              to={reviewPath(slug, request.id)}
              className="text-link underline"
            >
              {t("identityProofing.sessions.address.openReview")}
            </Link>
          </>
        )}
      </p>
      {review !== "pending" && (
        <StepDecisionNote slug={slug} request={request} kind={kind} />
      )}
    </div>
  );
}

// Who decided a step, when and why, from the session's timeline, which the
// open row reads anyway.
function StepDecisionNote({
  slug,
  request,
  kind,
}: Readonly<{
  slug: string;
  request: ProofingRequest;
  kind: StepReviewKind;
}>): React.JSX.Element | null {
  const { t } = useTranslation();
  const formatWhen = useWhenFormatter();
  const events = useProofingRequestEventsQuery(slug, request);
  const decision = latestStepDecision(events.data ?? [], kind);
  if (decision === undefined) {
    return null;
  }
  return (
    <>
      <p className={HINT}>
        {decision.by
          ? t("identityProofing.reviews.decided.by", {
              name: decision.by,
              when: formatWhen(decision.at),
            })
          : t("identityProofing.reviews.decided.at", {
              when: formatWhen(decision.at),
            })}
      </p>
      {decision.reason && (
        <p className="text-ink text-[13px]">
          {t("identityProofing.reviews.decided.reason", {
            reason: decision.reason,
          })}
        </p>
      )}
    </>
  );
}

// The DUO diploma extracts a session holds, each as DUO printed it, with the
// number duo.nl/diplomacontrole checks.
export function SessionDiplomas({
  request,
}: Readonly<{
  request: ProofingRequest;
}>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <div className="flex flex-col gap-2">
      <h3 className="text-ink text-[13.5px] font-bold">
        {t("identityProofing.sessions.diplomas.title")}
      </h3>
      {request.diplomas.length === 0 ? (
        <p className={HINT}>{t("identityProofing.sessions.diplomas.none")}</p>
      ) : (
        <ul className="border-line divide-y rounded-lg border">
          {request.diplomas.map((d) => (
            <li
              key={d.documentNumber}
              className="flex flex-col gap-0.5 px-3 py-2"
            >
              <span className="text-ink text-[13px] font-semibold">
                {d.qualification}
              </span>
              <span className={HINT}>
                {[
                  d.documentType,
                  d.institution,
                  `${d.placeOfIssue} ${d.dateAwarded}`,
                  d.nlqfLevel
                    ? t("identityProofing.diplomas.level", {
                        level: d.nlqfLevel,
                      })
                    : undefined,
                ]
                  .filter((part) => part !== undefined && part.trim() !== "")
                  .join(" · ")}
              </span>
              <span className="text-muted font-mono text-[11.5px]">
                {t("identityProofing.sessions.diplomas.number", {
                  number: d.documentNumber,
                })}
              </span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

// The employment relations UWV's Verzekeringsbericht lists, as of the date
// UWV made it.
// The VOG a session kept: the day Justis issued it and the screening codes
// it covers, which the reviewer holds against what the client asks.
export function SessionVog({
  request,
}: Readonly<{
  request: ProofingRequest;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const formatDate = useDateFormatter();
  const v = request.vog;
  const codes = v === undefined ? [] : [...v.aspectCodes, ...v.profileCodes];
  return (
    <div className="flex flex-col gap-2">
      <h3 className="text-ink text-[13.5px] font-bold">
        {t("identityProofing.sessions.vog.title")}
      </h3>
      {v === undefined ? (
        <p className={HINT}>{t("identityProofing.sessions.vog.none")}</p>
      ) : (
        <>
          <p className="text-ink text-[13px] font-semibold">
            {t("identityProofing.sessions.vog.issued", {
              date: formatDate(v.issueDate),
            })}
          </p>
          <p className="text-ink text-[13px]">
            {codes.length === 0
              ? t("identityProofing.sessions.vog.noCodes")
              : t("identityProofing.sessions.vog.codes", {
                  codes: codes.join(", "),
                })}
          </p>
          <p className={HINT}>{t("identityProofing.sessions.vog.source")}</p>
        </>
      )}
    </div>
  );
}

export function SessionEmployment({
  request,
}: Readonly<{
  request: ProofingRequest;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const formatDate = useDateFormatter();
  const formatMonth = useMonthFormatter();
  const e = request.employment;
  return (
    <div className="flex flex-col gap-2">
      <h3 className="text-ink text-[13.5px] font-bold">
        {t("identityProofing.sessions.employment.title")}
      </h3>
      {e === undefined ? (
        <p className={HINT}>{t("identityProofing.sessions.employment.none")}</p>
      ) : (
        <>
          <p className="text-ink text-[13px]">
            {t("identityProofing.sessions.employment.statementDate", {
              date: formatDate(e.statementDate),
            })}
          </p>
          <p className="text-ink text-[13px] font-semibold">
            {e.employed
              ? t("identityProofing.sessions.employment.employed")
              : t("identityProofing.sessions.employment.notEmployed")}
          </p>
          {e.relations.length === 0 ? (
            <p className={HINT}>
              {t("identityProofing.sessions.employment.noRelations")}
            </p>
          ) : (
            <ul className="border-line divide-y rounded-lg border">
              {e.relations.map((r) => (
                <li
                  key={`${r.employer}-${r.payrollTaxNumber}-${r.contractForm}-${r.from}`}
                  className="flex flex-col gap-0.5 px-3 py-2"
                >
                  <span className="text-ink flex items-center gap-2 text-[13px] font-semibold">
                    {r.employer}
                    {r.kind === EMPLOYMENT_KIND.benefit && (
                      <StatusText tone="amber">
                        {t("identityProofing.sessions.employment.benefit")}
                      </StatusText>
                    )}
                    {r.kind === EMPLOYMENT_KIND.otherIncome && (
                      <StatusText tone="amber">
                        {t("identityProofing.sessions.employment.otherIncome")}
                      </StatusText>
                    )}
                  </span>
                  <span className={HINT}>
                    {[
                      t("identityProofing.sessions.employment.period", {
                        from: formatMonth(r.from),
                        to: formatMonth(r.to),
                      }),
                      r.contractForm,
                    ]
                      .filter((part) => part.trim() !== "")
                      .join(" · ")}
                  </span>
                  <span className="text-muted font-mono text-[11.5px]">
                    {t(
                      "identityProofing.sessions.employment.payrollTaxNumber",
                      {
                        number: r.payrollTaxNumber,
                      },
                    )}
                  </span>
                </li>
              ))}
            </ul>
          )}
          <p className={HINT}>
            {t("identityProofing.sessions.employment.source")}
          </p>
        </>
      )}
    </div>
  );
}

// A document as the session log names it: its MRZ code, else its kind.
function documentLabel(
  evidence: { type: string; documentType?: string; documentKind?: string },
  t: TFunction,
): string | undefined {
  if (evidence.documentType) {
    return evidence.documentType;
  }
  const kind = evidence.documentKind && documentKindOf(evidence.documentKind);
  if (kind) return t(`identityProofingFlows.editor.documents.${kind}`);
  // A Yivi share without a document is the BRP data.
  return evidence.type === "yivi_disclosure"
    ? t("identityProofing.sessions.identity.personalData")
    : undefined;
}

// What the document scan found: its verdict and score, whether the printed
// data was valid, and whether the MRZ read the same as the printed text.
function DocumentCheckRows({
  check,
  diffs = [],
  outcome,
}: Readonly<{
  check: NonNullable<ProofingResult["evidence"][number]["documentCheck"]>;
  // What each zone read of the fields that differ or are invalid.
  diffs?: ProofingResult["zoneDiffs"];
  // A check's outcome in words (IdentityRows).
  outcome: (value: string | undefined) => string;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const verdict = isDocumentVerdict(check.verdict)
    ? t(`identityProofing.sessions.identity.documentVerdicts.${check.verdict}`)
    : check.verdict;
  const score =
    check.score === undefined || check.score < 0
      ? ""
      : ` (${Math.round(check.score * PERCENT)}%)`;
  const invalid = (check.fieldsInvalid ?? []).map((field) =>
    zoneFieldName(field, t),
  );
  const mismatch = (check.zonesMismatch ?? []).map((field) =>
    zoneFieldName(field, t),
  );
  return (
    <>
      <dt className="text-muted">
        {t("identityProofing.sessions.identity.documentCheck")}
      </dt>
      <dd>{verdict + score}</dd>
      <dt className="text-muted">
        {t("identityProofing.sessions.identity.documentFields")}
      </dt>
      <dd>
        {outcome(check.fields)}
        {invalid.length > 0 && ` (${invalid.join(", ")})`}
      </dd>
      <dt className="text-muted">
        {t("identityProofing.sessions.identity.documentZones")}
      </dt>
      <dd>
        {outcome(check.zones)}
        {mismatch.length > 0 &&
          ` (${t("identityProofing.sessions.identity.zonesDiffer", {
            fields: mismatch.join(", "),
          })})`}
      </dd>
      {diffs.map((diff) => (
        <React.Fragment key={diff.field}>
          <dt className="text-muted first-letter:uppercase">
            {zoneFieldName(diff.field, t)}
          </dt>
          <dd>
            {t("identityProofing.sessions.identity.zoneValues", {
              mrz: diff.mrz || "—",
              printed: diff.printed || "—",
            })}
          </dd>
        </React.Fragment>
      ))}
    </>
  );
}

// The checks the engine reports, in words; an unknown value shows as it is.
// A settled session's verified identity, as rows of its detail list: read
// from the engine when an admin opens the row, audited each time.
function IdentityRows({
  result,
}: Readonly<{
  result: UseQueryResult<ProofingResult, Error>;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const check = (value: string | undefined): string => {
    if (value === undefined || value === "") {
      return "—";
    }
    return isCheckOutcome(value)
      ? t(`identityProofing.sessions.identity.checks.${value}`)
      : value;
  };

  if (result.isPending) {
    return (
      <>
        <dt className="text-muted">
          {t("identityProofing.sessions.identity.name")}
        </dt>
        <dd className="text-ink-soft">{t("common.loading")}</dd>
      </>
    );
  }
  if (result.isError) {
    return (
      <dd className={`${ERROR} sm:col-span-2`}>
        {proofingErrorMessage(result.error, t)}
      </dd>
    );
  }
  const { identity } = result.data;
  const ageOver = ageOverFact(identity, t);
  const evidence = result.data.evidence.at(0);
  let matched: string | undefined;
  if (evidence?.faceMatched != null) {
    matched = evidence.faceMatched ? "passed" : "failed";
  }
  // A flow that did not ask the name or the date of birth releases neither.
  const name = [identity?.givenName, identity?.familyName]
    .filter(Boolean)
    .join(" ");
  return (
    <>
      {identity ? (
        <>
          {name && (
            <>
              <dt className="text-muted">
                {t("identityProofing.sessions.identity.name")}
              </dt>
              <dd>{name}</dd>
            </>
          )}
          {identity.birthDate && (
            <>
              <dt className="text-muted">
                {t("identityProofing.sessions.identity.birthDate")}
              </dt>
              <dd>{identity.birthDate}</dd>
            </>
          )}
          {asksNationality(identity) && (
            <>
              <dt className="text-muted">
                {t("identityProofing.sessions.identity.nationality")}
              </dt>
              <dd>
                {identity.nationality ||
                  dutchNationalityLabel(identity, t) ||
                  "—"}
              </dd>
            </>
          )}
          {registeredFacts(identity, t).map((fact) => (
            <React.Fragment key={fact.label}>
              <dt className="text-muted">{fact.label}</dt>
              <dd>{fact.value}</dd>
            </React.Fragment>
          ))}
          {ageOver && (
            <>
              <dt className="text-muted">{ageOver.label}</dt>
              <dd>{ageOver.value}</dd>
            </>
          )}
        </>
      ) : (
        <dd className="text-ink-soft sm:col-span-2">
          {t("identityProofing.sessions.identity.none")}
        </dd>
      )}
      {evidence && (
        <>
          <dt className="text-muted">
            {t("identityProofing.sessions.identity.document")}
          </dt>
          <dd>
            {evidence.type === "reference_photo"
              ? t("identityProofing.sessions.identity.noDocument")
              : [documentLabel(evidence, t), evidence.issuingState]
                  .filter(Boolean)
                  .join(" · ") || evidence.type}
          </dd>
          {evidence.expiryDate && (
            <>
              <dt className="text-muted">
                {t("identityProofing.sessions.identity.expiryDate")}
              </dt>
              <dd>{evidence.expiryDate}</dd>
            </>
          )}
          {evidence.documentCheck && (
            <DocumentCheckRows
              check={evidence.documentCheck}
              diffs={result.data.zoneDiffs}
              outcome={check}
            />
          )}
          {evidence.documentCheck === null && (
            <>
              <dt className="text-muted">
                {t("identityProofing.sessions.identity.documentCheck")}
              </dt>
              <dd>—</dd>
            </>
          )}
          {evidence.passiveAuth !== undefined && (
            <>
              <dt className="text-muted">
                {t("identityProofing.sessions.identity.passiveAuth")}
              </dt>
              <dd>{check(evidence.passiveAuth ?? undefined)}</dd>
            </>
          )}
          {evidence.activeAuth !== undefined && (
            <>
              <dt className="text-muted">
                {t("identityProofing.sessions.identity.activeAuth")}
              </dt>
              <dd>{check(evidence.activeAuth ?? undefined)}</dd>
            </>
          )}
          {(evidence.faceMatch !== undefined ||
            evidence.faceMatched !== undefined) && (
            <>
              <dt className="text-muted">
                {t("identityProofing.sessions.identity.faceMatch")}
              </dt>
              <dd>
                {evidence.faceMatch == null
                  ? check(matched)
                  : `${Math.round(evidence.faceMatch * PERCENT)}%`}
              </dd>
            </>
          )}
          {evidence.liveness !== undefined && (
            <>
              <dt className="text-muted">
                {t("identityProofing.sessions.identity.liveness")}
              </dt>
              <dd>{check(evidence.liveness ?? undefined)}</dd>
            </>
          )}
        </>
      )}
    </>
  );
}

// The document's photo (read off the chip over NFC, or the disclosed
// credential's), or the sender's own photo for a flow without the chip,
// beside the live selfie matched against it, and the photos of
// the document's front and back; only an approval carries them, only when
// the flow requested them, and the face photos only when it keeps them. Each
// is blurred until a member reveals it.
export function IdentityPhotos({
  result,
}: Readonly<{
  result: ProofingResult;
}>): React.JSX.Element | null {
  const { t } = useTranslation();
  const photos = [
    { key: "photo", image: result.photo },
    { key: "referencePhoto", image: result.referencePhoto },
    { key: "selfie", image: result.selfie },
    { key: "documentImage", image: result.documentImage },
    { key: "documentImageBack", image: result.documentImageBack },
  ] as const;
  if (photos.every(({ image }) => !image)) return null;
  return (
    <div className="flex flex-wrap gap-4">
      {photos.map(
        ({ key, image }) =>
          image && (
            <RevealablePhoto
              key={key}
              image={image}
              label={t(`identityProofing.sessions.identity.${key}`)}
            />
          ),
      )}
    </div>
  );
}

const REVEAL_ICON_SIZE = 16;

// A photo blurred until a member reveals it. It is in the page already (and
// opening the session is audited); the blur keeps a face or a document from
// being seen in passing, on a shared screen or over a shoulder. Once revealed,
// a click shows it large.
function RevealablePhoto({
  image,
  label,
}: Readonly<{
  image: ProofingImage;
  label: string;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const [revealed, setRevealed] = useState(false);
  const [enlarged, setEnlarged] = useState(false);
  return (
    <figure className="flex flex-col gap-1.5">
      <div className="border-line relative h-40 overflow-hidden rounded-md border">
        <img
          src={imageSource(image)}
          alt={label}
          className={`h-full w-auto object-cover transition-[filter] motion-reduce:transition-none ${revealed ? "" : "scale-110 blur-xl"}`}
        />
        {revealed && (
          <button
            type="button"
            onClick={() => setEnlarged(true)}
            aria-label={t("identityProofing.sessions.identity.enlargePhoto", {
              name: label,
            })}
            className="focus-visible:ring-ink/30 absolute inset-0 cursor-zoom-in outline-none focus-visible:ring-3 focus-visible:ring-inset"
          />
        )}
        {!revealed && (
          <button
            type="button"
            onClick={() => setRevealed(true)}
            aria-label={t("identityProofing.sessions.identity.revealPhoto", {
              name: label,
            })}
            className="focus-visible:ring-ink/30 absolute inset-0 flex items-center justify-center outline-none focus-visible:ring-3"
          >
            <span className="bg-surface/90 text-ink inline-flex items-center gap-1.5 rounded-full px-3 py-1.5 text-[12.5px] font-semibold shadow-sm">
              <Icon name="view" size={REVEAL_ICON_SIZE} />
              {t("identityProofing.sessions.identity.reveal")}
            </span>
          </button>
        )}
      </div>
      <figcaption className="text-muted flex items-center gap-2 text-[12px]">
        {label}
        {revealed && (
          <button
            type="button"
            onClick={() => setRevealed(false)}
            className="text-link font-semibold hover:underline"
          >
            {t("identityProofing.sessions.identity.conceal")}
          </button>
        )}
      </figcaption>
      {enlarged && (
        <Modal
          title={label}
          closeLabel={t("common.close")}
          onClose={() => setEnlarged(false)}
          photo
        >
          <img
            src={imageSource(image)}
            alt={label}
            className="max-h-[75vh] w-full object-contain"
          />
        </Modal>
      )}
    </figure>
  );
}

// A session's timeline: every audit event about it, oldest first, with who
// acted (a member, the system, or the API) and what it added.
function SessionTimeline({
  slug,
  request,
}: Readonly<{
  slug: string;
  request: ProofingRequest;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const events = useProofingRequestEventsQuery(slug, request);
  const eventsError = blockingError(events);
  const formatWhen = useWhenFormatter();

  return (
    <section aria-labelledby={`timeline-${request.id}`}>
      <h3
        id={`timeline-${request.id}`}
        className="text-muted font-label mb-3 text-[10.5px] font-medium tracking-[0.08em] uppercase"
      >
        {t("identityProofing.sessions.timeline")}
      </h3>
      {events.isPending && (
        <p className="text-ink-soft text-[13px]">{t("common.loading")}</p>
      )}
      {eventsError !== null && (
        <p className={ERROR}>{proofingErrorMessage(eventsError, t)}</p>
      )}
      {events.data?.length === 0 && (
        <p className="text-ink-soft text-[13px]">
          {t("identityProofing.sessions.noEvents")}
        </p>
      )}
      {events.data !== undefined && events.data.length > 0 && (
        <ol className="relative flex flex-col gap-4">
          <span
            aria-hidden="true"
            className="bg-line absolute top-2 bottom-2 left-[13px] w-px"
          />
          {events.data.map((event) => {
            const visual = auditVisual(event.action);
            const detail = sessionEventDetail(event.metadata, t);
            return (
              <li key={event.id} className="relative flex gap-3">
                <span
                  className={`relative inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-full ${AUDIT_TONE_CLASSES[visual.tone]}`}
                >
                  <Icon name={visual.icon} size={TIMELINE_ICON_SIZE} />
                </span>
                <div className="min-w-0 flex-1 pt-0.5">
                  <div className="flex flex-wrap items-baseline justify-between gap-x-3">
                    <span className="text-ink text-[13px] font-semibold">
                      {auditActionLabel(event.action, t)}
                    </span>
                    <time
                      dateTime={event.occurredAt}
                      className="text-muted text-[12px] whitespace-nowrap"
                    >
                      {formatWhen(event.occurredAt)}
                    </time>
                  </div>
                  <div className="text-ink-soft text-[12px]">
                    {[timelineActor(event, request, t, detail), ...detail]
                      .filter((part) => part !== null)
                      .join(" · ")}
                  </div>
                </div>
              </li>
            );
          })}
        </ol>
      )}
    </section>
  );
}
