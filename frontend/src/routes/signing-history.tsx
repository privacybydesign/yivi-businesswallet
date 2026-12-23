import { useState } from "react";
import { useTranslation } from "react-i18next";
import type { TFunction } from "i18next";
import * as React from "react";
import {
  useRemindSignersMutation,
  useSigningRequestsQuery,
} from "../api/signing.queries";
import {
  DELIVERY_STATUS,
  RECIPIENT_CHANNEL,
  SIGNER_KIND,
  SIGNER_STATUS,
  SIGNING_STATUS,
  downloadSignedDocument,
} from "../api/signing";
import type { SigningRequest } from "../api/signing";
import {
  channelLabel,
  deliveryStatusLabel,
  requestStatusLabel,
  requestedByLabel,
} from "../lib/signing-labels";
import { errorCode } from "../lib/api-error";
import { lastReminded } from "../lib/signing-reminder";
import { useWhenFormatter } from "../lib/format-when";
import { toast } from "../lib/toast";
import { Button, Card, Table, Tag } from "../ui";

const COLUMN_COUNT = 6;

// SigningHistoryPanel is the "History" tab of the signing page: signing requests
// newest-first, cursor-paginated. An admin reads the org's; any other member the
// ones they made or sign, which is where a requester who does not sign follows
// their request and reminds its signers. It renders no TopBar — the signing page
// owns that.
export function SigningHistoryPanel({
  slug,
  isAdmin,
}: Readonly<{
  slug: string;
  isAdmin: boolean;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const history = useSigningRequestsQuery(slug, true);
  const requests = history.data?.pages.flatMap((p) => p.requests ?? []) ?? [];
  const formatWhen = useWhenFormatter();

  if (history.isError) {
    return (
      <Card className="p-6">
        <p className="text-error text-[14px]">
          {t("signedDocuments.loadError", { message: history.error.message })}
        </p>
      </Card>
    );
  }

  return (
    <>
      <Card className="overflow-hidden">
        <Table>
          <Table.Head>
            <Table.HeaderCell>
              {t("signedDocuments.columns.created")}
            </Table.HeaderCell>
            <Table.HeaderCell>
              {t("signedDocuments.columns.document")}
            </Table.HeaderCell>
            <Table.HeaderCell>
              {t("signedDocuments.columns.signers")}
            </Table.HeaderCell>
            <Table.HeaderCell>
              {t("signedDocuments.columns.recipient")}
            </Table.HeaderCell>
            <Table.HeaderCell>
              {t("signedDocuments.columns.status")}
            </Table.HeaderCell>
            <Table.HeaderCell>
              {t("signedDocuments.columns.actions")}
            </Table.HeaderCell>
          </Table.Head>
          <Table.Body>
            {history.isPending ? (
              <Table.State colSpan={COLUMN_COUNT}>
                {t("common.loading")}
              </Table.State>
            ) : requests.length === 0 ? (
              <Table.State colSpan={COLUMN_COUNT}>
                {isAdmin
                  ? t("signedDocuments.empty")
                  : t("signedDocuments.emptyOwn")}
              </Table.State>
            ) : (
              requests.map((req) => (
                <Table.Row key={req.id}>
                  <Table.Cell>
                    <span className="text-ink-soft text-[12.5px]">
                      {formatWhen(req.createdAt)}
                    </span>
                  </Table.Cell>
                  <Table.Cell>
                    <span className="text-ink block max-w-[16rem] truncate">
                      {req.filename}
                    </span>
                    <span className="text-ink-soft text-[12px]">
                      {requestedByLabel(t, req)}
                    </span>
                  </Table.Cell>
                  <Table.Cell>
                    <div className="flex flex-wrap gap-1.5">
                      {(req.signers ?? []).map((s) => (
                        <Tag
                          key={s.id}
                          tone={
                            s.status === SIGNER_STATUS.signed
                              ? "green"
                              : s.status === SIGNER_STATUS.failed
                                ? "red"
                                : s.status === SIGNER_STATUS.declined
                                  ? "amber"
                                  : "default"
                          }
                          title={
                            s.status === SIGNER_STATUS.declined
                              ? s.declineReason
                              : undefined
                          }
                        >
                          {s.name || s.email}
                          {s.kind === SIGNER_KIND.external
                            ? ` (${t("signing.externalTag")})`
                            : ""}
                        </Tag>
                      ))}
                    </div>
                  </Table.Cell>
                  <Table.Cell>
                    <RecipientCell req={req} />
                  </Table.Cell>
                  <Table.Cell>
                    <StatusCell req={req} />
                  </Table.Cell>
                  <Table.Cell>
                    {req.status === SIGNING_STATUS.completed ? (
                      <DownloadButton slug={slug} req={req} />
                    ) : req.canRemind ? (
                      <RemindButton slug={slug} req={req} />
                    ) : (
                      <span className="text-ink-soft text-[12.5px]">—</span>
                    )}
                  </Table.Cell>
                </Table.Row>
              ))
            )}
          </Table.Body>
        </Table>
      </Card>

      {history.hasNextPage && (
        <div className="mt-4 flex justify-center">
          <Button
            variant="secondary"
            onClick={() => void history.fetchNextPage()}
            disabled={history.isFetchingNextPage}
          >
            {history.isFetchingNextPage
              ? t("common.loading")
              : t("signedDocuments.loadMore")}
          </Button>
        </div>
      )}
    </>
  );
}

// The signed PDF is fetched whole before the browser saves it, so the browser shows
// no download of its own until it is done: the button carries the wait. Each row owns
// its state, so one slow document does not hold up another row's download.
function DownloadButton({
  slug,
  req,
}: Readonly<{ slug: string; req: SigningRequest }>): React.JSX.Element {
  const { t } = useTranslation();
  const [downloading, setDownloading] = useState(false);

  const onDownload = (): void => {
    setDownloading(true);
    void downloadSignedDocument(slug, req.id, req.filename)
      .then(() => toast.success(t("signing.downloadedToast")))
      .catch(() => toast.error(t("signing.downloadError")))
      .finally(() => setDownloading(false));
  };

  return (
    <Button variant="secondary" onClick={onDownload} loading={downloading}>
      {t("signedDocuments.download")}
    </Button>
  );
}

// Why a reminder was refused, in the reader's words. Anything else is a failure
// to send, which is all that is left to say.
function remindError(error: unknown, t: TFunction): string {
  switch (errorCode(error)) {
    case "reminded_recently":
      return t("signedDocuments.remind.tooSoon");
    case "mail_not_configured":
      return t("signing.mailNotConfigured");
    case "sign_in_progress":
      return t("signing.signInProgress");
    case "nothing_to_remind":
      return t("signedDocuments.remind.nobody");
    default:
      return t("signedDocuments.remind.error");
  }
}

// RemindButton mails the signers the request is still waiting on once more, and
// says when that was last done. Each row owns its state, like the download.
function RemindButton({
  slug,
  req,
}: Readonly<{ slug: string; req: SigningRequest }>): React.JSX.Element {
  const { t } = useTranslation();
  const formatWhen = useWhenFormatter();
  const remind = useRemindSignersMutation(slug);
  const last = lastReminded(req);

  const onRemind = (): void =>
    remind.mutate(req.id, {
      onSuccess: (result) =>
        result.failed > 0
          ? toast.error(
              t("signedDocuments.remind.partial", { count: result.failed }),
            )
          : toast.success(
              t("signedDocuments.remind.sent", { count: result.sent }),
            ),
      onError: (error) => toast.error(remindError(error, t)),
    });

  return (
    <div className="flex flex-col items-start gap-1">
      <Button variant="secondary" onClick={onRemind} loading={remind.isPending}>
        {t("signedDocuments.remind.button")}
      </Button>
      {last && (
        <span className="text-ink-soft text-[12px]">
          {t("signedDocuments.remind.last", { when: formatWhen(last) })}
        </span>
      )}
    </div>
  );
}

function RecipientCell({
  req,
}: Readonly<{ req: SigningRequest }>): React.JSX.Element {
  const { t } = useTranslation();
  if (req.recipientChannel === RECIPIENT_CHANNEL.none) {
    return <span className="text-ink-soft text-[12.5px]">—</span>;
  }
  // A delivery to the signees names no recipient: the channel says who gets it.
  const recipient = req.recipientName || req.recipientAddress;
  if (!recipient) {
    return (
      <span className="text-ink text-[12.5px]">
        {channelLabel(t, req.recipientChannel)}
      </span>
    );
  }
  return (
    <div className="text-[12.5px]">
      <span className="text-ink">{recipient}</span>
      <span className="text-ink-soft block">
        {channelLabel(t, req.recipientChannel)}
      </span>
    </div>
  );
}

function StatusCell({
  req,
}: Readonly<{ req: SigningRequest }>): React.JSX.Element {
  const { t } = useTranslation();
  const statusTone =
    req.status === SIGNING_STATUS.completed
      ? "green"
      : req.status === SIGNING_STATUS.failed
        ? "red"
        : req.status === SIGNING_STATUS.declined
          ? "amber"
          : "default";
  return (
    <div className="flex flex-col gap-1">
      <Tag tone={statusTone}>{requestStatusLabel(t, req.status)}</Tag>
      {req.deliveryStatus !== DELIVERY_STATUS.notRequested && (
        <Tag
          tone={
            req.deliveryStatus === DELIVERY_STATUS.delivered
              ? "green"
              : req.deliveryStatus === DELIVERY_STATUS.failed
                ? "red"
                : "default"
          }
        >
          {deliveryStatusLabel(t, req.deliveryStatus)}
        </Tag>
      )}
    </div>
  );
}
