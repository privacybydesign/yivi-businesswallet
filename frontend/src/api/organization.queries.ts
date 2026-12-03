import {
  keepPreviousData,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import type {
  QueryClient,
  QueryKey,
  InfiniteData,
  UseInfiniteQueryResult,
  UseMutationResult,
  UseQueryOptions,
  UseQueryResult,
} from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import {
  createDepartment,
  deleteDepartment,
  deleteOrganization,
  setOrganizationTestMode,
  getIdentitySettings,
  getMemberAuditEvents,
  getMemberInsights,
  getMyOrganizations,
  getOrganization,
  getOrganizationAuditEvents,
  getOrganizationDepartments,
  getOrganizationMember,
  getOrganizationMembers,
  getOrganizations,
  getScreeningHistory,
  getScreeningSettings,
  inviteMember,
  mintOwnReidentifyLink,
  mintOwnVogLink,
  removeMember,
  requestIdentification,
  requestVog,
  resendInvitation,
  revokeInvitation,
  saveIdentitySettings,
  saveScreeningSettings,
  setMemberReviewRight,
  updateDepartment,
  updateMemberType,
  updateOrganization,
  updateOrganizationMember,
  uploadVog,
} from "./organization";
import type {
  AuditEventsPage,
  Department,
  IdentitySettings,
  IdentitySettingsInput,
  Member,
  MemberInsights,
  MemberListPage,
  MemberListParams,
  MemberType,
  Organization,
  OrganizationDetail,
  RequestIdentificationResult,
  RequestVogResult,
  ScreeningRecord,
  ScreeningSettings,
  ScreeningSettingsInput,
  UploadVogResult,
} from "./organization";
import { RARELY_CHANGING_STALE_TIME_MS } from "./stale-time";
import { issuedAttestationsQueryKey } from "./attestations.queries";
import { toast } from "../lib/toast";

export const organizationsQueryKey = ["organizations"] as const;
export const myOrganizationsQueryKey = ["organizations", "mine"] as const;

export function organizationQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug];
}

// Position of the resource name in ["organizations", "detail", slug, resource].
const ORG_RESOURCE_KEY_INDEX = 3;

// Matches the named resources of every org, for a change that is not tied to
// one slug. Use it instead of invalidating the whole organizations prefix.
export function orgResourceQueries(
  ...resources: readonly string[]
): (query: { queryKey: QueryKey }) => boolean {
  return ({ queryKey }) =>
    queryKey[0] === organizationsQueryKey[0] &&
    typeof queryKey[ORG_RESOURCE_KEY_INDEX] === "string" &&
    resources.includes(queryKey[ORG_RESOURCE_KEY_INDEX]);
}

// The org lists (all and mine) without the per-org queries under the prefix.
export function invalidateOrganizationLists(
  queryClient: QueryClient,
): Promise<void[]> {
  return Promise.all([
    queryClient.invalidateQueries({
      queryKey: organizationsQueryKey,
      exact: true,
    }),
    queryClient.invalidateQueries({ queryKey: myOrganizationsQueryKey }),
  ]);
}

export function organizationMembersQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug, "members"];
}

// A mutation that moves a member's identity or VOG status invalidates this key.
export function memberInsightsQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug, "member-insights"];
}

export function useMemberInsightsQuery(
  slug: string,
  enabled: boolean,
): UseQueryResult<MemberInsights, Error> {
  return useQuery({
    queryKey: memberInsightsQueryKey(slug),
    queryFn: ({ signal }) => getMemberInsights(slug, signal),
    enabled: enabled && slug !== "",
  });
}

export function organizationDepartmentsQueryKey(
  slug: string,
): readonly string[] {
  return ["organizations", "detail", slug, "departments"];
}

export function organizationAuditEventsQueryKey(
  slug: string,
): readonly string[] {
  return ["organizations", "detail", slug, "audit-events"];
}

export function memberAuditEventsQueryKey(
  slug: string,
  userId: string,
): readonly string[] {
  return ["organizations", "detail", slug, "members", userId, "audit-events"];
}

