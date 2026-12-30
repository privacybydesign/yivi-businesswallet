import { useTranslation } from "react-i18next";
import * as React from "react";
import { useMeQuery } from "../api/auth.queries";
import type { ProofingRequest, ReviewTarget } from "../api/identity-proofing";
import { useWhenFormatter } from "../lib/format-when";
import { proofingMethodLabel, requestSubject } from "../lib/identity-proofing";
import {
  diplomasReviewWhys,
  ownReview,
  reviewPath,
  STEP_DECIDED_KEYS,
  uncheckedSeals,
} from "../lib/proofing-reviews";
import { TopBar } from "../ui";
import { StepDecision } from "./address-review";
import { UncheckedSeals } from "./unchecked-seals";
import {
  BackToReviews,
  DecisionReasons,
  ReviewSection,
  ReviewProgress,
  SessionDecisions,
  StepWhys,
} from "./proofing-review-parts";
import { SessionDiplomas } from "./proofing-people";

// The kept diploma extracts of a flow that sends them to review: why, the
// extracts, the session's other decisions, and the decision.
export function DiplomasReview({
  target,
  request,
}: Readonly<{
  target: ReviewTarget;
  request: ProofingRequest;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const formatWhen = useWhenFormatter();
  const me = useMeQuery();
  const own = ownReview(request, me.data);
  const review = request.diplomasReview;
  const unchecked = uncheckedSeals(request, "diplomas") > 0;
  const whys = diplomasReviewWhys(request);
  const subtitle = [
    requestSubject(request).name,
    request.flowName,
    proofingMethodLabel(request.method, t),
    formatWhen(request.createdAt),
  ]
    .filter((part) => part !== "" && part !== "—")
    .join(" · ");

  return (
    <>
      <TopBar
        title={t("identityProofing.reviews.diplomas.title")}
        subtitle={subtitle}
      />
      <div className="flex max-w-3xl flex-col gap-6 p-4 sm:p-8">
        <ReviewProgress request={request} />
        <ReviewSection
          id="diplomas-review-why"
          title={t("identityProofing.reviews.diplomas.whyTitle")}
          hint={t(diplomasWhyKey(unchecked, whys[0]))}
        >
          <StepWhys whys={whys} />
          <UncheckedSeals
            target={target}
            request={request}
            kind="diplomas"
            canCheck={review === "pending" && !own}
          />
          <SessionDiplomas request={request} />
        </ReviewSection>
        <SessionDecisions request={request} except="diplomas" />
        <ReviewSection
          id="diplomas-review-decision"
          title={t("identityProofing.reviews.diplomas.decisionTitle")}
        >
          {review === "pending" &&
            (own ? (
              <output className="block text-[13.5px]">
                {t(`identityProofing.reviews.check.own.${own}`)}
              </output>
            ) : (
              <StepDecision
                target={target}
                request={request}
                kind="diplomas"
                confirmBlocked={unchecked}
              />
            ))}
          {review !== undefined && review !== "pending" && (
            <output className="border-line bg-surface-2 text-ink rounded-yivi block border px-4 py-3 text-[13.5px]">
              {t(
                `identityProofing.reviews.diplomas.${STEP_DECIDED_KEYS[review]}`,
              )}
              <DecisionReasons request={request} kind="diplomas" />
            </output>
          )}
        </ReviewSection>
        {target.kind === "org" && (
          <BackToReviews to={reviewPath(target.slug)} />
        )}
      </div>
    </>
  );
}

function diplomasWhyKey(
  unchecked: boolean,
  why: ReturnType<typeof diplomasReviewWhys>[number] | undefined,
) {
  if (unchecked) return "identityProofing.reviews.seal.why" as const;
  return why === "sealUnchecked"
    ? ("identityProofing.reviews.why.sealUnchecked" as const)
    : ("identityProofing.reviews.diplomas.whyAlways" as const);
}
