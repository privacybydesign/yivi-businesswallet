import { useEffect } from "react";
import {
  keepPreviousData,
  skipToken,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import type {
  UseMutationResult,
  UseQueryOptions,
  UseQueryResult,
} from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { useEventStream } from "./event-stream";
import { useOrgStreamConnected } from "./org-events";
import { DEFAULT_LANGUAGE, isSupportedLanguage } from "../i18n/language";
import {
  previewBrandingMail,
  type BrandingMailPreview,
  type BrandingMailPreviewInput,
  createProofingBrand,
  deleteProofingBrand,
  getProofingBrands,
  updateProofingBrand,
  type ProofingBrand,
  type ProofingBrandInput,
  activateProofingFlowVersion,
  checkReviewLinkSeals,
  decideReviewLinkItem,
  getReviewLink,
  createProofingFlow,
  checkProofingFlow,
  createProofingFlowVersion,
  createProofingRequest,
  getProofingSettings,
  getProofingFlowVersions,
  getProofingFlows,
  getProofingOverview,
  getClosedReviews,
  getProofingRequests,
  getProofingStats,
  setProofingFlowSelection,
  updateProofingSettings,
  createProofingApiKey,
  getProofingApiKeys,
  getProofingWebhook,
  getProofingWebhookDeliveries,
  removeProofingWebhook,
  getProofingApiKeySecret,
  revokeProofingApiKey,
  rotateProofingWebhookSecret,
  saveProofingBranding,
  saveProofingWebhook,
  sendProofingWebhookTest,
  getProofingRequestEvents,
  getProofingRequest,
  getProofingApp,
  getHostedProofing,
  decideReviewItem,
  checkSealsAgain,
  getReviewItemCounts,
  decideProofingReview,
  getProofingDataMatches,
  getDataRequestFlows,
  getHostedProofingStatus,
  startHostedProofing,
  declineHostedProofing,
  getProofingFlowBrand,
  getProofingFlowHosted,
  saveProofingFlowBrand,
  saveProofingFlowHosted,
  saveProofingFlowDiplomas,
  saveProofingFlowAddress,
  saveProofingFlowEmployment,
  saveProofingFlowVog,
  getProofingPause,
  listProofingPauses,
  setPlatformProofingPause,
  getProofingRequestResult,
  hostedEventsUrl,
  getProofingYiviDisclosure,
  newProofingClaimLink,
  chooseProofingMethod,
  startProofingYivi,
  startProofingDocumentScan,
  finishProofingDocumentScan,
  getOwnDocumentScan,
  uploadOwnDocumentScan,
  submitProofingAddress,
  lookUpAddress,
  uploadProofingDocuments,
  type AddressReviewInput,
  type ReviewLinkPage,
  type ReviewTarget,
  type ReviewItemCounts,
  type StepReviewKind,
  type ProofingSettings,
  type ProofingSettingsUpdate,
  type ProofingFlow,
  type ProofingFlowSelection,
  type OwnDocumentScan,
  type ProofingFlowCheck,
  type ProofingFlowSpec,
  type ProofingRequest,
  type ProofingRequestInput,
  type ProofingSent,
  type ProofingStats,
  type CreatedProofingApiKey,
  type ProofingApiKey,
  type ProofingBrandingInput,
  type ProofingWebhook,
  type WebhookDelivery,
  type ProofingClaimLink,
  type ProofingChosenMethod,
  type ProofingAppMethod,
  type ProofingApp,
  type ProofingYiviDisclosure,
  type ProofingYiviStart,
  type ProofingDocumentScanStart,
  type ProofingProgress,
  type ProofingMethod,
  type HostedProofing,
  type HostedProgress,
  type HostedStart,
  type VerifyTarget,
  type ProofingReviewInput,
  type ProofingResult,
  type ProofingPause,
  type ProofingFlowBrand,
  type ProofingFlowHosted,
  type DiplomaMode,
  type AddressMode,
  type RegisterAddress,
  type ProofingAddressInput,
  type EmploymentMode,
  type VogMode,
  type DocumentVerdict,
  type ProofingDataMatch,
  type ProofingOverview,
} from "./identity-proofing";
import type { AuditEvent } from "./organization";
import { orgResourceQueries } from "./organization.queries";
import { toast } from "../lib/toast";
import type { AddressLookup } from "../lib/identity-proofing";
import {
  deliveriesPollInterval,
  isProofingLive,
  pollFailedForGood,
  progressPollContinues,
  requestListCapped,
  reviewPollContinues,
} from "../lib/identity-proofing";

// How often a read of live requests re-fetches. The lists and the overview do
// so only while the org's event stream is not up (useReviewStreamConnected).
const REQUESTS_POLL_INTERVAL_MS = 10_000;
// The on-screen page is watching one phone finish, so it re-reads its request
// and the Yivi disclosure much sooner.
const ON_SCREEN_POLL_INTERVAL_MS = 2_000;
// A session in review is decided by a person, or seconds later by its
// org's erasure setting, so a verify page re-reads it slowly.
const REVIEW_POLL_INTERVAL_MS = 15_000;
// A mutation whose answer carries a secret (a new API key, a webhook signing
// secret) is dropped from the cache as soon as nothing shows it, instead of
// lingering there for the default five minutes.
const SECRET_MUTATION_GC_TIME_MS = 0;
const IDENTITY_RESULT_GC_TIME_MS = 0;

export function proofingQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug, "identity-proofing"];
}

export function proofingFlowsQueryKey(slug: string): readonly string[] {
  return [...proofingQueryKey(slug), "flows"];
}

// Every request list, the org's and each member's, sits under this key, so
// invalidating it refreshes them all.
export function proofingRequestsQueryKey(slug: string): readonly string[] {
  return [...proofingQueryKey(slug), "requests"];
}