export function useMemberAuditEventsQuery(
  slug: string,
  userId: string,
  enabled: boolean,
): UseInfiniteQueryResult<InfiniteData<AuditEventsPage>, Error> {
  return useInfiniteQuery({
    queryKey: memberAuditEventsQueryKey(slug, userId),
    queryFn: ({ pageParam, signal }) =>
      getMemberAuditEvents(slug, userId, pageParam, signal),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (lastPage) => lastPage.nextCursor ?? undefined,
    enabled: enabled && slug !== "" && userId !== "",
  });
}

export function useOrganizationAuditEventsQuery(
  slug: string,
  enabled: boolean,
): UseInfiniteQueryResult<InfiniteData<AuditEventsPage>, Error> {
  return useInfiniteQuery({
    queryKey: organizationAuditEventsQueryKey(slug),
    queryFn: ({ pageParam, signal }) =>
      getOrganizationAuditEvents(slug, pageParam, signal),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (lastPage) => lastPage.nextCursor ?? undefined,
    enabled: enabled && slug !== "",
  });
}

export function useOrganizationsQuery(
  enabled = true,
): UseQueryResult<Organization[], Error> {
  return useQuery({
    queryKey: organizationsQueryKey,
    queryFn: ({ signal }) => getOrganizations(signal),
    enabled,
  });
}

export function useDeleteOrganizationMutation(): UseMutationResult<
  void,
  Error,
  string
> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (id) => deleteOrganization(id),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.organizationDeleted"));
      void invalidateOrganizationLists(queryClient);
    },
  });
}

export function useSetTestModeMutation(): UseMutationResult<
  Organization,
  Error,
  { id: string; testMode: boolean }
> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ id, testMode }) => setOrganizationTestMode(id, testMode),
    onSuccess: (org) => {
      toast.success(
        t(org.testMode ? "toasts.testModeOn" : "toasts.testModeOff", {
          name: org.name,
        }),
      );
      // Everything the org shows changes with its mode.
      void queryClient.invalidateQueries();
    },
  });
}

export function useUpdateOrganizationMutation(
  slug: string,
): UseMutationResult<void, Error, { name: string }> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (input) => updateOrganization(slug, input),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.organizationUpdated"));
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
      // Returned so a caller's onSuccess runs once the new name has loaded.
      return Promise.all([
        invalidateOrganizationLists(queryClient),
        queryClient.invalidateQueries({
          queryKey: organizationQueryKey(slug),
          exact: true,
        }),
        // The proofing mail preview is rendered with the org's name.
        queryClient.invalidateQueries({
          queryKey: [...organizationQueryKey(slug), "identity-proofing"],
        }),
      ]).then(() => undefined);
    },
  });
}

export function useMyOrganizationsQuery(
  enabled = true,
): UseQueryResult<Organization[], Error> {
  return useQuery({
    queryKey: myOrganizationsQueryKey,
    queryFn: ({ signal }) => getMyOrganizations(signal),
    enabled,
    staleTime: RARELY_CHANGING_STALE_TIME_MS,
  });
}

// Shared by the hook and the route loader, so a prefetch fills the same entry.
export function organizationQueryOptions(
  slug: string,
): UseQueryOptions<OrganizationDetail> {
  return {
    queryKey: organizationQueryKey(slug),
    queryFn: ({ signal }) => getOrganization(slug, signal),
  };
}

export function useOrganizationQuery(
  slug: string,
): UseQueryResult<OrganizationDetail, Error> {
  return useQuery({ ...organizationQueryOptions(slug), enabled: slug !== "" });
}

export function useOrganizationMembersQuery(
  slug: string,
  params: MemberListParams,
  enabled: boolean,
): UseQueryResult<MemberListPage, Error> {
  return useQuery({
    queryKey: [...organizationMembersQueryKey(slug), params],
    queryFn: ({ signal }) => getOrganizationMembers(slug, params, signal),
    enabled: enabled && slug !== "",
    placeholderData: keepPreviousData,
  });
}

