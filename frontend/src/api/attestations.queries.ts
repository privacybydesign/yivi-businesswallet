import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { UseMutationResult, UseQueryResult } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import {
  acceptCredentialOffer,
  cancelIssuedAttestation,
  createAttestationKey,
  createAttestationSchema,
  createAttestationTemplate,
  deleteAttestationSchema,
  deleteAttestationTemplate,
  declineCredentialOffer,
  deleteHeldAttestation,
  getAttestationClaim,
  getAttestationKeys,
  getAttestationRulebooks,
  getRulebookRecipient,
  importAttestationRulebook,
  getAttestationSchemaIssuerConfig,
  getAttestationSchemas,
  getAttestationTemplates,
  getCredentialOffers,
  getHeldAttestations,
  getHeldAttestationClaims,
  getHeldAttestationHistory,
  recheckHeldAttestation,
  getIssuedAttestation,
  getIssuedAttestations,
  getOnboardingAttestations,
  issueAttestation,
  setOnboardingAttestations,
  revokeAttestationKey,
  revokeIssuedAttestation,
  suspendAttestationKey,
  updateAttestationSchema,
  updateAttestationTemplate,
  uploadAttestationSchemaLogo,
} from "./attestations";
import type {
  AttestationClaim,
  AttestationIssuerConfig,
  AttestationKey,
  AttestationKeyInput,
  AttestationRulebook,
  RulebookRecipient,
  AttestationSchema,
  AttestationSchemaInput,
  AttestationSchemaUpdate,
  SchemaLogoChange,
  AttestationTemplate,
  AttestationTemplateInput,
  AttestationTemplateUpdate,
  CredentialOffer,
  HeldAttestation,
  HeldAttestationClaims,
  IssuedAttestation,
  IssueAttestationInput,
  IssueResult,
  OnboardingAttestation,
} from "./attestations";
import type { AuditEvent } from "./organization";
import { useOrgStreamConnected } from "./org-events";
import { errorCode } from "../lib/api-error";
import { toast } from "../lib/toast";

// The ledger reconciles status on read, so an offered attestation is re-fetched
// on this interval until the recipient claims it.
const OFFERED_POLL_INTERVAL_MS = 2000;
const OFFERED_STATUS = "offered";

export function attestationSchemasQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug, "attestations", "schemas"];
}

export function attestationSchemaIssuerConfigQueryKey(
  slug: string,
  schemaId: string,
): readonly string[] {
  return [
    "organizations",
    "detail",
    slug,
    "attestations",
    "schemas",
    schemaId,
    "issuer-config",
  ];
}

export function attestationRulebooksQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug, "attestations", "rulebooks"];
}

export function attestationTemplatesQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug, "attestations", "templates"];
}

export function attestationKeysQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug, "attestations", "keys"];
}

export function onboardingAttestationsQueryKey(
  slug: string,
): readonly string[] {
  return ["organizations", "detail", slug, "attestations", "onboarding"];
}

export function issuedAttestationsQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug, "attestations", "issued"];
}

export function issuedAttestationQueryKey(
  slug: string,
  issuedId: string,
): readonly string[] {
  return ["organizations", "detail", slug, "attestations", "issued", issuedId];
}

// What an attestations event re-reads: the issued ledger (list and each
// detail), the incoming offers, and the wallet an accepted offer lands in.
// Schemas, templates and keys only change by the reader's own hand.
export function attestationReads(
  slug: string,
): (query: { queryKey: readonly unknown[] }) => boolean {
  const prefixes = [
    issuedAttestationsQueryKey(slug),
    credentialOffersQueryKey(slug),
    heldAttestationsBaseQueryKey(slug),
    rulebookRecipientsQueryKey(slug),
  ];
  return ({ queryKey }) =>
    prefixes.some((prefix) => prefix.every((part, i) => queryKey[i] === part));
}

export function attestationClaimQueryKey(token: string): readonly string[] {
  return ["attestations", "claim", token];
}

// The held list and each held credential's reads, in every language.
function heldAttestationsBaseQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug, "attestations", "held"];
}

export function heldAttestationsQueryKey(
  slug: string,
  lang: string,
): readonly string[] {
  return [...heldAttestationsBaseQueryKey(slug), lang];
}

