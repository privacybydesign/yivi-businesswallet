import type { OwnDocumentScan } from "../api/identity-proofing";
import { resolveInitialLanguage } from "../i18n/language";
import type { Language } from "../i18n/language";

// The wallet's own document scan page (Regula DocReader), which a verify page
// embeds as it embeds CM.com's: it takes the photos, has the backend read
// them, and posts its parent how the scan ended, in the shape CM.com's page
// posts it (documentScanMessage).

// Where the page lives, followed by the scan's id (regulascan.PagePath).
export const OWN_DOCUMENT_SCAN_PATH = "/document-scan";

// The longest side of an uploaded photo: enough for the reader, and well
// under the backend's size limit as a JPEG.
export const SCAN_PHOTO_MAX_SIDE = 2560;
export const SCAN_PHOTO_QUALITY = 0.9;
export const SCAN_PHOTO_TYPE = "image/jpeg";

// The size a photo of width by height is scaled to: within maxSide a side,
// never enlarged.
export function fitWithin(
  width: number,
  height: number,
  maxSide: number = SCAN_PHOTO_MAX_SIDE,
): { width: number; height: number } {
  const scale = Math.min(1, maxSide / Math.max(width, height));
  return {
    width: Math.round(width * scale),
    height: Math.round(height * scale),
  };
}

// A data URL's Base64 payload, as the backend takes a photo.
export function dataUrlBase64(dataUrl: string): string {
  return dataUrl.slice(dataUrl.indexOf(",") + 1);
}

// The language of the page for the locale a scan was started in ("nl-NL").
export function scanPageLanguage(locale: string | undefined): Language {
  return resolveInitialLanguage(null, locale ? [locale] : []);
}

export interface OwnScanMessage {
  transactionId: string;
  state: "completed" | "failed";
  resultId?: string;
}

// What the page posts its parent of scan id: nothing while it runs, its
// result once completed, and that it failed once its uploads are used up.
export function ownScanMessage(
  id: string,
  scan: Pick<OwnDocumentScan, "state" | "resultId">,
): OwnScanMessage | undefined {
  if (scan.state === "completed" && scan.resultId) {
    return { transactionId: id, state: "completed", resultId: scan.resultId };
  }
  if (scan.state === "failed") return { transactionId: id, state: "failed" };
  return undefined;
}
