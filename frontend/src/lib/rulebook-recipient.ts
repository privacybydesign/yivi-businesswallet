import type { RecipientRequest } from "../api/attestations";

export type RecipientRequestState = "none" | RecipientRequest["status"];

export function recipientRequestState(
  request: RecipientRequest | null | undefined,
): RecipientRequestState {
  return request?.status ?? "none";
}

// Asking again is offered only when no answer can still come.
export function mayAskRecipient(state: RecipientRequestState): boolean {
  return state === "none" || state === "failed" || state === "expired";
}
