import type { OrgTheme } from "../api/theme";

// Settings › Branding shows a real page of the wallet (the org's dashboard) in
// a frame of its own origin, scaled down. With PARAM in its URL the framed
// wallet wears the theme the settings send instead of the saved one: it asks
// once it listens, and the settings send the draft on every change.
export const WALLET_PREVIEW_PARAM = "themePreview";
export const WALLET_PREVIEW_READY = "wallet-preview-ready";
export const WALLET_PREVIEW_THEME = "wallet-preview-theme";
// The width the wallet is laid out at, so the frame shows its desktop layout
// (side bar and top bar) however narrow the preview is.
export const WALLET_PREVIEW_WIDTH = 1280;
export const WALLET_PREVIEW_HEIGHT = 820;

export interface WalletPreviewMessage {
  type: typeof WALLET_PREVIEW_THEME;
  theme: OrgTheme;
}

export function walletPreviewUrl(slug: string): string {
  return `/${encodeURIComponent(slug)}?${WALLET_PREVIEW_PARAM}=1`;
}

// Whether this window is the settings' wallet preview: framed, with the param.
export function isWalletPreview(search: string, framed: boolean): boolean {
  return (
    framed && new URLSearchParams(search).get(WALLET_PREVIEW_PARAM) === "1"
  );
}

// Whether this window is the preview, as the running wallet reads it.
export function inWalletPreview(): boolean {
  return isWalletPreview(window.location.search, window.parent !== window);
}

export function isWalletPreviewMessage(
  data: unknown,
): data is WalletPreviewMessage {
  return (
    typeof data === "object" &&
    data !== null &&
    (data as { type?: unknown }).type === WALLET_PREVIEW_THEME &&
    typeof (data as { theme?: unknown }).theme === "object" &&
    (data as { theme?: unknown }).theme !== null
  );
}
