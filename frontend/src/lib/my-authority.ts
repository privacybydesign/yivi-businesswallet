import type { Mandate, MandateAuthority } from "../api/mandates";
import type { Representation } from "../api/wallet";

const DIRECTOR = "bestuurder";

// Directors from the KVK registration nobody claimed yet. Offered only to someone
// who is not a legal representative here; the backend decides who matches.
export function claimableRepresentations(
  reps: Representation[],
  authority: MandateAuthority,
): Representation[] {
  if (authority.legalRepresentative) return [];
  return reps.filter((rep) => rep.kind === DIRECTOR && !rep.claimed);
}

export function currentMandates(mine: Mandate[]): Mandate[] {
  return mine.filter((m) => m.status === "active" || m.status === "pending");
}

export function myAuthorityShows(
  authority: MandateAuthority,
  current: Mandate[],
  claimable: Representation[],
): boolean {
  return (
    authority.legalRepresentative || current.length > 0 || claimable.length > 0
  );
}