export function organizationMemberQueryKey(
  slug: string,
  userId: string,
): readonly string[] {
  return ["organizations", "detail", slug, "member", userId];
}

export function useOrganizationMemberQuery(
  slug: string,
  userId: string,
  enabled: boolean,
): UseQueryResult<Member, Error> {
  return useQuery({
    queryKey: organizationMemberQueryKey(slug, userId),
    queryFn: ({ signal }) => getOrganizationMember(slug, userId, signal),
    enabled: enabled && slug !== "" && userId !== "",
  });
}

export function useOrganizationDepartmentsQuery(
  slug: string,
  enabled = true,
): UseQueryResult<Department[], Error> {
  return useQuery({
    queryKey: organizationDepartmentsQueryKey(slug),
    queryFn: ({ signal }) => getOrganizationDepartments(slug, signal),
    enabled: enabled && slug !== "",
  });
}

export function useCreateDepartmentMutation(
  slug: string,
): UseMutationResult<void, Error, { name: string }> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (input) => createDepartment(slug, input),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.departmentAdded"));
      void queryClient.invalidateQueries({
        queryKey: organizationDepartmentsQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
    },
  });
}

export function useUpdateDepartmentMutation(
  slug: string,
): UseMutationResult<void, Error, { departmentId: string; name: string }> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ departmentId, name }) =>
      updateDepartment(slug, departmentId, { name }),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.departmentRenamed"));
      void queryClient.invalidateQueries({
        queryKey: organizationDepartmentsQueryKey(slug),
      });
      // A rename changes the departmentName shown in the members list.
      void queryClient.invalidateQueries({
        queryKey: organizationMembersQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
    },
  });
}

export function useDeleteDepartmentMutation(
  slug: string,
): UseMutationResult<void, Error, { departmentId: string }> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ departmentId }) => deleteDepartment(slug, departmentId),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.departmentDeleted"));
      void queryClient.invalidateQueries({
        queryKey: organizationDepartmentsQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
    },
  });
}

export function useInviteMemberMutation(slug: string): UseMutationResult<
  void,
  Error,
  {
    email: string;
    givenNames: string;
    lastName: string;
    role?: string;
    jobTitle?: string;
    departmentId?: string;
    memberType?: MemberType;
    externalOrganisation?: string;
  }
> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (input) => inviteMember(slug, input),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      toast.success(t("toasts.invitationSent"));
      void queryClient.invalidateQueries({
        queryKey: organizationMembersQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
    },
  });
}

export function useResendInvitationMutation(
  slug: string,
): UseMutationResult<void, Error, { invitationId: string }> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ invitationId }) => resendInvitation(slug, invitationId),
    onSuccess: () => {
      toast.success(t("toasts.invitationResent"));
      void queryClient.invalidateQueries({
        queryKey: organizationMembersQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
    },
  });
}

export function useRevokeInvitationMutation(
  slug: string,
): UseMutationResult<void, Error, { invitationId: string }> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ invitationId }) => revokeInvitation(slug, invitationId),
    onSuccess: () => {
      toast.success(t("toasts.invitationRevoked"));
      void queryClient.invalidateQueries({
        queryKey: organizationMembersQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
    },
  });
}

export function useRemoveMemberMutation(
  slug: string,
): UseMutationResult<void, Error, { userId: string }> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ userId }) => removeMember(slug, userId),
    meta: { suppressErrorToast: true },
    onSuccess: (_data, { userId }) => {
      toast.success(t("toasts.memberRemoved"));
      void queryClient.invalidateQueries({
        queryKey: organizationMembersQueryKey(slug),
      });
      // Removing a member withdraws the EU-PoAs they held.
      void queryClient.invalidateQueries({
        queryKey: issuedAttestationsQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationMemberQueryKey(slug, userId),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
    },
  });
}

