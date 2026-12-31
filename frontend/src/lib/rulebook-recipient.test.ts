import { describe, expect, it } from "vitest";
import { mayAskRecipient, recipientRequestState } from "./rulebook-recipient";

describe("recipientRequestState", () => {
  it("is none when the issuer never asked", () => {
    expect(recipientRequestState(null)).toBe("none");
    expect(recipientRequestState(undefined)).toBe("none");
  });

  it("is the request's status otherwise", () => {
    expect(recipientRequestState({ status: "sent" })).toBe("sent");
  });
});

describe("mayAskRecipient", () => {
  it("offers asking when no answer can still come", () => {
    expect(mayAskRecipient("none")).toBe(true);
    expect(mayAskRecipient("failed")).toBe(true);
    expect(mayAskRecipient("expired")).toBe(true);
  });

  it("does not offer asking while waiting or once answered", () => {
    expect(mayAskRecipient("sent")).toBe(false);
    expect(mayAskRecipient("completed")).toBe(false);
  });
});
