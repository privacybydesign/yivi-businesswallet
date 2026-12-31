import { describe, expect, it } from "vitest";
import { proofingDocumentCopyUrl } from "./identity-proofing";

describe("proofingDocumentCopyUrl", () => {
  it("asks for the copy in the wallet's language", () => {
    const url = new URL(
      proofingDocumentCopyUrl("caesar-overheid", "ps_abc/1", "nl"),
      "https://wallet.test",
    );
    expect(url.pathname).toMatch(
      /\/orgs\/caesar-overheid\/identity-proofing\/requests\/ps_abc%2F1\/document-copy$/,
    );
    expect(url.searchParams.get("locale")).toBe("nl");
  });
});