export function useUpdateMemberMutation(slug: string): UseMutationResult<
  void,
  Error,
  {
    userId: string;
    role: string;
    jobTitle: string | null;
    departmentId: string | null;
  }
> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ userId, role, jobTitle, departmentId }) =>
      updateOrganizationMember(slug, userId, { role, jobTitle, departmentId }),
    meta: { suppressErrorToast: true },
    onSuccess: (_data, { userId }) => {
      toast.success(t("toasts.memberUpdated"));
      void queryClient.invalidateQueries({
        queryKey: organizationMembersQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationMemberQueryKey(slug, userId),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: memberAuditEventsQueryKey(slug, userId),
      });
    },
  });
}

export function identitySettingsQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug, "identity-settings"];
}

export function useIdentitySettingsQuery(
  slug: string,
  enabled: boolean,
): UseQueryResult<IdentitySettings, Error> {
  return useQuery({
    queryKey: identitySettingsQueryKey(slug),
    queryFn: ({ signal }) => getIdentitySettings(slug, signal),
    enabled: enabled && slug !== "",
  });
}

// Saving the policy recomputes every member's due date server-side, so the
// member list and detail caches are invalidated alongside the settings.
export function useSaveIdentitySettingsMutation(
  slug: string,
): UseMutationResult<IdentitySettings, Error, IdentitySettingsInput> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (input) => saveIdentitySettings(slug, input),
    meta: { suppressErrorToast: true },
    onSuccess: (settings) => {
      toast.success(t("toasts.identitySettingsSaved"));
      queryClient.setQueryData(identitySettingsQueryKey(slug), settings);
      void queryClient.invalidateQueries({
        queryKey: organizationMembersQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
    },
  });
}

export function useRequestIdentificationMutation(
  slug: string,
): UseMutationResult<
  RequestIdentificationResult,
  Error,
  { userIds: string[]; reason?: string }
> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ userIds, reason }) =>
      requestIdentification(slug, userIds, reason),
    meta: { suppressErrorToast: true },
    onSuccess: (result, { userIds }) => {
      toast.success(
        t("toasts.identificationRequested", { count: result.requested }),
      );
      void queryClient.invalidateQueries({
        queryKey: organizationMembersQueryKey(slug),
      });
      for (const userId of userIds) {
        void queryClient.invalidateQueries({
          queryKey: organizationMemberQueryKey(slug, userId),
        });
      }
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
    },
  });
}

// The save that follows the member's other fields: the form's first mutation
// already toasts, so this one stays quiet on success.
export function useSetReviewRightMutation(
  slug: string,
): UseMutationResult<Member, Error, { userId: string; canReview: boolean }> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ userId, canReview }) =>
      setMemberReviewRight(slug, userId, { canReview }),
    meta: { suppressErrorToast: true },
    onSuccess: (member, { userId }) => {
      queryClient.setQueryData(
        organizationMemberQueryKey(slug, userId),
        member,
      );
      void queryClient.invalidateQueries({
        queryKey: organizationMembersQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
    },
  });
}

export function useUpdateMemberTypeMutation(slug: string): UseMutationResult<
  Member,
  Error,
  {
    userId: string;
    memberType: MemberType;
    externalOrganisation: string | null;
  }
> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ userId, memberType, externalOrganisation }) =>
      updateMemberType(slug, userId, { memberType, externalOrganisation }),
    meta: { suppressErrorToast: true },
    onSuccess: (member, { userId }) => {
      toast.success(t("toasts.memberUpdated"));
      queryClient.setQueryData(
        organizationMemberQueryKey(slug, userId),
        member,
      );
      void queryClient.invalidateQueries({
        queryKey: organizationMembersQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
    },
  });
}

// The member's own "re-identify now" action: it mints a link and the caller
// navigates to it, so there is nothing to cache.
export function useMintOwnReidentifyLinkMutation(
  slug: string,
): UseMutationResult<string, Error, void> {
  return useMutation({
    mutationFn: () => mintOwnReidentifyLink(slug),
    meta: { suppressErrorToast: true },
  });
}

