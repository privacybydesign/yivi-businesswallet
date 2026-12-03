// The tag colour of an issued attestation's status, shared by the Issued tab and
// the mandate register.
export type IssuedTone = "default" | "green" | "amber" | "red" | "blue";

export function issuedTone(status: string): IssuedTone {
  switch (status) {
    case "claimed":
      return "green";
    case "offered":
      return "amber";
    case "revoked":
    case "failed":
      return "red";
    case "cancelled":
    case "declined":
    case "expired":
      return "default";
    default:
      return "default";
  }
}