export function credentialOffersQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug, "attestations", "offers"];
}

// One held credential's detail in every language it was read in: the prefix
// of heldAttestationClaimsQueryKey.
export function heldClaimsBaseQueryKey(
  slug: string,
  heldId: string,
): readonly string[] {
  return ["organizations", "detail", slug, "attestations", "held", heldId];
}

export function heldAttestationClaimsQueryKey(
  slug: string,
  heldId: string,
  lang: string,
): readonly string[] {
  return [...heldClaimsBaseQueryKey(slug, heldId), lang];
}

// Public claim polling: re-fetches while the attestation is still offered so the
// page flips to a success state once the recipient claims it.
export function useAttestationClaimQuery(
  token: string,
): UseQueryResult<AttestationClaim, Error> {
  return useQuery({
    queryKey: attestationClaimQueryKey(token),
    queryFn: ({ signal }) => getAttestationClaim(token, signal),
    enabled: token !== "",
    refetchInterval: (query) =>
      query.state.data?.status === OFFERED_STATUS
        ? OFFERED_POLL_INTERVAL_MS
        : false,
  });
}

export function useAttestationSchemasQuery(
  slug: string,
  enabled = true,
): UseQueryResult<AttestationSchema[], Error> {
  return useQuery({
    queryKey: attestationSchemasQueryKey(slug),
    queryFn: ({ signal }) => getAttestationSchemas(slug, signal),
    enabled: enabled && slug !== "",
  });
}

// Fetches the Veramo issuer GitOps config generated from a schema (metadata
// fragment + VCT document). Fetched on demand — the schema editor enables it when
// the operator opens the "issuer config" section.
export function useAttestationSchemaIssuerConfigQuery(
  slug: string,
  schemaId: string,
  enabled = true,
): UseQueryResult<AttestationIssuerConfig, Error> {
  return useQuery({
    queryKey: attestationSchemaIssuerConfigQueryKey(slug, schemaId),
    queryFn: ({ signal }) =>
      getAttestationSchemaIssuerConfig(slug, schemaId, signal),
    enabled: enabled && slug !== "" && schemaId !== "",
  });
}

export function useAttestationTemplatesQuery(
  slug: string,
  enabled = true,
): UseQueryResult<AttestationTemplate[], Error> {
  return useQuery({
    queryKey: attestationTemplatesQueryKey(slug),
    queryFn: ({ signal }) => getAttestationTemplates(slug, signal),
    enabled: enabled && slug !== "",
  });
}

export function useOnboardingAttestationsQuery(
  slug: string,
  enabled = true,
): UseQueryResult<OnboardingAttestation[], Error> {
  return useQuery({
    queryKey: onboardingAttestationsQueryKey(slug),
    queryFn: ({ signal }) => getOnboardingAttestations(slug, signal),
    enabled: enabled && slug !== "",
  });
}

export function useSetOnboardingAttestationsMutation(
  slug: string,
): UseMutationResult<
  OnboardingAttestation[],
  Error,
  { templateIds: string[] }
> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ templateIds }) =>
      setOnboardingAttestations(slug, templateIds),
    meta: { suppressErrorToast: true },
    onSuccess: (set) => {
      toast.success(t("toasts.onboardingAttestationsUpdated"));
      queryClient.setQueryData(onboardingAttestationsQueryKey(slug), set);
    },
  });
}

export function useAttestationKeysQuery(
  slug: string,
  enabled = true,
): UseQueryResult<AttestationKey[], Error> {
  return useQuery({
    queryKey: attestationKeysQueryKey(slug),
    queryFn: ({ signal }) => getAttestationKeys(slug, signal),
    enabled: enabled && slug !== "",
  });
}

export function useIssuedAttestationsQuery(
  slug: string,
  enabled = true,
): UseQueryResult<IssuedAttestation[], Error> {
  return useQuery({
    queryKey: issuedAttestationsQueryKey(slug),
    queryFn: ({ signal }) => getIssuedAttestations(slug, signal),
    enabled: enabled && slug !== "",
  });
}

