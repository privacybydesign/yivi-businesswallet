// A plausible QERDS digital address: e-mail-like (acme@qerds.example), or an
// ebcore party id, the form WE BUILD addresses a company by
// (ebcore:iso6523:<ISO 6523 code>:<company number>). The provider is the
// authority; this only catches a typo early.
const EBCORE = /^ebcore:iso6523:\d{4}:[^\s:]+$/;

// One "@", a dot inside the domain and no whitespace, checked without a regex
// that backtracks.
function isMailLike(address: string): boolean {
  const [local, domain, ...rest] = address.split("@");
  return (
    rest.length === 0 &&
    !!local &&
    !!domain &&
    !/\s/.test(address) &&
    domain.slice(1, -1).includes(".")
  );
}

export function isPlausibleAddress(address: string): boolean {
  return isMailLike(address) || EBCORE.test(address);
}
