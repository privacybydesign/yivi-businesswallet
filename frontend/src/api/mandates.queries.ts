import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { UseMutationResult, UseQueryResult } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import type {
  GrantMandateInput,
  Mandate,
  MandateAuthority,
  RevokeMandateInput,
} from "./mandates";
import {
  getMandateAuthority,
  getMandates,
  getMyMandates,
  grantMandate,
  revokeMandate,
} from "./mandates";
import { issuedAttestationsQueryKey } from "./attestations.queries";
import { organizationAuditEventsQueryKey } from "./organization.queries";
import { toast } from "../lib/toast";

export function mandatesQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug, "mandates"];
}

export function mandateAuthorityQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug, "mandates", "authority"];
}

export function useMandatesQuery(
  slug: string,
  enabled = true,
): UseQueryResult<Mandate[], Error> {
  return useQuery({
    queryKey: mandatesQueryKey(slug),
    queryFn: ({ signal }) => getMandates(slug, signal),
    enabled: enabled && slug !== "",
  });
}

// Under mandatesQueryKey, so every register write refetches it too.
export function useMyMandatesQuery(
  slug: string,
): UseQueryResult<Mandate[], Error> {
  return useQuery({
    queryKey: [...mandatesQueryKey(slug), "mine"],
    queryFn: ({ signal }) => getMyMandates(slug, signal),
    enabled: slug !== "",
  });
}

export function useMandateAuthorityQuery(
  slug: string,
  enabled = true,
): UseQueryResult<MandateAuthority, Error> {
  return useQuery({
    queryKey: mandateAuthorityQueryKey(slug),
    queryFn: ({ signal }) => getMandateAuthority(slug, signal),
    enabled: enabled && slug !== "",
  });
}

// A grant or a revocation can change the caller's own basis of authority — a
// full mandate granted onward, or their own revoked — so the authority behind the
// action buttons is refetched alongside the register. A revocation also withdraws
// the mandate's EU-PoAs, which the issued list carries.
export function mandateWriteKeys(slug: string): readonly (readonly string[])[] {
  return [
    mandatesQueryKey(slug),
    mandateAuthorityQueryKey(slug),
    organizationAuditEventsQueryKey(slug),
    issuedAttestationsQueryKey(slug),
  ];
}

function useMandateWriteSettled(slug: string): () => void {
  const queryClient = useQueryClient();
  return () => {
    for (const queryKey of mandateWriteKeys(slug)) {
      void queryClient.invalidateQueries({ queryKey });
    }
  };
}

export function useGrantMandateMutation(
  slug: string,
): UseMutationResult<Mandate, Error, GrantMandateInput> {
  const { t } = useTranslation();
  const settled = useMandateWriteSettled(slug);
  return useMutation({
    mutationFn: (input) => grantMandate(slug, input),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.mandateGranted"));
      settled();
    },
  });
}

export function useRevokeMandateMutation(
  slug: string,
): UseMutationResult<
  Mandate[],
  Error,
  { mandateId: string } & RevokeMandateInput
> {
  const { t } = useTranslation();
  const settled = useMandateWriteSettled(slug);
  return useMutation({
    mutationFn: ({ mandateId, ...input }) =>
      revokeMandate(slug, mandateId, input),
    meta: { suppressErrorToast: true },
    onSuccess: (reached, variables) => {
      // An effective-dated revocation has not ended anything yet: the mandates
      // stay active until the date and expire on their own.
      toast.success(
        variables.effectiveAt === undefined
          ? t("toasts.mandateRevoked", { count: reached.length })
          : t("toasts.mandateRevocationScheduled", { count: reached.length }),
      );
      settled();
    },
  });
}
