import type { SigningRequest } from "../api/signing";

// lastReminded is when a request's signers were last sent a reminder: the latest
// of the signers' own reminder times, or undefined when none was ever reminded.
export function lastReminded(
  request: Pick<SigningRequest, "signers">,
): string | undefined {
  let latest: string | undefined;
  for (const signer of request.signers ?? []) {
    const at = signer.lastRemindedAt;
    if (at && (latest === undefined || Date.parse(at) > Date.parse(latest))) {
      latest = at;
    }
  }
  return latest;
}
