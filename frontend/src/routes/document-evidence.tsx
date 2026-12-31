import { useTranslation } from "react-i18next";
import * as React from "react";
import type { ProofingResult } from "../api/identity-proofing";
import { zoneFieldName } from "../lib/identity-proofing";
import {
  checkReviewText,
  compareReadings,
  reviewComparisons,
  reviewReadings,
  valueOnceApproved,
} from "../lib/proofing-reviews";
import type { CheckReviewReason } from "../lib/proofing-reviews";
import { IdentityPhotos } from "./proofing-people";
import { REVIEW_HINT, ReviewSection } from "./proofing-review-parts";

const NAME_FIELDS = new Set([
  "surname",
  "given_names",
  "surname_and_given_names",
]);

// What a reviewer checks against the photos: per doubt what is wrong, both
// values with where each comes from, and how they differ.
export function FindingsSection({
  reasons,
  result,
  expectedSubject = false,
}: Readonly<{
  reasons: CheckReviewReason[];
  result: ProofingResult;
  // The request is for one known person, matched once the check is approved.
  expectedSubject?: boolean;
}>): React.JSX.Element | null {
  const { t, i18n } = useTranslation();
  const authenticity = reasons.find(
    ({ code }) => code === "document_doubtful" || code === "document_unchecked",
  );
  const readings = reviewReadings(reasons, result.zoneDiffs);
  const comparisons = reviewComparisons(reasons, result.holderDiffs);
  const unnamed = reasons.some(
    ({ code, fields }) =>
      code === "document_zones_mismatch" && (fields ?? []).length === 0,
  );
  if (
    !authenticity &&
    !unnamed &&
    readings.length === 0 &&
    comparisons.length === 0
  ) {
    return null;
  }
  const names = (code: CheckReviewReason["code"], field: string): boolean =>
    reasons.some((r) => r.code === code && r.fields?.includes(field));
  const nothingRead = t("identityProofing.reviews.check.findings.nothingRead");
  const notShown = t("identityProofing.reviews.check.findings.notShown");
  const fromRegister = (field: string): boolean =>
    reasons.some(
      (r) => r.comparedWith === "personal_data" && r.fields?.includes(field),
    );

  return (
    <ReviewSection
      id="check-review-findings"
      title={t("identityProofing.reviews.check.findings.title")}
      hint={
        (result.documentImage ?? result.documentImageBack) &&
        t("identityProofing.reviews.check.findings.hint")
      }
    >
      <ul className="divide-line border-line divide-y border-t">
        {authenticity && (
          <Finding
            title={t("identityProofing.reviews.check.findings.authenticity")}
            problems={[checkReviewText(authenticity, i18n.language, t)]}
            note={
              authenticity.code === "document_unchecked"
                ? t("identityProofing.reviews.check.findings.uncheckedNote")
                : undefined
            }
          />
        )}
        {unnamed && (
          <Finding
            title={t("identityProofing.reviews.check.findings.unnamed")}
            problems={[t("identityProofing.reviews.why.zonesDiffer")]}
            note={t("identityProofing.reviews.check.findings.unnamedNote")}
          />
        )}
        {readings.map(({ field, read }) => (
          <Finding
            key={field}
            title={zoneFieldName(field, t)}
            problems={[
              names("document_fields_invalid", field) &&
                t("identityProofing.reviews.check.findings.invalid"),
              names("document_zones_mismatch", field) &&
                t("identityProofing.reviews.check.findings.mismatch"),
            ].filter((problem) => problem !== false)}
            values={
              read && [
                {
                  label: t("identityProofing.reviews.check.findings.printed"),
                  value: read.printed || nothingRead,
                },
                {
                  label: t("identityProofing.reviews.check.findings.mrz"),
                  value: read.mrz || nothingRead,
                },
              ]
            }
            note={read ? <ReadingNote field={field} read={read} /> : notShown}
            onceApproved={valueOnceApproved(field, result, t)}
          />
        ))}
        {comparisons.map(({ field, read }) => {
          const source = fromRegister(field) ? "personal_data" : "shared";
          return (
            <Finding
              key={`shared-${field}`}
              title={zoneFieldName(field, t)}
              problems={[
                t(
                  names("personal_data_mismatch", field)
                    ? "identityProofing.reviews.check.findings.otherThanRegistered"
                    : read?.document && read.compared
                      ? `identityProofing.reviews.check.findings.doubted.${source}`
                      : `identityProofing.reviews.check.findings.notCompared.${source}`,
                ),
              ]}
              values={
                read && [
                  {
                    label: t(
                      "identityProofing.reviews.check.findings.document",
                    ),
                    value: read.document || nothingRead,
                  },
                  {
                    label: t(
                      `identityProofing.reviews.check.findings.${source}`,
                    ),
                    value:
                      read.compared ||
                      t(
                        "identityProofing.reviews.check.findings.nothingShared",
                      ),
                  },
                ]
              }
              note={read ? undefined : notShown}
              onceApproved={
                readings.some((r) => r.field === field)
                  ? undefined
                  : valueOnceApproved(field, result, t)
              }
            />
          );
        })}
      </ul>
      {expectedSubject &&
        [...readings, ...comparisons].some(
          ({ field }) => valueOnceApproved(field, result, t) !== undefined,
        ) && (
          <p className={REVIEW_HINT}>
            {t("identityProofing.reviews.check.findings.expectedSubject")}
          </p>
        )}
    </ReviewSection>
  );
}