// Under the requests key: what refreshes the request lists refreshes the counts.
function proofingStatsQueryKey(slug: string): readonly string[] {
  return [...proofingRequestsQueryKey(slug), "stats"];
}

function proofingSettingsQueryKey(slug: string): readonly string[] {
  return [...proofingQueryKey(slug), "settings"];
}

export function proofingFlowVersionsQueryKey(
  slug: string,
  flowId: string,
): readonly string[] {
  return [...proofingFlowsQueryKey(slug), flowId, "versions"];
}

export function useProofingFlowsQuery(
  slug: string,
  enabled = true,
): UseQueryResult<ProofingFlow[], Error> {
  return useQuery({
    queryKey: proofingFlowsQueryKey(slug),
    queryFn: ({ signal }) => getProofingFlows(slug, signal),
    enabled: enabled && slug !== "",
  });
}

// See my data and Delete my data: admin-only, so only read when an admin
// picks one.
export function useDataRequestFlowsQuery(
  slug: string,
  enabled = true,
): UseQueryResult<ProofingFlow[], Error> {
  return useQuery({
    queryKey: [...proofingFlowsQueryKey(slug), "data-requests"],
    queryFn: ({ signal }) => getDataRequestFlows(slug, signal),
    enabled: enabled && slug !== "",
  });
}

export function useCreateProofingFlowMutation(
  slug: string,
): UseMutationResult<ProofingFlow, Error, ProofingFlowSpec> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (spec) => createProofingFlow(slug, spec),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.identityProofingFlowCreated"));
      invalidateFlow(queryClient, slug);
    },
  });
}

export function useProofingFlowVersionsQuery(
  slug: string,
  flowId: string,
  enabled: boolean,
): UseQueryResult<ProofingFlow[], Error> {
  return useQuery({
    queryKey: proofingFlowVersionsQueryKey(slug, flowId),
    queryFn: ({ signal }) => getProofingFlowVersions(slug, flowId, signal),
    enabled: enabled && slug !== "" && flowId !== "",
  });
}

function proofingFlowHostedQueryKey(
  slug: string,
  flowId: string,
): readonly string[] {
  return [...proofingFlowsQueryKey(slug), flowId, "hosted"];
}

// The service's answer on what saving spec would do. The last answer stays
// while the next one loads, so the wizard does not flicker.
// A null spec is not checked.
export function useProofingFlowCheckQuery(
  slug: string,
  flowId: string,
  spec: ProofingFlowSpec | null,
): UseQueryResult<ProofingFlowCheck, Error> {
  return useQuery({
    queryKey: [...proofingSettingsQueryKey(slug), "flowCheck", flowId, spec],
    queryFn:
      spec === null
        ? skipToken
        : ({ signal }) => checkProofingFlow(slug, flowId, spec, signal),
    enabled: slug !== "",
    placeholderData: keepPreviousData,
  });
}

export function useProofingFlowHostedQuery(
  slug: string,
  flowId: string,
): UseQueryResult<ProofingFlowHosted, Error> {
  return useQuery({
    queryKey: proofingFlowHostedQueryKey(slug, flowId),
    queryFn: ({ signal }) => getProofingFlowHosted(slug, flowId, signal),
    enabled: slug !== "" && flowId !== "",
  });
}

export function useSaveFlowHostedMutation(
  slug: string,
  flowId: string,
): UseMutationResult<ProofingFlowHosted, Error, ProofingFlowHosted> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (settings) => saveProofingFlowHosted(slug, flowId, settings),
    // The form shows a failure itself; the global toast would say it twice.
    meta: { suppressErrorToast: true },
    onSuccess: (saved) => {
      toast.success(t("toasts.identityProofingHostedSettingsSaved"));
      queryClient.setQueryData(proofingFlowHostedQueryKey(slug, flowId), saved);
    },
  });
}

function proofingFlowBrandQueryKey(
  slug: string,
  flowId: string,
): readonly string[] {
  return [...proofingFlowsQueryKey(slug), flowId, "brand"];
}

export function useProofingFlowBrandQuery(
  slug: string,
  flowId: string,
): UseQueryResult<ProofingFlowBrand, Error> {
  return useQuery({
    queryKey: proofingFlowBrandQueryKey(slug, flowId),
    queryFn: ({ signal }) => getProofingFlowBrand(slug, flowId, signal),
    enabled: slug !== "" && flowId !== "",
  });
}

export function useSaveFlowBrandMutation(
  slug: string,
  flowId: string,
): UseMutationResult<ProofingFlowBrand, Error, string | null> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (brandId) => saveProofingFlowBrand(slug, flowId, brandId),
    // The form shows a failure itself; the global toast would say it twice.
    meta: { suppressErrorToast: true },
    onSuccess: (saved) => {
      toast.success(t("toasts.identityProofingBrandingSaved"));
      queryClient.setQueryData(proofingFlowBrandQueryKey(slug, flowId), saved);
    },
  });
}

// Both change which version of a flow is active, so the flow list and the
// flow's version history are refetched.
function invalidateFlow(
  queryClient: ReturnType<typeof useQueryClient>,
  slug: string,
): void {
  void queryClient.invalidateQueries({ queryKey: proofingFlowsQueryKey(slug) });
}

// The flow lists carry each flow's diploma mode, so they are refetched.
export function useSaveFlowDiplomasMutation(
  slug: string,
): UseMutationResult<
  DiplomaMode,
  Error,
  { flowId: string; mode: DiplomaMode }
> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ flowId, mode }) =>
      saveProofingFlowDiplomas(slug, flowId, mode),
    meta: { suppressErrorToast: true },
    onSuccess: () => invalidateFlow(queryClient, slug),
  });
}

// The flow lists carry each flow's address mode, so they are refetched.
export function useSaveFlowAddressMutation(
  slug: string,
): UseMutationResult<
  AddressMode,
  Error,
  { flowId: string; mode: AddressMode }
> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ flowId, mode }) =>
      saveProofingFlowAddress(slug, flowId, mode),
    meta: { suppressErrorToast: true },
    onSuccess: () => invalidateFlow(queryClient, slug),
  });
}

// The flow lists carry each flow's employment mode, so they are refetched.
export function useSaveFlowEmploymentMutation(
  slug: string,
): UseMutationResult<
  EmploymentMode,
  Error,
  { flowId: string; mode: EmploymentMode }
> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ flowId, mode }) =>
      saveProofingFlowEmployment(slug, flowId, mode),
    meta: { suppressErrorToast: true },
    onSuccess: () => invalidateFlow(queryClient, slug),
  });
}

// The flow lists carry each flow's VOG mode, so they are refetched.
export function useSaveFlowVogMutation(
  slug: string,
): UseMutationResult<VogMode, Error, { flowId: string; mode: VogMode }> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ flowId, mode }) => saveProofingFlowVog(slug, flowId, mode),
    meta: { suppressErrorToast: true },
    onSuccess: () => invalidateFlow(queryClient, slug),
  });
}

export function useEditProofingFlowMutation(
  slug: string,
  flowId: string,
): UseMutationResult<ProofingFlow, Error, ProofingFlowSpec> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (spec) => createProofingFlowVersion(slug, flowId, spec),
    meta: { suppressErrorToast: true },
    onSuccess: (flow) => {
      toast.success(
        t("toasts.identityProofingFlowVersionSaved", { version: flow.version }),
      );
      invalidateFlow(queryClient, slug);
    },
  });
}

export function useActivateFlowMutation(
  slug: string,
  flowId: string,
): UseMutationResult<ProofingFlow, Error, number> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (version) => activateProofingFlowVersion(slug, flowId, version),
    meta: { suppressErrorToast: true },
    onSuccess: (flow) => {
      toast.success(
        t("toasts.identityProofingFlowVersionActivated", {
          version: flow.version,
        }),
      );
      invalidateFlow(queryClient, slug);
    },
  });
}

// The answer is the org's flow list as an admin sees it, so it replaces the
// cached list rather than refetching it.
export function useSetFlowSelectionMutation(
  slug: string,
): UseMutationResult<ProofingFlow[], Error, ProofingFlowSelection> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (selection) => setProofingFlowSelection(slug, selection),
    meta: { suppressErrorToast: true },
    onSuccess: (flows) => {
      toast.success(t("toasts.identityProofingFlowsSaved"));
      queryClient.setQueryData(proofingFlowsQueryKey(slug), flows);
    },
  });
}

// The sessions sent to external people, newest first: on any flow, or on the
// one flowId names, which the backend narrows to before its cap. Under the
// requests key, so everything that refreshes the org's requests refreshes
// these too.
export function useExternalRequestsQuery(
  slug: string,
  flowId = "",
  enabled = true,
): UseQueryResult<ProofingRequest[], Error> {
  const streaming = useOrgStreamConnected(slug);
  return useQuery({
    queryKey: [...proofingRequestsQueryKey(slug), "external", flowId],
    queryFn: ({ signal }) =>
      getProofingRequests(slug, { subjectKind: "external", flowId }, signal),
    enabled: enabled && slug !== "",
    refetchInterval: (query) =>
      !streaming && query.state.data?.some((r) => isProofingLive(r.status))
        ? REQUESTS_POLL_INTERVAL_MS
        : false,
  });
}

// Under the requests key, so whatever refreshes the org's requests refreshes it.
export function useProofingOverviewQuery(
  slug: string,
): UseQueryResult<ProofingOverview, Error> {
  const streaming = useOrgStreamConnected(slug);
  return useQuery({
    queryKey: [...proofingRequestsQueryKey(slug), "overview"],
    queryFn: ({ signal }) => getProofingOverview(slug, signal),
    enabled: slug !== "",
    refetchInterval: (query) =>
      !streaming && (query.state.data?.unfinished ?? 0) > 0
        ? REQUESTS_POLL_INTERVAL_MS
        : false,
  });
}

// What waits for a reviewer, and whether either read hit its cap, so a count
// of it is only a lower bound.
export interface WaitingReviews {
  requests: ProofingRequest[];
  capped: boolean;
}

// The requests held in review, the longest in review first: what waits for a
// decision. The backend caps the list after that order, so what it leaves out
// is the newest. Under the requests key, so a decision, and the review stream
// (useReviewEvents), refresh it. A request
// whose engine session ended is still held here but reads expired: the caller
// keeps the ones that still read needs_review.
export function useWaitingReviewsQuery(
  slug: string,
  options: { enabled: boolean },
): UseQueryResult<WaitingReviews, Error> {
  return useQuery({
    queryKey: [...proofingRequestsQueryKey(slug), "waiting"],
    // One read of everything that waits: the checks and data requests in
    // review, and the addresses, the Verzekeringsberichten and the diplomas
    // waiting for a reviewer.
    queryFn: async ({ signal }) => {
      const requests = await getProofingRequests(
        slug,
        { waiting: true },
        signal,
      );
      return { requests, capped: requestListCapped(requests) };
    },
    enabled: options.enabled && slug !== "",
  });
}

// How many items of each kind wait, counted by the backend, so nothing is
// capped. Under the requests key, so a decision, and the review stream
// (useReviewEvents), refresh it.
export function useReviewItemCountsQuery(
  slug: string,
  options: { enabled: boolean },
): UseQueryResult<ReviewItemCounts, Error> {
  return useQuery({
    ...reviewItemCountsQueryOptions(slug),
    enabled: options.enabled && slug !== "",
  });
}