export function useIssuedAttestationQuery(
  slug: string,
  issuedId: string,
  enabled = true,
): UseQueryResult<IssuedAttestation, Error> {
  const streaming = useOrgStreamConnected(slug);
  return useQuery({
    queryKey: issuedAttestationQueryKey(slug, issuedId),
    queryFn: ({ signal }) => getIssuedAttestation(slug, issuedId, signal),
    enabled: enabled && slug !== "" && issuedId !== "",
    // Kept while the stream is up for an issuer that cannot say an offer was
    // claimed (Veramo), so this read is what asks it. The EU issuer reports
    // it, which arrives as an event.
    refetchInterval: (query) =>
      query.state.data?.status === OFFERED_STATUS &&
      (query.state.data.claimReported !== true || !streaming)
        ? OFFERED_POLL_INTERVAL_MS
        : false,
  });
}

export function useAttestationRulebooksQuery(
  slug: string,
  enabled = true,
): UseQueryResult<AttestationRulebook[], Error> {
  return useQuery({
    queryKey: attestationRulebooksQueryKey(slug),
    queryFn: ({ signal }) => getAttestationRulebooks(slug, signal),
    enabled: enabled && slug !== "",
    staleTime: Infinity,
  });
}

// What a recipient organization shared for the issue form. The answer arrives
// as an "attestations" event (attestationReads), so nothing polls for it.
export function rulebookRecipientQueryKey(
  slug: string,
  rulebookId: string | undefined,
  address: string,
): readonly unknown[] {
  return [...rulebookRecipientsQueryKey(slug), rulebookId, address];
}

function rulebookRecipientsQueryKey(slug: string): readonly string[] {
  return [...attestationRulebooksQueryKey(slug), "recipient"];
}

export function useRulebookRecipientQuery(
  slug: string,
  rulebookId: string | undefined,
  address: string,
): UseQueryResult<RulebookRecipient, Error> {
  return useQuery({
    queryKey: rulebookRecipientQueryKey(slug, rulebookId, address),
    queryFn: ({ signal }) =>
      getRulebookRecipient(slug, rulebookId ?? "", address, signal),
    enabled: slug !== "" && rulebookId !== undefined && address !== "",
  });
}

// Imports a WE BUILD rulebook as a schema plus nothing else: the admin makes a
// template for it like for any schema.
export function useImportAttestationRulebookMutation(
  slug: string,
): UseMutationResult<AttestationSchema, Error, string> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (rulebookId) => importAttestationRulebook(slug, rulebookId),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.attestationRulebookImported"));
      void queryClient.invalidateQueries({
        queryKey: attestationSchemasQueryKey(slug),
      });
    },
  });
}

export function useCreateAttestationSchemaMutation(
  slug: string,
): UseMutationResult<AttestationSchema, Error, AttestationSchemaInput> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (input) => createAttestationSchema(slug, input),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.attestationSchemaCreated"));
      void queryClient.invalidateQueries({
        queryKey: attestationSchemasQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: attestationTemplatesQueryKey(slug),
      });
    },
  });
}

export function useUpdateAttestationSchemaMutation(
  slug: string,
): UseMutationResult<
  AttestationSchema,
  Error,
  { schemaId: string; input: AttestationSchemaUpdate }
> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ schemaId, input }) =>
      updateAttestationSchema(slug, schemaId, input),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.attestationSchemaUpdated"));
      void queryClient.invalidateQueries({
        queryKey: attestationSchemasQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: attestationTemplatesQueryKey(slug),
      });
    },
  });
}

// Uploads or clears a schema's credential image. The parent schema mutation
// already toasts on save, so this one is silent — it only refreshes the schemas
// query and the schema's issuer config so the preview reflects the new image.
export function useUploadAttestationSchemaLogoMutation(
  slug: string,
): UseMutationResult<
  AttestationSchema,
  Error,
  { schemaId: string; change: Exclude<SchemaLogoChange, "keep"> }
> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ schemaId, change }) =>
      uploadAttestationSchemaLogo(slug, schemaId, change),
    meta: { suppressErrorToast: true },
    onSuccess: (_data, { schemaId }) => {
      void queryClient.invalidateQueries({
        queryKey: attestationSchemasQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: attestationSchemaIssuerConfigQueryKey(slug, schemaId),
      });
    },
  });
}

export function useDeleteAttestationSchemaMutation(
  slug: string,
): UseMutationResult<void, Error, { schemaId: string }> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ schemaId }) => deleteAttestationSchema(slug, schemaId),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.attestationSchemaDeleted"));
      void queryClient.invalidateQueries({
        queryKey: attestationSchemasQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: attestationTemplatesQueryKey(slug),
      });
    },
  });
}

