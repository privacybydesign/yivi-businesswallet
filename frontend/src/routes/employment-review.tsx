import { useTranslation } from "react-i18next";
import * as React from "react";
import { useMeQuery } from "../api/auth.queries";
import type { ProofingRequest, ReviewTarget } from "../api/identity-proofing";
import { useWhenFormatter } from "../lib/format-when";
import { proofingMethodLabel, requestSubject } from "../lib/identity-proofing";
import {
  employmentReviewWhys,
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
import { SessionEmployment } from "./proofing-people";

// A Verzekeringsbericht that waits for a person, or was decided: why, the
// statement, the identity check it came with (decided already, and never
// changed by this), and the decision.
export function EmploymentReview({
  target,
  request,
}: Readonly<{
  target: ReviewTarget;
  request: ProofingRequest;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const formatWhen = useWhenFormatter();
  const me = useMeQuery();
  // A statement of a check the reader sent or that is about them is another
  // reviewer's.
  const own = ownReview(request, me.data);
  const review = request.employmentReview;
  const unchecked = uncheckedSeals(request, "employment") > 0;
  const whys = employmentReviewWhys(request);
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
        title={t("identityProofing.reviews.employment.title")}
        subtitle={subtitle}
      />
      <div className="flex max-w-3xl flex-col gap-6 p-4 sm:p-8">
        <ReviewProgress request={request} />
        <ReviewSection
          id="employment-review-why"
          title={t("identityProofing.reviews.employment.whyTitle")}
          hint={t(employmentWhyKey(unchecked, whys[0]))}
        >
          <StepWhys whys={whys} />
          <UncheckedSeals
            target={target}
            request={request}
            kind="employment"
            canCheck={review === "pending" && !own}
          />
          <SessionEmployment request={request} />
        </ReviewSection>
        <SessionDecisions request={request} except="employment" />
        <ReviewSection
          id="employment-review-decision"
          title={t("identityProofing.reviews.employment.decisionTitle")}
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
                kind="employment"
                confirmBlocked={unchecked}
              />
            ))}
          {review !== undefined && review !== "pending" && (
            <output className="border-line bg-surface-2 text-ink rounded-yivi block border px-4 py-3 text-[13.5px]">
              {t(
                `identityProofing.reviews.employment.${STEP_DECIDED_KEYS[review]}`,
              )}
              <DecisionReasons request={request} kind="employment" />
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

function employmentWhyKey(
  unchecked: boolean,
  why: ReturnType<typeof employmentReviewWhys>[number] | undefined,
) {
  if (unchecked) return "identityProofing.reviews.seal.why" as const;
  if (why === undefined || why === "employmentAlways") {
    return "identityProofing.reviews.employment.whyAlways" as const;
  }
  if (why === "sealUnchecked") {
    return "identityProofing.reviews.why.sealUnchecked" as const;
  }
  return `identityProofing.reviews.check.why.${why}` as const;
}