// How the two readings differ, where that can be told.
function ReadingNote({
  field,
  read,
}: Readonly<{
  field: string;
  read: { mrz: string; printed: string };
}>): React.JSX.Element | null {
  const { t } = useTranslation();
  const { relation, missing } = compareReadings(read.mrz, read.printed);
  if (relation === "same" && read.mrz !== read.printed) {
    return <>{t("identityProofing.reviews.check.findings.same")}</>;
  }
  if (relation === "different" || relation === "same" || missing === "") {
    return null;
  }
  return (
    <>
      {t(`identityProofing.reviews.check.findings.${relation}`, { missing })}
      {relation === "mrzShorter" &&
        NAME_FIELDS.has(field) &&
        ` ${t("identityProofing.reviews.check.findings.longName")}`}
    </>
  );
}

function Finding({
  title,
  problems,
  values = [],
  note,
  onceApproved,
}: Readonly<{
  title: string;
  problems: string[];
  values?: { label: string; value: string }[];
  note?: React.ReactNode;
  onceApproved?: string;
}>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <li className="flex flex-col gap-2 py-3.5 text-[13.5px]">
      <div>
        <h3 className="font-semibold first-letter:uppercase">{title}</h3>
        {problems.map((problem) => (
          <p key={problem}>{problem}</p>
        ))}
      </div>
      {values.length > 0 && (
        <dl className="bg-surface-2 rounded-yivi grid gap-x-4 gap-y-1 px-3.5 py-3 sm:grid-cols-[13rem_1fr]">
          {values.map(({ label, value }) => (
            <React.Fragment key={label}>
              <dt className="text-ink-soft">{label}</dt>
              <dd className="font-semibold wrap-anywhere">{value}</dd>
            </React.Fragment>
          ))}
        </dl>
      )}
      <p className={`${REVIEW_HINT} empty:hidden`}>{note}</p>
      {onceApproved !== undefined && (
        <p>
          {t("identityProofing.reviews.check.findings.onceApproved", {
            value: onceApproved,
          })}
        </p>
      )}
    </li>
  );
}

// The photos the flow captured, blurred until revealed: the reviewer compares
// the face and the document themselves.
export function PhotosSection({
  result,
}: Readonly<{ result: ProofingResult }>): React.JSX.Element | null {
  const { t } = useTranslation();
  if (
    !result.photo &&
    !result.referencePhoto &&
    !result.selfie &&
    !result.documentImage &&
    !result.documentImageBack
  ) {
    return null;
  }
  return (
    <ReviewSection
      id="check-review-photos"
      title={t("identityProofing.reviews.check.photosTitle")}
    >
      <IdentityPhotos result={result} />
    </ReviewSection>
  );
}
