import { Link } from "react-router";
import type { TFunction } from "i18next";
import { useTranslation } from "react-i18next";
import {
  useMandateAuthorityQuery,
  useMyMandatesQuery,
} from "../api/mandates.queries";
import {
  useClaimRepresentationMutation,
  useRepresentationsQuery,
} from "../api/wallet.queries";
import { errorCode } from "../lib/api-error";
import { useDateFormatter } from "../lib/format-when";
import {
  mandateScopeLabel,
  mandateStatusLabel,
  mandateStatusTone,
  mandateTypeLabel,
} from "../lib/mandate";
import {
  claimableRepresentations,
  currentMandates,
  myAuthorityShows,
} from "../lib/my-authority";
import { Button, Card, Tag } from "../ui";
import * as React from "react";

function claimError(error: Error, t: TFunction): string {
  switch (errorCode(error)) {
    case "representation_mismatch":
      return t("myAuthority.errors.mismatch");
    case "identity_not_verified":
      return t("myAuthority.errors.notVerified");
    case "representation_claimed":
      return t("myAuthority.errors.claimed");
    default:
      return t("myAuthority.errors.other", { message: error.message });
  }
}

// What the caller may do for the organization: their place in the KVK register,
// the mandates they hold, and a way to claim a director's place that is theirs.
export function MyAuthorityCard({
  slug,
}: Readonly<{
  slug: string;
}>): React.JSX.Element | null {
  const { t } = useTranslation();
  const formatDate = useDateFormatter();
  const authority = useMandateAuthorityQuery(slug);
  const mine = useMyMandatesQuery(slug);
  const reps = useRepresentationsQuery(slug);
  const claim = useClaimRepresentationMutation(slug);

  if (!authority.data || !mine.data || !reps.data) return null;
  const current = currentMandates(mine.data);
  const claimable = claimableRepresentations(reps.data, authority.data);
  if (!myAuthorityShows(authority.data, current, claimable)) return null;

  return (
    <Card className="flex flex-col gap-4 p-6">
      <div className="flex items-start justify-between gap-4">
        <div>
          <h2 className="text-[16px] font-semibold">
            {t("myAuthority.heading")}
          </h2>
          {authority.data.legalRepresentative && (
            <p className="text-ink-soft mt-1 text-[13px]">
              {t("myAuthority.director")}
            </p>
          )}
        </div>
        {authority.data.mayGrant && (
          <Link
            to={`/${slug}/settings?tab=mandates`}
            className="text-link shrink-0 text-[13px] underline"
          >
            {t("myAuthority.manage")}
          </Link>
        )}
      </div>

      {current.length > 0 && (
        <ul className="flex flex-col gap-2">
          {current.map((mandate) => (
            <li
              key={mandate.id}
              className="border-line flex flex-wrap items-center gap-x-3 gap-y-1 rounded-md border px-3 py-2 text-[13px]"
            >
              <span className="text-ink font-medium">
                {mandateTypeLabel(mandate.type, t)}
              </span>
              <span className="text-ink-soft">
                {mandateScopeLabel(mandate, t)}
              </span>
              <span className="text-ink-soft">
                {mandate.validUntil === null
                  ? t("mandates.validityFrom", {
                      from: formatDate(mandate.validFrom),
                    })
                  : t("mandates.validityRange", {
                      from: formatDate(mandate.validFrom),
                      until: formatDate(mandate.validUntil),
                    })}
              </span>
              {mandate.grantorName !== null && (
                <span className="text-ink-soft">
                  {t("myAuthority.grantedBy", { name: mandate.grantorName })}
                </span>
              )}
              <Tag tone={mandateStatusTone(mandate.status)} dot>
                {mandateStatusLabel(mandate.status, t)}
              </Tag>
            </li>
          ))}
        </ul>
      )}

      {claimable.length > 0 && (
        <div className="flex flex-col gap-2">
          <p className="text-ink-soft text-[13px]">
            {t("myAuthority.claimIntro")}
          </p>
          <ul className="flex flex-col gap-2">
            {claimable.map((rep) => (
              <li
                key={rep.id}
                className="border-line flex items-center justify-between gap-3 rounded-md border px-3 py-2 text-[13px]"
              >
                <span className="text-ink">{`${rep.givenNames} ${rep.familyName}`}</span>
                <Button
                  size="sm"
                  variant="secondary"
                  disabled={claim.isPending}
                  onClick={() => claim.mutate(rep.id)}
                >
                  {t("myAuthority.claim")}
                </Button>
              </li>
            ))}
          </ul>
          {claim.isError && (
            <p role="alert" className="text-error text-[13px]">
              {claimError(claim.error, t)}
            </p>
          )}
        </div>
      )}
    </Card>
  );
}
