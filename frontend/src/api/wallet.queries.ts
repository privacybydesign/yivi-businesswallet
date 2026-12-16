import type { UseMutationResult, UseQueryResult } from "@tanstack/react-query";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { Representation, WalletEnrollment } from "./wallet";
import {
  claimRepresentation,
  enrollWallet,
  getRepresentations,
} from "./wallet";
import { mandatesQueryKey } from "./mandates.queries";
import { invalidateOrganizationLists } from "./organization.queries";

// useEnrollWalletMutation registers a wallet (organization) for a KVK number under
// a chosen slug. Errors are handled inline by the enrollment screen (e.g. the
// not-a-representative 403), so the global error toast is suppressed.
export function useEnrollWalletMutation(): UseMutationResult<
  WalletEnrollment,
  Error,
  { kvkNumber: string; slug: string; legalName: string }
> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input) => enrollWallet(input),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      // A new org changed the user's memberships; refresh the org lists.
      void invalidateOrganizationLists(queryClient);
    },
  });
}

export function representationsQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug, "representations"];
}

export function useRepresentationsQuery(
  slug: string,
): UseQueryResult<Representation[], Error> {
  return useQuery({
    queryKey: representationsQueryKey(slug),
    queryFn: ({ signal }) => getRepresentations(slug, signal),
    enabled: slug !== "",
  });
}

// A claim makes the caller a legal representative, which changes their authority
// (under mandatesQueryKey). Refusals are explained inline, so no global toast.
export function useClaimRepresentationMutation(
  slug: string,
): UseMutationResult<void, Error, string> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id) => claimRepresentation(slug, id),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: representationsQueryKey(slug),
      });
      void queryClient.invalidateQueries({ queryKey: mandatesQueryKey(slug) });
    },
  });
}
