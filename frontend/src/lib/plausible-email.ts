// Plausible address check only; the backend is the authority. Not one regular
// expression: matching text@text.text backtracks quadratically on long input.
export function isPlausibleEmail(value: string): boolean {
  if (/\s/.test(value)) {
    return false;
  }
  const [local, domain, ...rest] = value.split("@");
  // The dot needs a character on both sides.
  return (
    local !== "" &&
    domain !== undefined &&
    rest.length === 0 &&
    domain.slice(1, -1).includes(".")
  );
}