export function useCreateAttestationTemplateMutation(
  slug: string,
): UseMutationResult<AttestationTemplate, Error, AttestationTemplateInput> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (input) => createAttestationTemplate(slug, input),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.attestationTemplateCreated"));
      void queryClient.invalidateQueries({
        queryKey: attestationTemplatesQueryKey(slug),
      });
    },
  });
}

export function useUpdateAttestationTemplateMutation(
  slug: string,
): UseMutationResult<
  AttestationTemplate,
  Error,
  { templateId: string; input: AttestationTemplateUpdate }
> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ templateId, input }) =>
      updateAttestationTemplate(slug, templateId, input),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.attestationTemplateUpdated"));
      void queryClient.invalidateQueries({
        queryKey: attestationTemplatesQueryKey(slug),
      });
    },
  });
}

export function useDeleteAttestationTemplateMutation(
  slug: string,
): UseMutationResult<void, Error, { templateId: string }> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ templateId }) => deleteAttestationTemplate(slug, templateId),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.attestationTemplateDeleted"));
      void queryClient.invalidateQueries({
        queryKey: attestationTemplatesQueryKey(slug),
      });
    },
  });
}

export function useCreateAttestationKeyMutation(
  slug: string,
): UseMutationResult<AttestationKey, Error, AttestationKeyInput> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (input) => createAttestationKey(slug, input),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.attestationKeyCreated"));
      void queryClient.invalidateQueries({
        queryKey: attestationKeysQueryKey(slug),
      });
    },
  });
}

export function useSuspendAttestationKeyMutation(
  slug: string,
): UseMutationResult<AttestationKey, Error, { keyId: string }> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ keyId }) => suspendAttestationKey(slug, keyId),
    onSuccess: () => {
      toast.success(t("toasts.attestationKeySuspended"));
      void queryClient.invalidateQueries({
        queryKey: attestationKeysQueryKey(slug),
      });
    },
  });
}

export function useRevokeAttestationKeyMutation(
  slug: string,
): UseMutationResult<AttestationKey, Error, { keyId: string }> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ keyId }) => revokeAttestationKey(slug, keyId),
    onSuccess: () => {
      toast.success(t("toasts.attestationKeyRevoked"));
      void queryClient.invalidateQueries({
        queryKey: attestationKeysQueryKey(slug),
      });
    },
  });
}

export function useIssueAttestationMutation(
  slug: string,
): UseMutationResult<IssueResult, Error, IssueAttestationInput> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (input) => issueAttestation(slug, input),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.attestationIssued"));
      void queryClient.invalidateQueries({
        queryKey: issuedAttestationsQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: attestationTemplatesQueryKey(slug),
      });
    },
  });
}

export function useRevokeIssuedAttestationMutation(
  slug: string,
): UseMutationResult<
  IssuedAttestation,
  Error,
  { issuedId: string; reason: string }
> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ issuedId, reason }) =>
      revokeIssuedAttestation(slug, issuedId, reason),
    meta: { suppressErrorToast: true },
    onSuccess: (_data, { issuedId }) => {
      toast.success(t("toasts.attestationRevoked"));
      void queryClient.invalidateQueries({
        queryKey: issuedAttestationsQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: issuedAttestationQueryKey(slug, issuedId),
      });
    },
  });
}

export function useCancelIssuedAttestationMutation(
  slug: string,
): UseMutationResult<IssuedAttestation, Error, { issuedId: string }> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ issuedId }) => cancelIssuedAttestation(slug, issuedId),
    meta: { suppressErrorToast: true },
    onSuccess: (_data, { issuedId }) => {
      toast.success(t("toasts.attestationOfferCancelled"));
      void queryClient.invalidateQueries({
        queryKey: issuedAttestationsQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: issuedAttestationQueryKey(slug, issuedId),
      });
    },
  });
}

export function useHeldAttestationsQuery(
  slug: string,
  enabled = true,
): UseQueryResult<HeldAttestation[], Error> {
  const { i18n } = useTranslation();
  const lang = i18n.language;
  return useQuery({
    queryKey: heldAttestationsQueryKey(slug, lang),
    queryFn: ({ signal }) => getHeldAttestations(slug, lang, signal),
    enabled: enabled && slug !== "",
  });
}

