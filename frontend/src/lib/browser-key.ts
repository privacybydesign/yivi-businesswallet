const STORAGE_KEY = "ybw.browserKey";
const TAB_NAME = `${STORAGE_KEY}:`;
const KEY_BYTES = 24;

let key: string | undefined;

/**
 * A random key this browser keeps, which ties a Yivi disclosure to it. It
 * survives a refresh, and lasts only as long as the tab when storage is blocked.
 */
export function browserKey(): string {
  if (key !== undefined) return key;
  // Not randomUUID, which plain http pages (a LAN address) lack.
  const fresh = Array.from(
    crypto.getRandomValues(new Uint8Array(KEY_BYTES)),
    (b) => b.toString(16).padStart(2, "0"),
  ).join("");
  try {
    key = window.localStorage.getItem(STORAGE_KEY) ?? fresh;
    window.localStorage.setItem(STORAGE_KEY, key);
  } catch {
    // Storage is blocked; the tab's name survives a refresh too.
    if (!window.name.startsWith(TAB_NAME)) window.name = TAB_NAME + fresh;
    key = window.name.slice(TAB_NAME.length);
  }
  return key;
}