// Shared by the hook and the route loader, so a prefetch fills the same entry.
export function reviewItemCountsQueryOptions(
  slug: string,
): UseQueryOptions<ReviewItemCounts> {
  return {
    queryKey: [...proofingRequestsQueryKey(slug), "review-counts"],
    queryFn: ({ signal }) => getReviewItemCounts(slug, signal),
  };
}

// What was closed: the sessions whose review is over and the data requests
// that ended, in one read. Under the requests key, so a decision refreshes it.
export function useClosedReviewsQuery(
  slug: string,
  options: { enabled: boolean },
): UseQueryResult<ProofingRequest[], Error> {
  return useQuery({
    queryKey: [...proofingRequestsQueryKey(slug), "closed"],
    queryFn: ({ signal }) => getClosedReviews(slug, signal),
    enabled: options.enabled && slug !== "",
  });
}

// One request, for its review page. Under the requests key, so a decision
// refreshes it.
export function proofingRequestQueryKey(
  slug: string,
  requestId: string,
): readonly string[] {
  return [...proofingRequestsQueryKey(slug), "one", requestId];
}

export function useProofingRequestQuery(
  slug: string,
  requestId: string,
  options: { enabled: boolean },
): UseQueryResult<ProofingRequest, Error> {
  return useQuery({
    queryKey: proofingRequestQueryKey(slug, requestId),
    queryFn: ({ signal }) => getProofingRequest(slug, requestId, signal),
    enabled: options.enabled && slug !== "" && requestId !== "",
  });
}

export function useProofingStatsQuery(
  slug: string,
): UseQueryResult<ProofingStats, Error> {
  return useQuery({
    queryKey: proofingStatsQueryKey(slug),
    queryFn: ({ signal }) => getProofingStats(slug, signal),
    enabled: slug !== "",
  });
}

// sending the session mail
export function useCreateRequestMutation(
  slug: string,
): UseMutationResult<ProofingSent, Error, ProofingRequestInput> {
  const queryClient = useQueryClient();
  const { t, i18n } = useTranslation();
  return useMutation({
    // The request follows the language the sender has the wallet in.
    mutationFn: (input) =>
      createProofingRequest(
        slug,
        input,
        isSupportedLanguage(i18n.resolvedLanguage)
          ? i18n.resolvedLanguage
          : DEFAULT_LANGUAGE,
      ),
    meta: { suppressErrorToast: true },
    onSuccess: (sent, input) => {
      void queryClient.invalidateQueries({
        queryKey: proofingRequestsQueryKey(slug),
      });
      // Only a mailed request has a mail to report on: an on-screen session is
      // on the page that asked for it, and a hosted link is handed out by the
      // sender, so neither is mailed.
      if (
        "channel" in input &&
        input.channel !== undefined &&
        input.channel !== "email"
      ) {
        return;
      }
      // The request stands either way, without the mail the member has no link.
      if (sent.mailSent) {
        toast.success(t("toasts.identityProofingRequestSent"));
      } else {
        toast.error(t("toasts.identityProofingMailNotSent"));
      }
    },
  });
}

// Every mail preview of the org; the wallet theme it renders in is saved apart.
export function brandingMailPreviewQueryKey(slug: string): readonly string[] {
  return [...proofingSettingsQueryKey(slug), "mailPreview"];
}

// The proofing mail an unsaved branding form gives, rendered by the backend.
// A File hashes as {}, so a picked logo is in the key by its name, size and
// date as well.
export function useBrandingMailPreviewQuery(
  slug: string,
  input: BrandingMailPreviewInput,
): UseQueryResult<BrandingMailPreview, Error> {
  const fileKey = (file?: File): string =>
    file ? `${file.name}:${file.size}:${file.lastModified}` : "";
  const logoKey = `${fileKey(input.logo)}|${fileKey(input.theme?.logo)}`;
  return useQuery({
    queryKey: [...brandingMailPreviewQueryKey(slug), input, logoKey],
    queryFn: ({ signal }) => previewBrandingMail(slug, input, signal),
    enabled: slug !== "",
    placeholderData: keepPreviousData,
  });
}

function proofingBrandsQueryKey(slug: string): readonly string[] {
  return [...proofingSettingsQueryKey(slug), "brands"];
}

export function useProofingBrandsQuery(
  slug: string,
): UseQueryResult<ProofingBrand[], Error> {
  return useQuery({
    queryKey: proofingBrandsQueryKey(slug),
    queryFn: ({ signal }) => getProofingBrands(slug, signal),
    enabled: slug !== "",
  });
}

// Saves a new brand (no id) or replaces one; the list is fetched again.
export function useSaveBrandMutation(
  slug: string,
): UseMutationResult<
  ProofingBrand,
  Error,
  { id?: string; input: ProofingBrandInput }
> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ id, input }) =>
      id === undefined
        ? createProofingBrand(slug, input)
        : updateProofingBrand(slug, id, input),
    // The form shows a failure itself; the global toast would say it twice.
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.identityProofingBrandSaved"));
      void queryClient.invalidateQueries({
        queryKey: proofingBrandsQueryKey(slug),
      });
    },
  });
}

export function useDeleteBrandMutation(
  slug: string,
): UseMutationResult<void, Error, string> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (id) => deleteProofingBrand(slug, id),
    onSuccess: () => {
      toast.success(t("toasts.identityProofingBrandRemoved"));
      void queryClient.invalidateQueries({
        queryKey: proofingBrandsQueryKey(slug),
      });
    },
  });
}

export function useProofingSettingsQuery(
  slug: string,
): UseQueryResult<ProofingSettings, Error> {
  return useQuery({
    queryKey: proofingSettingsQueryKey(slug),
    queryFn: ({ signal }) => getProofingSettings(slug, signal),
    enabled: slug !== "",
  });
}