// Fetches a held credential's disclosed attributes on demand — the Wallet tab
// enables it when the user opens a credential's detail view.
export function useHeldAttestationClaimsQuery(
  slug: string,
  heldId: string,
  enabled = true,
): UseQueryResult<HeldAttestationClaims, Error> {
  const { i18n } = useTranslation();
  const lang = i18n.language;
  return useQuery({
    queryKey: heldAttestationClaimsQueryKey(slug, heldId, lang),
    queryFn: ({ signal }) =>
      getHeldAttestationClaims(slug, heldId, lang, signal),
    enabled: enabled && slug !== "" && heldId !== "",
  });
}

export function useDeleteHeldAttestationMutation(
  slug: string,
): UseMutationResult<void, Error, { heldId: string }> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ heldId }) => deleteHeldAttestation(slug, heldId),
    onSuccess: () => {
      toast.success(t("toasts.attestationHeldDeleted"));
      // Prefix match (no language) invalidates the held list across every cached
      // language, not just the active one.
      void queryClient.invalidateQueries({
        queryKey: ["organizations", "detail", slug, "attestations", "held"],
      });
    },
  });
}

// The offers awaiting a decision. Deciding one changes the wallet, so both this
// list and the held list are invalidated after an accept.
export function useCredentialOffersQuery(
  slug: string,
  enabled = true,
): UseQueryResult<CredentialOffer[], Error> {
  return useQuery({
    queryKey: credentialOffersQueryKey(slug),
    queryFn: ({ signal }) => getCredentialOffers(slug, signal),
    enabled: enabled && slug !== "",
  });
}

// OFFER_USED is the backend's code for an offer the issuer no longer accepts.
const OFFER_USED = "offer_used";

export function useAcceptCredentialOfferMutation(
  slug: string,
): UseMutationResult<void, Error, { offerId: string }> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: async ({ offerId }) => {
      await acceptCredentialOffer(slug, offerId);
    },
    meta: { suppressErrorToast: true },
    onError: (error) => {
      if (errorCode(error) !== OFFER_USED) {
        toast.error(t("toasts.error"));
        return;
      }
      // The backend closed the offer, so it leaves the list.
      toast.error(t("toasts.credentialOfferUsed"));
      void queryClient.invalidateQueries({
        queryKey: credentialOffersQueryKey(slug),
      });
    },
    onSuccess: () => {
      toast.success(t("toasts.credentialOfferAccepted"));
      void queryClient.invalidateQueries({
        queryKey: credentialOffersQueryKey(slug),
      });
      // Prefix match (no language) invalidates the held list across every cached
      // language, not just the active one.
      void queryClient.invalidateQueries({
        queryKey: ["organizations", "detail", slug, "attestations", "held"],
      });
    },
  });
}

export function useDeclineCredentialOfferMutation(
  slug: string,
): UseMutationResult<void, Error, { offerId: string }> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ offerId }) => declineCredentialOffer(slug, offerId),
    onSuccess: () => {
      toast.success(t("toasts.credentialOfferDeclined"));
      void queryClient.invalidateQueries({
        queryKey: credentialOffersQueryKey(slug),
      });
    },
  });
}

export function useHeldHistoryQuery(
  slug: string,
  heldId: string,
): UseQueryResult<AuditEvent[], Error> {
  return useQuery({
    queryKey: [
      "organizations",
      "detail",
      slug,
      "attestations",
      "held",
      heldId,
      "history",
    ],
    queryFn: ({ signal }) => getHeldAttestationHistory(slug, heldId, signal),
    enabled: slug !== "" && heldId !== "",
  });
}

// A re-check can move any credential's state, so the whole wallet is re-read;
// the toast speaks for the credential it was asked for.
export function useRecheckHeldMutation(
  slug: string,
  heldId: string,
): UseMutationResult<boolean, Error, void> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: () => recheckHeldAttestation(slug, heldId),
    onSuccess: (changed) => {
      toast.success(
        changed
          ? t("toasts.attestationHeldRechecked")
          : t("toasts.attestationHeldRecheckedSame"),
      );
      void queryClient.invalidateQueries({
        queryKey: ["organizations", "detail", slug, "attestations", "held"],
      });
    },
  });
}
