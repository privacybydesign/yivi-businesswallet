import { z } from "zod";
import { request, requestBlob } from "./http";

// The parsed summary of a credential-offer envelope carried in a message body
// (backend/internal/attestation.CredentialOfferEnvelope), attached server-side
// when the body is recognised as one — see backend/internal/qerds.Handler.
// offerId and status are set only once a credential_offers row backs the
// message: absent while it has not been queued yet, or when the sender was not
// trusted to have it queued at all.
export const qerdsCredentialOfferSchema = z.object({
  senderOrgName: z.string().default(""),
  credentialName: z.string().default(""),
  message: z.string().default(""),
  offerId: z.string().optional(),
  status: z.string().optional(),
});

export type QerdsCredentialOffer = z.infer<typeof qerdsCredentialOfferSchema>;

export const qerdsMessageSchema = z.object({
  id: z.string(),
  organizationId: z.string(),
  direction: z.enum(["outbound", "inbound"]),
  senderAddress: z.string(),
  recipientAddress: z.string(),
  subject: z.string(),
  body: z.string(),
  providerRef: z.string().optional(),
  status: z.string(),
  submittedAt: z.string().optional(),
  deliveredAt: z.string().optional(),
  qualifiedTimestampSend: z.string().optional(),
  createdAt: z.string(),
  updatedAt: z.string(),
  offer: qerdsCredentialOfferSchema.optional(),
});

export type QerdsMessage = z.infer<typeof qerdsMessageSchema>;

const qerdsMessageListSchema = z.array(qerdsMessageSchema);

// raw is the base64-encoded ERDS evidence blob returned by the provider.
export const qerdsEvidenceSchema = z.object({
  id: z.string(),
  messageId: z.string(),
  type: z.string(),
  providerRef: z.string(),
  qualifiedTimestamp: z.string(),
  raw: z.string(),
  createdAt: z.string(),
});

export type QerdsEvidence = z.infer<typeof qerdsEvidenceSchema>;

// Attachment metadata only; the bytes are fetched via the download endpoint.
export const qerdsAttachmentSchema = z.object({
  id: z.string(),
  messageId: z.string(),
  filename: z.string(),
  contentType: z.string(),
  contentHash: z.string(),
  sizeBytes: z.number(),
  createdAt: z.string(),
});

export type QerdsAttachment = z.infer<typeof qerdsAttachmentSchema>;

export const qerdsMessageWithEvidenceSchema = qerdsMessageSchema.extend({
  attachments: z.array(qerdsAttachmentSchema),
  evidence: z.array(qerdsEvidenceSchema),
});

export type QerdsMessageWithEvidence = z.infer<
  typeof qerdsMessageWithEvidenceSchema
>;

export const qerdsAddressSchema = z.object({
  id: z.string(),
  organizationId: z.string(),
  address: z.string(),
  isDefault: z.boolean(),
  // The org's ebcore address, which it keeps; and whether it may send from
  // this address, as the backend decides it (WE BUILD: the ebcore one alone).
  registered: z.boolean().optional(),
  canSend: z.boolean().optional(),
  providerRef: z.string().optional(),
  createdAt: z.string(),
});

export type QerdsAddress = z.infer<typeof qerdsAddressSchema>;

const qerdsAddressListSchema = z.array(qerdsAddressSchema);

const qerdsPollResultSchema = z.object({ received: z.number() });

export type QerdsPollResult = z.infer<typeof qerdsPollResultSchema>;

const qerdsUnreadSchema = z.object({ unread: z.number() });

export type QerdsUnread = z.infer<typeof qerdsUnreadSchema>;

export const qerdsContactSchema = z.object({
  id: z.string(),
  organizationId: z.string(),
  name: z.string(),
  address: z.string(),
  // Optional structured organisation data, so an attestation issued to this
  // recipient can copy the org's real details into the credential.
  legalName: z.string().optional(),
  kvkNumber: z.string().optional(),
  euid: z.string().optional(),
  createdAt: z.string(),
  updatedAt: z.string(),
});

export type QerdsContact = z.infer<typeof qerdsContactSchema>;

const qerdsContactListSchema = z.array(qerdsContactSchema);

export function getQerdsMessages(
  slug: string,
  signal?: AbortSignal,
): Promise<QerdsMessage[]> {
  return request(`/api/v1/orgs/${encodeURIComponent(slug)}/qerds/messages`, {
    schema: qerdsMessageListSchema,
    signal,
  });
}

export function getQerdsMessage(
  slug: string,
  messageId: string,
  signal?: AbortSignal,
): Promise<QerdsMessageWithEvidence> {
  return request(
    `/api/v1/orgs/${encodeURIComponent(slug)}/qerds/messages/${encodeURIComponent(messageId)}`,
    {
      schema: qerdsMessageWithEvidenceSchema,
      signal,
    },
  );
}