// The answer is the org's settings, so it replaces the cached ones.
export function useUpdateSettingsMutation(
  slug: string,
): UseMutationResult<ProofingSettings, Error, ProofingSettingsUpdate> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (update) => updateProofingSettings(slug, update),
    meta: { suppressErrorToast: true },
    onSuccess: (settings) => {
      toast.success(t("toasts.identityProofingSettingsSaved"));
      queryClient.setQueryData(proofingSettingsQueryKey(slug), settings);
      // A new retention changes what every flow tells its subjects.
      void queryClient.invalidateQueries({
        queryKey: proofingFlowsQueryKey(slug),
      });
    },
  });
}

function proofingApiKeysQueryKey(slug: string): readonly string[] {
  return [...proofingQueryKey(slug), "api-keys"];
}

export function proofingWebhookQueryKey(slug: string): readonly string[] {
  return [...proofingQueryKey(slug), "webhook"];
}

export function useSaveBrandingMutation(
  slug: string,
): UseMutationResult<ProofingSettings, Error, ProofingBrandingInput> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (input) => saveProofingBranding(slug, input),
    meta: { suppressErrorToast: true },
    onSuccess: (settings) => {
      toast.success(t("toasts.identityProofingBrandingSaved"));
      queryClient.setQueryData(proofingSettingsQueryKey(slug), settings);
    },
  });
}

export function useProofingApiKeysQuery(
  slug: string,
): UseQueryResult<ProofingApiKey[], Error> {
  return useQuery({
    queryKey: proofingApiKeysQueryKey(slug),
    queryFn: ({ signal }) => getProofingApiKeys(slug, signal),
    enabled: slug !== "",
  });
}

// The secret is in the answer only; the caller shows it once.
export function useCreateApiKeyMutation(
  slug: string,
): UseMutationResult<CreatedProofingApiKey, Error, { name: string }> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ name }) => createProofingApiKey(slug, name),
    gcTime: SECRET_MUTATION_GC_TIME_MS,
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: proofingApiKeysQueryKey(slug),
      });
    },
  });
}

// Reads a key again. A mutation, not a query: each read is audited, and the
// key is never kept in the cache.
export function useRevealApiKeyMutation(
  slug: string,
): UseMutationResult<string, Error, string> {
  return useMutation({
    mutationFn: (keyId) => getProofingApiKeySecret(slug, keyId),
    gcTime: SECRET_MUTATION_GC_TIME_MS,
  });
}

export function useRevokeApiKeyMutation(
  slug: string,
): UseMutationResult<ProofingApiKey, Error, string> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (keyId) => revokeProofingApiKey(slug, keyId),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.identityProofingApiKeyRevoked"));
      void queryClient.invalidateQueries({
        queryKey: proofingApiKeysQueryKey(slug),
      });
    },
  });
}

export function useProofingWebhookQuery(
  slug: string,
): UseQueryResult<ProofingWebhook, Error> {
  return useQuery({
    queryKey: proofingWebhookQueryKey(slug),
    queryFn: ({ signal }) => getProofingWebhook(slug, signal),
    enabled: slug !== "",
  });
}

export function useWebhookDeliveriesQuery(
  slug: string,
): UseQueryResult<WebhookDelivery[], Error> {
  const streaming = useOrgStreamConnected(slug);
  return useQuery({
    queryKey: [...proofingWebhookQueryKey(slug), "deliveries"],
    queryFn: ({ signal }) => getProofingWebhookDeliveries(slug, signal),
    enabled: slug !== "",
    // The org's event stream says when a delivery moves; the poll is the
    // fallback while that stream is down.
    refetchInterval: (query) =>
      streaming ? false : deliveriesPollInterval(query.state.data),
  });
}

// Every webhook change refreshes the endpoint and its deliveries.
function invalidateWebhook(
  queryClient: ReturnType<typeof useQueryClient>,
  slug: string,
): void {
  void queryClient.invalidateQueries({
    queryKey: proofingWebhookQueryKey(slug),
  });
}

// The answer carries a new endpoint's secret, once.
export function useSaveWebhookMutation(
  slug: string,
): UseMutationResult<
  ProofingWebhook,
  Error,
  { url: string; events: string[] }
> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (input) => saveProofingWebhook(slug, input),
    gcTime: SECRET_MUTATION_GC_TIME_MS,
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.identityProofingWebhookSaved"));
      invalidateWebhook(queryClient, slug);
    },
  });
}

export function useRemoveWebhookMutation(
  slug: string,
): UseMutationResult<void, Error, void> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: () => removeProofingWebhook(slug),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.identityProofingWebhookRemoved"));
      invalidateWebhook(queryClient, slug);
    },
  });
}

export function useNewWebhookSecretMutation(
  slug: string,
): UseMutationResult<ProofingWebhook, Error, void> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => rotateProofingWebhookSecret(slug),
    gcTime: SECRET_MUTATION_GC_TIME_MS,
    meta: { suppressErrorToast: true },
    onSuccess: () => invalidateWebhook(queryClient, slug),
  });
}

export function useSendWebhookTestMutation(
  slug: string,
): UseMutationResult<void, Error, void> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: () => sendProofingWebhookTest(slug),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.identityProofingWebhookTestQueued"));
      invalidateWebhook(queryClient, slug);
    },
  });
}

// A session's timeline, fetched when its row is opened; a live session keeps
// adding events, so it is re-read while it runs.
export function useProofingRequestEventsQuery(
  slug: string,
  request: { id: string; status: string },
): UseQueryResult<AuditEvent[], Error> {
  const streaming = useOrgStreamConnected(slug);
  return useQuery({
    queryKey: [...proofingRequestsQueryKey(slug), request.id, "events"],
    queryFn: ({ signal }) => getProofingRequestEvents(slug, request.id, signal),
    enabled: slug !== "" && request.id !== "",
    refetchInterval:
      !streaming && isProofingLive(request.status)
        ? REQUESTS_POLL_INTERVAL_MS
        : false,
  });
}

