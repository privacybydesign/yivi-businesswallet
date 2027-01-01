import { useMemo, useState } from "react";
import { Link, useNavigate } from "react-router";
import { useTranslation } from "react-i18next";
import {
  useDeleteOrganizationMutation,
  useOrganizationsQuery,
  useSetTestModeMutation,
} from "../api/organization.queries";
import type { Organization } from "../api/organization";
import {
  useProofingPausesQuery,
  useSetPlatformPauseMutation,
} from "../api/identity-proofing.queries";
import type { ProofingPause } from "../api/identity-proofing";
import {
  Avatar,
  Button,
  Card,
  ConfirmDialog,
  Input,
  Table,
  Tag,
  TopBar,
} from "../ui";
import * as React from "react";

const COLUMNS = 6;

// The row opens the org; the pause cell's button and dialog must not.
function isInPauseCell(target: EventTarget): boolean {
  return (
    target instanceof Element && target.closest("[data-pause-cell]") !== null
  );
}

export default function AllOrganizations(): React.JSX.Element {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { data, isPending, isError, error } = useOrganizationsQuery();
  const del = useDeleteOrganizationMutation();
  const pauses = useProofingPausesQuery();
  const pauseOf = useMemo(
    () => new Map((pauses.data ?? []).map((p) => [p.organizationId, p])),
    [pauses.data],
  );
  const [query, setQuery] = useState("");
  const [switching, setSwitching] = useState<Organization | null>(null);

  function handleDelete(
    event: React.MouseEvent,
    org: { id: string; name: string },
  ): void {
    event.stopPropagation();
    if (
      window.confirm(t("allOrganizations.confirmDelete", { name: org.name }))
    ) {
      del.mutate(org.id);
    }
  }

  const filtered = useMemo(() => {
    if (!data) {
      return [];
    }
    const needle = query.trim().toLowerCase();
    if (needle === "") {
      return data;
    }
    return data.filter((org) => org.name.toLowerCase().includes(needle));
  }, [data, query]);

  return (
    <>
      <TopBar
        title={t("allOrganizations.title")}
        subtitle={
          isPending
            ? t("common.loading")
            : t("allOrganizations.count", { count: data?.length ?? 0 })
        }
        actions={
          <div className="w-64">
            <Input
              icon="search"
              placeholder={t("allOrganizations.searchPlaceholder")}
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              aria-label={t("allOrganizations.searchPlaceholder")}
            />
          </div>
        }
      />

      <div className="p-4 sm:p-8">
        {isError ? (
          <Card className="p-6">
            <p className="text-error text-[14px]">
              {t("allOrganizations.loadError", { message: error.message })}
            </p>
          </Card>
        ) : (
          <Card className="overflow-hidden">
            <Table>
              <Table.Head>
                <Table.HeaderCell>
                  {t("allOrganizations.columnOrganization")}
                </Table.HeaderCell>
                <Table.HeaderCell>
                  {t("allOrganizations.columnKvk")}
                </Table.HeaderCell>
                <Table.HeaderCell>{t("common.slug")}</Table.HeaderCell>
                <Table.HeaderCell>
                  {t("identityProofing.pause.platformColumn")}
                </Table.HeaderCell>
                <Table.HeaderCell>{t("testMode.column")}</Table.HeaderCell>
                <Table.HeaderCell className="text-right">
                  {t("allOrganizations.columnActions")}
                </Table.HeaderCell>
              </Table.Head>
              <Table.Body>
                {isPending ? (
                  <Table.State colSpan={COLUMNS}>
                    {t("common.loading")}
                  </Table.State>
                ) : filtered.length === 0 ? (
                  <Table.State colSpan={COLUMNS}>
                    {data && data.length > 0
                      ? t("allOrganizations.noMatch")
                      : t("allOrganizations.none")}
                  </Table.State>
                ) : (
                  filtered.map((org) => (
                    <Table.Row
                      key={org.id}
                      onClick={(event) => {
                        if (!isInPauseCell(event.target)) {
                          void navigate(`/${org.slug}`);
                        }
                      }}
                      className="hover:bg-surface-3 cursor-pointer transition-colors"
                    >
                      <Table.Cell>
                        <Link
                          to={`/${org.slug}`}
                          className="flex items-center gap-2.5"
                        >
                          <Avatar
                            name={org.name}
                            src={org.logoUri}
                            alt={org.name}
                            tone="rose"
                          />
                          <span className="text-ink font-semibold">
                            {org.name}
                          </span>
                        </Link>
                      </Table.Cell>
                      <Table.Cell className="text-ink-soft font-mono text-[12px]">
                        {org.kvkNumber ?? "—"}
                      </Table.Cell>
                      <Table.Cell className="text-ink-soft font-mono text-[12px]">
                        {org.slug}
                      </Table.Cell>
                      <Table.Cell>
                        <ProofingPauseCell
                          orgId={org.id}
                          orgName={org.name}
                          pause={pauseOf.get(org.id)}
                          loaded={pauses.isSuccess}
                          failed={pauses.isError}
                        />
                      </Table.Cell>
                      <Table.Cell>
                        <TestModeCell
                          org={org}
                          onSwitch={() => setSwitching(org)}
                        />
                      </Table.Cell>
                      <Table.Cell className="text-right">
                        <Button
                          variant="dangerGhost"
                          icon="delete"
                          iconOnly
                          aria-label={t("allOrganizations.delete")}
                          disabled={del.isPending}
                          onClick={(event) => handleDelete(event, org)}
                        />
                      </Table.Cell>
                    </Table.Row>
                  ))
                )}
              </Table.Body>
            </Table>
          </Card>
        )}
        {switching && (
          <TestModeDialog org={switching} onClose={() => setSwitching(null)} />
        )}
      </div>
    </>
  );
}

