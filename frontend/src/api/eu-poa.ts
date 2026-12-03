import { z } from "zod";
import { issueResultSchema } from "./attestations";
import { request } from "./http";
import type { EuPoaFormValues } from "../lib/eu-poa";

const prefillPersonSchema = z.object({
  fullName: z.string(),
  dateOfBirth: z.string(),
});

// What the issue form shows read-only. `blocker` is the code of the rule that
// would refuse the issue (e.g. attorney_not_verified), absent when it can go ahead.
export const euPoaPrefillSchema = z.object({
  principal: prefillPersonSchema,
  attorney: prefillPersonSchema,
  company: z.object({ euid: z.string(), statutoryName: z.string() }),
  validFrom: z.string(),
  validUntil: z.string().nullable(),
  blocker: z.string().optional(),
});

export type EuPoaPrefill = z.infer<typeof euPoaPrefillSchema>;

// One attestation per power. A power that fails does not stop the others;
// `failed` names every one that was not issued.
export const euPoaOutcomeSchema = z.object({
  issued: z.array(issueResultSchema),
  failed: z.array(z.object({ power: z.string() })).optional(),
});

export type EuPoaOutcome = z.infer<typeof euPoaOutcomeSchema>;

export type IssueEuPoaInput = EuPoaFormValues & { deliveryMethod: string };

function path(slug: string, mandateId: string): string {
  return `/api/v1/orgs/${encodeURIComponent(slug)}/mandates/${encodeURIComponent(mandateId)}/eu-poa`;
}

export function getEuPoaPrefill(
  slug: string,
  mandateId: string,
  signal?: AbortSignal,
): Promise<EuPoaPrefill> {
  return request(`${path(slug, mandateId)}/prefill`, {
    schema: euPoaPrefillSchema,
    signal,
  });
}

export function issueEuPoa(
  slug: string,
  mandateId: string,
  input: IssueEuPoaInput,
  signal?: AbortSignal,
): Promise<EuPoaOutcome> {
  return request(path(slug, mandateId), {
    schema: euPoaOutcomeSchema,
    method: "POST",
    body: input,
    signal,
  });
}