// A data request's matched sessions, for its review and, once decided, what
// the reviewer approved.
export function useProofingDataMatchesQuery(
  slug: string,
  requestId: string,
): UseQueryResult<ProofingDataMatch[], Error> {
  return useQuery({
    queryKey: [...proofingRequestsQueryKey(slug), requestId, "data-matches"],
    queryFn: ({ signal }) => getProofingDataMatches(slug, requestId, signal),
    enabled: slug !== "" && requestId !== "",
  });
}

// Reads a settled request's verified identity while an admin has its row
// open. Every read is audited, so it is never refetched on its own: its key
// sits outside every prefix the proofing mutations invalidate. The timeline
// then shows the read. It holds the person's identity and photos, so it is
// dropped from the cache as soon as no row shows it (gcTime 0), not kept for
// the default five minutes.
export function proofingRequestResultQueryKey(
  slug: string,
  requestId: string,
): readonly string[] {
  return ["identity-proofing", "result", slug, requestId];
}

export function useProofingRequestResultQuery(
  slug: string,
  requestId: string,
  enabled: boolean,
): UseQueryResult<ProofingResult, Error> {
  const queryClient = useQueryClient();
  const query = useQuery({
    queryKey: proofingRequestResultQueryKey(slug, requestId),
    queryFn: ({ signal }) => getProofingRequestResult(slug, requestId, signal),
    enabled: enabled && slug !== "" && requestId !== "",
    staleTime: Infinity,
    gcTime: IDENTITY_RESULT_GC_TIME_MS,
  });
  const readAt = query.dataUpdatedAt;
  useEffect(() => {
    if (readAt === 0) return;
    void queryClient.invalidateQueries({
      queryKey: [...proofingRequestsQueryKey(slug), requestId, "events"],
    });
  }, [queryClient, slug, requestId, readAt]);
  return query;
}

const PROOFING_PAUSES_KEY = ["identity-proofing", "pauses"] as const;

function proofingPauseQueryKey(slug: string): readonly string[] {
  return [...proofingQueryKey(slug), "pause"];
}

export function useProofingPauseQuery(
  slug: string,
): UseQueryResult<ProofingPause, Error> {
  return useQuery({
    queryKey: proofingPauseQueryKey(slug),
    queryFn: ({ signal }) => getProofingPause(slug, signal),
    enabled: slug !== "",
  });
}

export function useProofingPausesQuery(): UseQueryResult<
  ProofingPause[],
  Error
> {
  return useQuery({
    queryKey: PROOFING_PAUSES_KEY,
    queryFn: ({ signal }) => listProofingPauses(signal),
  });
}

export function useSetPlatformPauseMutation(): UseMutationResult<
  ProofingPause,
  Error,
  { orgId: string; paused: boolean }
> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ orgId, paused }) => setPlatformProofingPause(orgId, paused),
    // The list, and any org's proofing a platform admin has open.
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: PROOFING_PAUSES_KEY });
      await queryClient.invalidateQueries({
        predicate: orgResourceQueries("identity-proofing"),
      });
    },
  });
}

// A verify target's cache key: an org request's sits under the org's requests,
// so whatever refreshes those refreshes it.
function verifyQueryKey(target: VerifyTarget): readonly unknown[] {
  return target.kind === "request"
    ? [...proofingRequestsQueryKey(target.slug), target.requestId]
    : ["identity-proofing", "hosted", target.token];
}

// What a hosted link's stream sends (events.ProofingRequest in the backend).
const HOSTED_EVENT_KINDS = ["proofing-request"] as const;

// The progress a verify page follows while the subject can still act.
export function useProofingProgressQuery(
  target: VerifyTarget,
): UseQueryResult<ProofingProgress, Error> {
  const queryClient = useQueryClient();
  const queryKey = [...verifyQueryKey(target), "progress"];
  // An org's page hears of each step through the org's event stream; a hosted
  // page, which has no session, follows its own link's stream.
  const orgStreaming = useOrgStreamConnected(
    target.kind === "request" ? target.slug : "",
  );
  const hostedStreaming = useEventStream(
    target.kind === "hosted" ? hostedEventsUrl(target.token) : null,
    HOSTED_EVENT_KINDS,
    () => void queryClient.invalidateQueries({ queryKey }),
  );
  const streaming = orgStreaming || hostedStreaming;
  return useQuery<ProofingProgress>({
    queryKey,
    queryFn: ({ signal }) =>
      target.kind === "request"
        ? getProofingRequest(target.slug, target.requestId, signal)
        : getHostedProofingStatus(target.token, signal),
    // The fallback while no stream is up.
    refetchInterval: (query) => {
      if (streaming) {
        return false;
      }
      if (progressPollContinues(query.state.data, query.state.error)) {
        return ON_SCREEN_POLL_INTERVAL_MS;
      }
      return reviewPollContinues(query.state.data, query.state.error)
        ? REVIEW_POLL_INTERVAL_MS
        : false;
    },
  });
}

export function useStartProofingYiviMutation(
  target: VerifyTarget,
): UseMutationResult<ProofingYiviStart, Error, void> {
  return useMutation({
    mutationFn: () => startProofingYivi(target),
    meta: { suppressErrorToast: true },
  });
}

// A scan on the wallet's own scan page, read once as the page opens.
export function useOwnDocumentScanQuery(
  id: string,
): UseQueryResult<OwnDocumentScan, Error> {
  return useQuery({
    queryKey: ["own-document-scan", id],
    queryFn: ({ signal }) => getOwnDocumentScan(id, signal),
    enabled: id !== "",
    retry: false,
    staleTime: Infinity,
  });
}