// --- Member screening / VOG (#242) ---

export function screeningSettingsQueryKey(slug: string): readonly string[] {
  return ["organizations", "detail", slug, "screening-settings"];
}

export function useScreeningSettingsQuery(
  slug: string,
  enabled: boolean,
): UseQueryResult<ScreeningSettings, Error> {
  return useQuery({
    queryKey: screeningSettingsQueryKey(slug),
    queryFn: ({ signal }) => getScreeningSettings(slug, signal),
    enabled: enabled && slug !== "",
  });
}

// Saving the policy recomputes every member's VOG expiry server-side, so the
// member list and detail caches are invalidated alongside the settings.
export function useSaveScreeningSettingsMutation(
  slug: string,
): UseMutationResult<ScreeningSettings, Error, ScreeningSettingsInput> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: (input) => saveScreeningSettings(slug, input),
    meta: { suppressErrorToast: true },
    onSuccess: (settings) => {
      toast.success(t("toasts.screeningSettingsSaved"));
      queryClient.setQueryData(screeningSettingsQueryKey(slug), settings);
      void queryClient.invalidateQueries({
        queryKey: organizationMembersQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
    },
  });
}

export function useRequestVogMutation(
  slug: string,
): UseMutationResult<
  RequestVogResult,
  Error,
  { userIds: string[]; reason?: string }
> {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  return useMutation({
    mutationFn: ({ userIds, reason }) => requestVog(slug, userIds, reason),
    meta: { suppressErrorToast: true },
    onSuccess: (result, { userIds }) => {
      toast.success(t("toasts.vogRequested", { count: result.requested }));
      void queryClient.invalidateQueries({
        queryKey: organizationMembersQueryKey(slug),
      });
      for (const userId of userIds) {
        void queryClient.invalidateQueries({
          queryKey: organizationMemberQueryKey(slug, userId),
        });
      }
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
    },
  });
}

// useUploadVogMutation is an admin uploading a VOG on a member's behalf. A
// rejection is a successful response (result !== "valid"), not a thrown
// error, so onSuccess always invalidates - the point of uploading is exactly
// that the status may have changed.
export function useUploadVogMutation(
  slug: string,
  userId: string,
): UseMutationResult<UploadVogResult, Error, File> {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (file) => uploadVog(slug, userId, file),
    meta: { suppressErrorToast: true },
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: organizationMembersQueryKey(slug),
      });
      void queryClient.invalidateQueries({
        queryKey: organizationMemberQueryKey(slug, userId),
      });
      void queryClient.invalidateQueries({
        queryKey: screeningHistoryQueryKey(slug, userId),
      });
      void queryClient.invalidateQueries({
        queryKey: memberInsightsQueryKey(slug),
      });
      // The caller's own VOG state rides on the org detail.
      void queryClient.invalidateQueries({
        queryKey: organizationQueryKey(slug),
        exact: true,
      });
      void queryClient.invalidateQueries({
        queryKey: organizationAuditEventsQueryKey(slug),
      });
    },
  });
}

// The member's own "submit VOG" action from the dashboard banner: it mints a
// link and the caller navigates to it, so there is nothing to cache.
export function useMintOwnVogLinkMutation(
  slug: string,
): UseMutationResult<string, Error, void> {
  return useMutation({
    mutationFn: () => mintOwnVogLink(slug),
    meta: { suppressErrorToast: true },
  });
}

export function screeningHistoryQueryKey(
  slug: string,
  userId: string,
): readonly string[] {
  return ["organizations", "detail", slug, "members", userId, "vog-history"];
}

export function useScreeningHistoryQuery(
  slug: string,
  userId: string,
  enabled: boolean,
): UseQueryResult<ScreeningRecord[], Error> {
  return useQuery({
    queryKey: screeningHistoryQueryKey(slug, userId),
    queryFn: ({ signal }) => getScreeningHistory(slug, userId, signal),
    enabled: enabled && slug !== "" && userId !== "",
  });
}
