import { describe, expect, it } from "vitest";
import { documentScanMessage } from "./identity-proofing";
import {
  dataUrlBase64,
  fitWithin,
  ownScanMessage,
  scanPageLanguage,
} from "./own-document-scan";

describe("fitWithin", () => {
  it("scales the longest side down and keeps the shape", () => {
    expect(fitWithin(4000, 3000, 2000)).toEqual({ width: 2000, height: 1500 });
    expect(fitWithin(3000, 4000, 2000)).toEqual({ width: 1500, height: 2000 });
  });

  it("never enlarges a photo", () => {
    expect(fitWithin(640, 480, 2000)).toEqual({ width: 640, height: 480 });
  });
});

describe("dataUrlBase64", () => {
  it("is the payload after the comma", () => {
    expect(dataUrlBase64("data:image/jpeg;base64,AAAA")).toBe("AAAA");
  });
});

describe("scanPageLanguage", () => {
  it("follows the scan's locale, and falls back without one", () => {
    expect(scanPageLanguage("nl-NL")).toBe("nl");
    expect(scanPageLanguage("en-US")).toBe("en");
    expect(scanPageLanguage(undefined)).toBe("en");
  });
});

describe("ownScanMessage", () => {
  it("posts nothing while the scan runs", () => {
    expect(ownScanMessage("rds_1", { state: "pending" })).toBeUndefined();
    expect(ownScanMessage("rds_1", { state: "completed" })).toBeUndefined();
  });

  // The verify page reads the message as it reads CM.com's page's.
  it("posts what the verify page reads as a finished or unfinished scan", () => {
    const url = "https://wallet.example/document-scan/rds_1";
    const frame = {};
    const read = (data: unknown) =>
      documentScanMessage(
        { origin: "https://wallet.example", source: frame, data },
        url,
        frame,
      );
    expect(
      read(ownScanMessage("rds_1", { state: "completed", resultId: "r1" })),
    ).toEqual({ kind: "finished", transactionId: "rds_1", resultId: "r1" });
    expect(read(ownScanMessage("rds_1", { state: "failed" }))).toEqual({
      kind: "unfinished",
      transactionId: "rds_1",
    });
  });
});
