import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { UseMutationResult, UseQueryResult } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import type { EuPoaOutcome, EuPoaPrefill, IssueEuPoaInput } from "./eu-poa";
import { getEuPoaPrefill, issueEuPoa } from "./eu-poa";
import { issuedAttestationsQueryKey } from "./attestations.queries";
import { mandatesQueryKey } from "./mandates.queries";
import { organizationAuditEventsQueryKey } from "./organization.queries";
import { toast } from "../lib/toast";

export function euPoaPrefillQueryKey(
  slug: string,
  mandateId: string,
): readonly string[] {
  return [...mandatesQueryKey(slug), mandateId, "eu-poa", "prefill"];
}

export function useEuPoaPrefillQuery(
  slug: string,
  mandateId: string,
): UseQueryResult<EuPoaPrefill, Error> {
  return useQuery({
    queryKey: euPoaPrefillQueryKey(slug, mandateId),
    queryFn: ({ signal }) => getEuPoaPrefill(slug, mandateId, signal),
    enabled: slug !== "" && mandateId !== "",
  });
}

export function useIssueEuPoaMutation(
  slug: string,
  mandateId: string,
): UseMutationResult<EuPoaOutcome, Error, IssueEuPoaInput> {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input) => issueEuPoa(slug, mandateId, input),
    meta: { suppressErrorToast: true },
    onSuccess: (outcome) => {
      toast.success(t("toasts.euPoaIssued", { count: outcome.issued.length }));
      void queryClient.invalidateQueries({
        queryKey: issuedAttestationsQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
    },
  });
}
