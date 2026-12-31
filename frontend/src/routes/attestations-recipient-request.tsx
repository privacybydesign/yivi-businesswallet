import { useTranslation } from "react-i18next";
import {
  EBWOID_CLAIMS,
  EBWOID_VCT,
  type RecipientRequest,
} from "../api/attestations";
import { useSendCredentialRequestMutation } from "../api/credential-requests.queries";
import { useDateFormatter } from "../lib/format-when";
import {
  mayAskRecipient,
  recipientRequestState,
} from "../lib/rulebook-recipient";
import { Button, Card, Icon } from "../ui";

interface Props {
  slug: string;
  address: string;
  name: string;
  request: RecipientRequest | null | undefined;
  onAsked: () => void;
}

// Asks the recipient organization for its company data. Its admin approves or
// declines in its own wallet; the form fills from the verified answer.
export function RecipientRequestPanel({
  slug,
  address,
  name,
  request,
  onAsked,
}: Readonly<Props>): React.JSX.Element {
  const { t } = useTranslation();
  const formatDate = useDateFormatter();
  const send = useSendCredentialRequestMutation(slug);
  const state = recipientRequestState(request);

  const message =
    state === "completed"
      ? t("attestations.wizard.recipientRequest.completed", {
          name,
          date: request?.respondedAt ? formatDate(request.respondedAt) : "",
        })
      : t(`attestations.wizard.recipientRequest.${state}`, { name });

  return (
    <Card variant="highlight" className="flex flex-col gap-3 p-4">
      <div className="flex items-start gap-2.5">
        <Icon name="info" size={16} className="text-link mt-0.5 shrink-0" />
        <p className="text-ink text-[13px]">{message}</p>
      </div>
      {mayAskRecipient(state) && (
        <div>
          <Button
            variant="secondary"
            disabled={send.isPending}
            onClick={() =>
              send.mutate(
                {
                  recipient: address,
                  credentials: [{ vct: EBWOID_VCT, claims: EBWOID_CLAIMS }],
                },
                { onSuccess: onAsked },
              )
            }
          >
            {state === "none"
              ? t("attestations.wizard.recipientRequest.ask", { name })
              : t("attestations.wizard.recipientRequest.askAgain")}
          </Button>
        </div>
      )}
    </Card>
  );
}
