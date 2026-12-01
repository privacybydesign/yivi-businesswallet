import { describe, expect, it } from "vitest";
import {
  WALLET_PREVIEW_THEME,
  isWalletPreview,
  isWalletPreviewMessage,
  walletPreviewUrl,
} from "./wallet-preview";

describe("wallet preview", () => {
  it("is only the framed wallet with the param", () => {
    const search = new URL(walletPreviewUrl("acme"), "https://w.test").search;
    expect(isWalletPreview(search, true)).toBe(true);
    expect(isWalletPreview(search, false)).toBe(false);
    expect(isWalletPreview("", true)).toBe(false);
  });

  it("takes only a theme message", () => {
    expect(
      isWalletPreviewMessage({ type: WALLET_PREVIEW_THEME, theme: {} }),
    ).toBe(true);
    expect(
      isWalletPreviewMessage({ type: WALLET_PREVIEW_THEME, theme: null }),
    ).toBe(false);
    expect(isWalletPreviewMessage({ type: "other", theme: {} })).toBe(false);
  });
});
