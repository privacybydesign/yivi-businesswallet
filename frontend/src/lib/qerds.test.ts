import { describe, expect, it } from "vitest";
import i18n, { SUPPORTED_LANGUAGES } from "../i18n";
import { credentialOfferStatusTone, evidenceTypeKey } from "./qerds";

// The WE BUILD CS-15 §15.2 event types.
const CS15_EVENTS = [
  "submission_accepted",
  "submission_rejected",
  "relay_accepted",
  "relay_rejected",
  "relay_forwarded",
  "delivery_attempted",
  "delivery_confirmed",
  "delivery_failed",
  "delivery_expired",
  "retrieval_confirmed",
  "retrieval_timeout",
  "acceptance_confirmed",
  "acceptance_rejected",
];

describe("evidenceTypeKey", () => {
  it("names a CS-15 event by its camel-cased key", () => {
    expect(evidenceTypeKey("relay_forwarded")).toBe(
      "qerds.evidence.types.relayForwarded",
    );
  });

  it("labels every CS-15 event in every language", () => {
    for (const language of SUPPORTED_LANGUAGES) {
      for (const event of CS15_EVENTS) {
        const key = evidenceTypeKey(event);
        expect(key, event).not.toBeNull();
        expect(
          i18n.exists(key ?? "", { lng: language }),
          `${language} ${event}`,
        ).toBe(true);
      }
    }
  });

  it("has no key for an event type CS-15 does not define", () => {
    expect(evidenceTypeKey("x_future_event")).toBeNull();
  });
});

describe("credentialOfferStatusTone", () => {
  it("reads an accepted offer as success", () => {
    expect(credentialOfferStatusTone("accepted")).toBe("green");
  });

  it("reads a declined offer as an error", () => {
    expect(credentialOfferStatusTone("declined")).toBe("red");
  });

  it("reads an offer the issuer refused as an error", () => {
    expect(credentialOfferStatusTone("failed")).toBe("red");
  });

  it("reads pending, accepting and an unqueued offer (no status) as amber", () => {
    expect(credentialOfferStatusTone("pending")).toBe("amber");
    expect(credentialOfferStatusTone("accepting")).toBe("amber");
    expect(credentialOfferStatusTone("")).toBe("amber");
  });
});