// Inbound messages no member has opened yet.
export function getQerdsUnread(
  slug: string,
  signal?: AbortSignal,
): Promise<QerdsUnread> {
  return request(
    `/api/v1/orgs/${encodeURIComponent(slug)}/qerds/messages/unread`,
    { schema: qerdsUnreadSchema, signal },
  );
}

// Opening an inbound message reads it for the whole org.
export function markQerdsMessageRead(
  slug: string,
  messageId: string,
): Promise<void> {
  return request(
    `/api/v1/orgs/${encodeURIComponent(slug)}/qerds/messages/${encodeURIComponent(messageId)}/read`,
    { schema: z.void(), method: "POST" },
  );
}

export function sendQerdsMessage(
  slug: string,
  input: {
    sender?: string;
    recipient: string;
    subject: string;
    body: string;
    attachments?: File[];
  },
  signal?: AbortSignal,
): Promise<QerdsMessage> {
  const form = new FormData();
  if (input.sender) {
    form.set("sender", input.sender);
  }
  form.set("recipient", input.recipient);
  form.set("subject", input.subject);
  form.set("body", input.body);
  for (const file of input.attachments ?? []) {
    form.append("attachments", file, file.name);
  }
  return request(`/api/v1/orgs/${encodeURIComponent(slug)}/qerds/messages`, {
    schema: qerdsMessageSchema,
    method: "POST",
    body: form,
    signal,
  });
}

// Fetches an attachment's bytes and triggers a browser download. Content is
// fetched with credentials (matching the rest of the API) rather than via a
// plain link, so the session cookie is always sent.
export async function downloadQerdsAttachment(
  slug: string,
  messageId: string,
  attachment: QerdsAttachment,
  signal?: AbortSignal,
): Promise<void> {
  const { blob, filename } = await requestBlob(
    `/api/v1/orgs/${encodeURIComponent(slug)}/qerds/messages/${encodeURIComponent(messageId)}/attachments/${encodeURIComponent(attachment.id)}`,
    { signal },
  );
  const objectUrl = URL.createObjectURL(blob);
  try {
    const link = document.createElement("a");
    link.href = objectUrl;
    link.download = filename ?? attachment.filename;
    document.body.appendChild(link);
    link.click();
    link.remove();
  } finally {
    URL.revokeObjectURL(objectUrl);
  }
}

export function pollQerdsInbox(
  slug: string,
  signal?: AbortSignal,
): Promise<QerdsPollResult> {
  return request(`/api/v1/orgs/${encodeURIComponent(slug)}/qerds/poll`, {
    schema: qerdsPollResultSchema,
    method: "POST",
    signal,
  });
}

export function getQerdsAddresses(
  slug: string,
  signal?: AbortSignal,
): Promise<QerdsAddress[]> {
  return request(`/api/v1/orgs/${encodeURIComponent(slug)}/qerds/addresses`, {
    schema: qerdsAddressListSchema,
    signal,
  });
}

export function createQerdsAddress(
  slug: string,
  input: { localPart?: string; default?: boolean },
  signal?: AbortSignal,
): Promise<QerdsAddress> {
  return request(`/api/v1/orgs/${encodeURIComponent(slug)}/qerds/addresses`, {
    schema: qerdsAddressSchema,
    method: "POST",
    body: input,
    signal,
  });
}

export function setDefaultQerdsAddress(
  slug: string,
  addressId: string,
  signal?: AbortSignal,
): Promise<QerdsAddress> {
  return request(
    `/api/v1/orgs/${encodeURIComponent(slug)}/qerds/addresses/${encodeURIComponent(addressId)}/default`,
    {
      schema: qerdsAddressSchema,
      method: "POST",
      signal,
    },
  );
}

export function deleteQerdsAddress(
  slug: string,
  addressId: string,
  signal?: AbortSignal,
): Promise<void> {
  return request(
    `/api/v1/orgs/${encodeURIComponent(slug)}/qerds/addresses/${encodeURIComponent(addressId)}`,
    {
      schema: z.void(),
      method: "DELETE",
      signal,
    },
  );
}

export function getQerdsContacts(
  slug: string,
  signal?: AbortSignal,
): Promise<QerdsContact[]> {
  return request(`/api/v1/orgs/${encodeURIComponent(slug)}/qerds/contacts`, {
    schema: qerdsContactListSchema,
    signal,
  });
}

export function createQerdsContact(
  slug: string,
  input: {
    name: string;
    address: string;
    legalName?: string;
    kvkNumber?: string;
    euid?: string;
  },
  signal?: AbortSignal,
): Promise<QerdsContact> {
  return request(`/api/v1/orgs/${encodeURIComponent(slug)}/qerds/contacts`, {
    schema: qerdsContactSchema,
    method: "POST",
    body: input,
    signal,
  });
}

export function deleteQerdsContact(
  slug: string,
  contactId: string,
  signal?: AbortSignal,
): Promise<void> {
  return request(
    `/api/v1/orgs/${encodeURIComponent(slug)}/qerds/contacts/${encodeURIComponent(contactId)}`,
    {
      schema: z.void(),
      method: "DELETE",
      signal,
    },
  );
}
