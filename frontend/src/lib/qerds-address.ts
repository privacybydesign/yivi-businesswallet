// A plausible QERDS digital address: e-mail-like (acme@qerds.example), or an
// ebcore party id, the form WE BUILD addresses a company by
// (ebcore:iso6523:<ISO 6523 code>:<company number>). The provider is the
// authority; this only catches a typo early.
const MAIL_LIKE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const EBCORE = /^ebcore:iso6523:\d{4}:[^\s:]+$/;

export function isPlausibleAddress(address: string): boolean {
  return MAIL_LIKE.test(address) || EBCORE.test(address);
}