export function useUploadOwnDocumentScanMutation(
  id: string,
): UseMutationResult<OwnDocumentScan, Error, { front: string; back?: string }> {
  return useMutation({
    mutationFn: (photos) => uploadOwnDocumentScan(id, photos),
    meta: { suppressErrorToast: true },
  });
}

export function useStartDocumentScanMutation(
  target: VerifyTarget,
): UseMutationResult<ProofingDocumentScanStart, Error, { locale: string }> {
  return useMutation({
    mutationFn: (input) => startProofingDocumentScan(target, input),
    meta: { suppressErrorToast: true },
  });
}

// Adds the ID scan's photos to the session, then reads the progress again so
// the page moves on from the scan step.
export function useFinishDocumentScanMutation(
  target: VerifyTarget,
): UseMutationResult<
  void,
  Error,
  { transactionId: string; resultId?: string }
> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input) => finishProofingDocumentScan(target, input),
    meta: { suppressErrorToast: true },
    onSettled: async () => {
      await queryClient.invalidateQueries({
        queryKey: [...verifyQueryKey(target), "progress"],
      });
    },
  });
}

// Where an on-screen Idem request's phone is, re-read while its session runs;
// each read asks the engine live.
export function useProofingAppQuery(
  slug: string,
  requestId: string,
  enabled: boolean,
): UseQueryResult<ProofingApp, Error> {
  const streaming = useOrgStreamConnected(slug);
  return useQuery({
    queryKey: [...proofingRequestsQueryKey(slug), requestId, "app"],
    queryFn: async ({ signal }) =>
      (await getProofingApp(slug, requestId, signal)).app,
    enabled,
    // The org's event stream says when the phone moves on; the poll is the
    // fallback while that stream is down.
    refetchInterval: enabled && !streaming ? ON_SCREEN_POLL_INTERVAL_MS : false,
  });
}

export function useChooseMethodMutation(
  target: VerifyTarget,
): UseMutationResult<ProofingChosenMethod, Error, ProofingAppMethod> {
  return useMutation({
    mutationFn: (method) => chooseProofingMethod(target, method),
    meta: { suppressErrorToast: true },
  });
}

export function useNewClaimLinkMutation(
  target: VerifyTarget,
): UseMutationResult<ProofingClaimLink, Error, void> {
  return useMutation({
    mutationFn: () => newProofingClaimLink(target),
    meta: { suppressErrorToast: true },
  });
}

// Polled until the subject has finished in the Yivi app or a poll fails for
// good (the page then shows the error); enabled only while the page shows the
// Yivi QR.
export function useYiviDisclosureQuery(
  target: VerifyTarget,
  enabled: boolean,
): UseQueryResult<ProofingYiviDisclosure, Error> {
  return useQuery({
    queryKey: [...verifyQueryKey(target), "yivi"],
    queryFn: ({ signal }) => getProofingYiviDisclosure(target, signal),
    enabled,
    refetchInterval: (query) =>
      query.state.data?.done ||
      query.state.data?.waitsForDocumentScan ||
      pollFailedForGood(query.state.error)
        ? false
        : ON_SCREEN_POLL_INTERVAL_MS,
  });
}

// The Dutch addresses at a postal code and house number; asked only for a
// Dutch postal code and a house number that starts with a number.
export function useAddressLookupQuery(
  target: VerifyTarget,
  lookup: AddressLookup | null,
): UseQueryResult<RegisterAddress[], Error> {
  return useQuery<RegisterAddress[]>({
    queryKey: [
      ...verifyQueryKey(target),
      "address-lookup",
      lookup?.postalCode,
      lookup?.houseNumber,
    ],
    queryFn: ({ signal }) =>
      lookUpAddress(
        target,
        lookup?.postalCode ?? "",
        lookup?.houseNumber ?? "",
        signal,
      ),
    enabled: lookup !== null,
    staleTime: Infinity,
  });
}

// Keeps the postal address entered on a verify page; the page's progress is
// refetched, so the step closes.
export function useSubmitAddressMutation(
  target: VerifyTarget,
): UseMutationResult<void, Error, ProofingAddressInput> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (address) => submitProofingAddress(target, address),
    meta: { suppressErrorToast: true },
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: verifyQueryKey(target) }),
  });
}

// Checks uploaded documents, each as the one its seal names. The step shows
// what was kept until the subject continues.
export function useUploadDocumentsMutation(
  target: VerifyTarget,
): UseMutationResult<DocumentVerdict[], Error, File[]> {
  return useMutation({
    mutationFn: (files) => uploadProofingDocuments(target, files),
    meta: { suppressErrorToast: true },
  });
}

// The hosted page a link opens, read once; its progress is polled apart.
export function useHostedProofingQuery(
  token: string,
): UseQueryResult<HostedProofing, Error> {
  return useQuery({
    queryKey: [...verifyQueryKey({ kind: "hosted", token }), "page"],
    queryFn: ({ signal }) => getHostedProofing(token, signal),
    enabled: token !== "",
    retry: false,
  });
}

export function useStartHostedMutation(
  token: string,
): UseMutationResult<HostedStart, Error, ProofingMethod> {
  return useMutation({
    mutationFn: (method) => startHostedProofing(token, method),
    meta: { suppressErrorToast: true },
  });
}

// Declines a hosted link; the page's progress follows.
export function useDeclineHostedMutation(
  token: string,
): UseMutationResult<HostedProgress, Error, void> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => declineHostedProofing(token),
    onSuccess: (progress) => {
      queryClient.setQueryData(
        [...verifyQueryKey({ kind: "hosted", token }), "progress"],
        progress,
      );
    },
    meta: { suppressErrorToast: true },
  });
}