// An org's identity proofing as the platform admin sees it, with their pause.
// The org's own switch shows but is theirs to lift.
function ProofingPauseCell({
  orgId,
  orgName,
  pause,
  loaded,
  failed,
}: Readonly<{
  orgId: string;
  orgName: string;
  pause: ProofingPause | undefined;
  // An org without a pause row is active only once the list has loaded:
  // while it loads, or when it failed, its state is not known.
  loaded: boolean;
  failed: boolean;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const set = useSetPlatformPauseMutation();
  // Pausing stops a whole organisation's proofing, so it is confirmed first.
  const [confirmingPause, setConfirmingPause] = useState(false);
  if (!loaded) {
    return failed ? (
      <Tag tone="default">{t("identityProofing.pause.unknown")}</Tag>
    ) : (
      <span className="text-ink-soft text-[12.5px]">{t("common.loading")}</span>
    );
  }
  const byPlatform = pause?.platformPausedAt !== undefined;

  return (
    <div className="flex flex-wrap items-center gap-2" data-pause-cell>
      {byPlatform ? (
        <Tag tone="amber">
          {pause?.platformPausedBy
            ? t("identityProofing.pause.pausedByPlatform", {
                name: pause.platformPausedBy.name,
              })
            : t("identityProofing.pause.pausedByPlatformAdmin")}
        </Tag>
      ) : (
        <Tag tone="green">{t("identityProofing.pause.active")}</Tag>
      )}
      <Button
        size="sm"
        variant="secondary"
        loading={set.isPending}
        onClick={() =>
          byPlatform
            ? set.mutate({ orgId, paused: false })
            : setConfirmingPause(true)
        }
      >
        {byPlatform
          ? t("identityProofing.pause.platformResume")
          : t("identityProofing.pause.platformPause")}
      </Button>
      {confirmingPause && (
        <ConfirmDialog
          title={t("identityProofing.pause.platformConfirmTitle", {
            name: orgName,
          })}
          message={t("identityProofing.pause.whatStops")}
          confirmLabel={t("identityProofing.pause.platformPause")}
          busy={set.isPending}
          onConfirm={() =>
            set.mutate(
              { orgId, paused: true },
              { onSuccess: () => setConfirmingPause(false) },
            )
          }
          onClose={() => {
            set.reset();
            setConfirmingPause(false);
          }}
        />
      )}
    </div>
  );
}

// Whether an org runs in test mode, and the platform admin's switch for it.
function TestModeCell({
  org,
  onSwitch,
}: Readonly<{ org: Organization; onSwitch: () => void }>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <div className="flex flex-wrap items-center gap-2">
      {org.testMode ? (
        <Tag tone="amber">{t("testMode.label")}</Tag>
      ) : (
        <Tag tone="green">{t("testMode.live")}</Tag>
      )}
      <Button
        size="sm"
        variant="secondary"
        onClick={(event) => {
          // The row opens the org; this button must not.
          event.stopPropagation();
          onSwitch();
        }}
      >
        {org.testMode ? t("testMode.switchToLive") : t("testMode.switchToTest")}
      </Button>
    </div>
  );
}

// Confirms switching org's mode: its proofing lists change with it. Rendered
// outside the table, so a click in it does not open the org's row.
function TestModeDialog({
  org,
  onClose,
}: Readonly<{ org: Organization; onClose: () => void }>): React.JSX.Element {
  const { t } = useTranslation();
  const set = useSetTestModeMutation();
  const next = !org.testMode;
  return (
    <ConfirmDialog
      title={
        next
          ? t("testMode.confirmTestTitle", { name: org.name })
          : t("testMode.confirmLiveTitle", { name: org.name })
      }
      message={
        next
          ? t("testMode.confirmTestMessage")
          : t("testMode.confirmLiveMessage")
      }
      confirmLabel={
        next ? t("testMode.switchToTest") : t("testMode.switchToLive")
      }
      busy={set.isPending}
      onConfirm={() =>
        set.mutate({ id: org.id, testMode: next }, { onSuccess: onClose })
      }
      onClose={() => {
        set.reset();
        onClose();
      }}
    />
  );
}