export function refreshAfterReviewDecision(
  queryClient: ReturnType<typeof useQueryClient>,
  slug: string,
  requestId: string,
): void {
  void queryClient.invalidateQueries({
    queryKey: proofingRequestsQueryKey(slug),
  });
  // The result is read once and kept (staleTime Infinity); the decision
  // changed it, so the one read under review is no longer the outcome. The page
  // is being left and every read is audited, so it is marked stale and read
  // again by the next page that opens it, not at once.
  void queryClient.invalidateQueries({
    queryKey: proofingRequestResultQueryKey(slug, requestId),
    refetchType: "none",
  });
}

// Confirms or rejects a step waiting for a reviewer (an address, a
// Verzekeringsbericht); the lists follow.
export function useDecideStepReviewMutation(
  slug: string,
  requestId: string,
  kind: StepReviewKind,
): UseMutationResult<ProofingRequest, Error, AddressReviewInput> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input) => decideReviewItem(slug, requestId, kind, input),
    meta: { suppressErrorToast: true },
    onSuccess: () => refreshAfterReviewDecision(queryClient, slug, requestId),
  });
}

// Checks again the seals of a step's files that could not be checked at
// upload; the request is read again.
export function useCheckSealsAgainMutation(
  slug: string,
  requestId: string,
  kind: "diplomas" | "employment",
): UseMutationResult<ProofingRequest, Error, void> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => checkSealsAgain(slug, requestId, kind),
    meta: { suppressErrorToast: true },
    onSuccess: () =>
      queryClient.invalidateQueries({
        queryKey: proofingRequestsQueryKey(slug),
      }),
  });
}

// Decides a request under review; the lists (and counts) follow.
export function useDecideReviewMutation(
  slug: string,
  requestId: string,
): UseMutationResult<ProofingRequest, Error, ProofingReviewInput> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input) => decideProofingReview(slug, requestId, input),
    meta: { suppressErrorToast: true },
    onSuccess: () => refreshAfterReviewDecision(queryClient, slug, requestId),
  });
}

function reviewLinkQueryKey(token: string): readonly string[] {
  return ["identity-proofing", "review-link", token];
}

// The page a review link opens. Never kept after it closes: it holds the
// person's identity and photos.
export function useReviewLinkQuery(
  token: string,
  enabled = true,
): UseQueryResult<ReviewLinkPage, Error> {
  return useQuery({
    queryKey: reviewLinkQueryKey(token),
    queryFn: ({ signal }) => getReviewLink(token, signal),
    enabled: enabled && token !== "",
    gcTime: 0,
    retry: false,
  });
}

// A request's result on a review page: the wallet's audited read, or the one
// the review link's page carries.
export function useReviewResultQuery(
  target: ReviewTarget,
  requestId: string,
  enabled: boolean,
): {
  data: ProofingResult | undefined;
  isPending: boolean;
  fetchStatus: string;
  error: Error | null;
  isError: boolean;
} {
  const org = useProofingRequestResultQuery(
    target.kind === "org" ? target.slug : "",
    requestId,
    enabled && target.kind === "org",
  );
  const link = useReviewLinkQuery(
    target.kind === "link" ? target.token : "",
    enabled && target.kind === "link",
  );
  if (target.kind === "org") return org;
  return {
    data: link.data?.result,
    isPending: link.isPending,
    fetchStatus: link.fetchStatus,
    error: link.error,
    isError: link.isError,
  };
}

// Decides a request's own review (its identity) from a review page.
export function useDecideReviewFor(
  target: ReviewTarget,
  requestId: string,
): UseMutationResult<unknown, Error, ProofingReviewInput> {
  const queryClient = useQueryClient();
  const org = useDecideReviewMutation(
    target.kind === "org" ? target.slug : "",
    requestId,
  );
  const link = useMutation({
    mutationFn: (input: ProofingReviewInput) =>
      decideReviewLinkItem(
        target.kind === "link" ? target.token : "",
        "identity",
        {
          decision: input.decision === "approve" ? "confirm" : "reject",
          reason: input.reason,
          errorCode: input.errorCode,
        },
      ),
    meta: { suppressErrorToast: true },
    onSuccess: (page) => {
      if (target.kind === "link") {
        queryClient.setQueryData(reviewLinkQueryKey(target.token), page);
      }
    },
  });
  return target.kind === "org" ? org : link;
}

// Confirms or rejects one of a request's steps from a review page.
export function useDecideStepReviewFor(
  target: ReviewTarget,
  requestId: string,
  kind: StepReviewKind,
): UseMutationResult<unknown, Error, AddressReviewInput> {
  const queryClient = useQueryClient();
  const org = useDecideStepReviewMutation(
    target.kind === "org" ? target.slug : "",
    requestId,
    kind,
  );
  const link = useMutation({
    mutationFn: (input: AddressReviewInput) =>
      decideReviewLinkItem(
        target.kind === "link" ? target.token : "",
        kind,
        input,
      ),
    meta: { suppressErrorToast: true },
    onSuccess: (page) => {
      if (target.kind === "link") {
        queryClient.setQueryData(reviewLinkQueryKey(target.token), page);
      }
    },
  });
  return target.kind === "org" ? org : link;
}

// Checks a step's seals again from a review page.
export function useCheckSealsAgainFor(
  target: ReviewTarget,
  requestId: string,
  kind: "diplomas" | "employment",
): UseMutationResult<unknown, Error, void> {
  const queryClient = useQueryClient();
  const org = useCheckSealsAgainMutation(
    target.kind === "org" ? target.slug : "",
    requestId,
    kind,
  );
  const link = useMutation({
    mutationFn: () =>
      checkReviewLinkSeals(target.kind === "link" ? target.token : "", kind),
    meta: { suppressErrorToast: true },
    onSuccess: (page) => {
      if (target.kind === "link") {
        queryClient.setQueryData(reviewLinkQueryKey(target.token), page);
      }
    },
  });
  return target.kind === "org" ? org : link;
}
