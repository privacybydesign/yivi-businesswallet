import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import i18n from "../i18n";
import type { ProofingRequest } from "../api/identity-proofing";
import {
  REVIEW_REASON_MAX_CHARS,
  proofingRejectionReason,
} from "./identity-proofing";
import {
  REJECT_REASONS,
  addressReviewWhys,
  answerBy,
  nextPart,
  decidedParts,
  isClosedSession,
  askedAt,
  askedLine,
  automaticChecks,
  checkDecisionInput,
  checkDecisionProblems,
  closedAt,
  closedRequests,
  diplomasReviewWhys,
  employmentReviewWhys,
  isAddressReview,
  ownReview,
  personName,
  provenWithParts,
  reviewCounts,
  reviewTabFrom,
  uncheckedSeals,
  SEAL_REFUSAL_KEYS,
  sealCheckState,
  sealChecksOf,
  stepReviewOf,
  waitingParts,
  waitingOfTab,
  reasonProblem,
  waitingOldestFirst,
  WALLET_REVIEW_REASONS,
  walletReviewReason,
  CHECK_REVIEW_CODES,
  checkReviewReasons,
  checkReviewText,
  compareReadings,
  reviewComparisons,
  reviewReadings,
  reviewSteps,
  valueOnceApproved,
} from "./proofing-reviews";

const t = i18n.getFixedT("en");

function request(over: Partial<ProofingRequest> = {}): ProofingRequest {
  return {
    id: "r1",
    requestedByName: "Sam",
    external: true,
    subjectName: "Noor",
    subjectEmail: "noor@example.org",
    flowId: "f1",
    flowName: "Ticket",
    status: "needs_review",
    linkExpiresAt: "2026-10-30T00:00:00Z",
    createdAt: "2026-10-16T14:00:00Z",
    completedAt: "2026-10-16T14:40:00Z",
    diplomaMode: "off",
    diplomas: [],
    addressMode: "off",
    employmentMode: "off",
    expectedSubject: false,
    flowKind: "identity",
    ...over,
  };
}

describe("reviewTabFrom", () => {
  it("reads a known tab and falls back to all", () => {
    expect(reviewTabFrom("closed")).toBe("closed");
    expect(reviewTabFrom("data")).toBe("data");
    expect(reviewTabFrom("nope")).toBe("all");
    expect(reviewTabFrom(null)).toBe("all");
  });
});

describe("waitingOldestFirst", () => {
  it("orders by when each went to review, longest first", () => {
    const newer = request({ id: "newer", completedAt: "2026-10-19T10:05:00Z" });
    const older = request({ id: "older", completedAt: "2026-10-16T14:40:00Z" });
    expect(waitingOldestFirst([newer, older]).map((r) => r.id)).toEqual([
      "older",
      "newer",
    ]);
  });

  it("counts from the request when it has no end yet", () => {
    const noEnd = request({
      id: "noend",
      completedAt: undefined,
      createdAt: "2026-10-01T00:00:00Z",
    });
    const dated = request({ id: "dated", completedAt: "2026-10-16T14:40:00Z" });
    expect(waitingOldestFirst([dated, noEnd]).map((r) => r.id)).toEqual([
      "noend",
      "dated",
    ]);
  });

  it("drops what no longer waits: expired, decided or purged", () => {
    const kept = request({ id: "kept" });
    const others = [
      request({ id: "expired", status: "expired" }),
      request({ id: "approved", status: "approved" }),
      request({ id: "purged", purgedAt: "2026-10-18T00:00:00Z" }),
    ];
    expect(waitingOldestFirst([...others, kept]).map((r) => r.id)).toEqual([
      "kept",
    ]);
  });
});

describe("review tabs", () => {
  const check = request({ id: "check" });
  const access = request({ id: "access", flowKind: "data_access" });
  const erasure = request({ id: "erasure", flowKind: "data_erasure" });
  const address = request({
    id: "address",
    status: "approved",
    addressReview: "pending",
  });
  const waiting = [check, address, access, erasure];

  it("counts every session once, and each tab its own", () => {
    expect(
      reviewCounts({
        counts: {
          identity: 2,
          address: 2,
          employment: 1,
          diplomas: 0,
          data_request: 2,
        },
        sessions: 5,
        stepSessions: 2,
      }),
    ).toEqual({ all: 5, checks: 2, steps: 2, data: 2 });
  });

  it("lists a session with its identity and a step in both tabs", () => {
    const both = request({ id: "both", addressReview: "pending" });
    expect(waitingOfTab("checks", [both]).map((r) => r.id)).toEqual(["both"]);
    expect(waitingOfTab("steps", [both]).map((r) => r.id)).toEqual(["both"]);
  });

  it("lists each kind under its own tab, and none under closed", () => {
    expect(waitingOfTab("all", waiting)).toHaveLength(4);
    expect(waitingOfTab("checks", waiting).map((r) => r.id)).toEqual(["check"]);
    expect(waitingOfTab("steps", waiting).map((r) => r.id)).toEqual([
      "address",
    ]);
    expect(waitingOfTab("data", waiting).map((r) => r.id)).toEqual([
      "access",
      "erasure",
    ]);
    expect(waitingOfTab("closed", waiting)).toEqual([]);
  });
});

describe("closedRequests", () => {
  it("keeps data requests that ended, the latest first", () => {
    const early = request({
      id: "early",
      flowKind: "data_erasure",
      status: "approved",
      completedAt: "2026-10-17T09:00:00Z",
    });
    const late = request({
      id: "late",
      flowKind: "data_access",
      status: "rejected",
      completedAt: "2026-10-18T09:00:00Z",
    });
    const waiting = request({ id: "waiting", flowKind: "data_access" });
    const automatic = request({ id: "auto", status: "approved" });
    expect(
      closedRequests([early, waiting, automatic, late]).map((r) => r.id),
    ).toEqual(["late", "early"]);
  });

  it("lists one that ended without a reviewer, with its error code", () => {
    const lapsed = request({
      id: "lapsed",
      flowKind: "data_erasure",
      status: "rejected",
      errorCode: "REVIEW_LAPSED",
    });
    const faceMismatch = request({
      id: "face",
      flowKind: "data_access",
      status: "rejected",
      errorCode: "FACE_NO_MATCH",
    });
    const closed = closedRequests([lapsed, faceMismatch]);
    expect(closed.map((r) => r.errorCode).sort()).toEqual([
      "FACE_NO_MATCH",
      "REVIEW_LAPSED",
    ]);
  });

  it("lists a decided address by when it was decided, not a waiting one", () => {
    const data = request({
      id: "data",
      flowKind: "data_access",
      status: "approved",
      completedAt: "2026-10-18T09:00:00Z",
    });
    const decided = request({
      id: "decided",
      status: "approved",
      addressReview: "rejected",
      completedAt: "2026-10-16T09:00:00Z",
      addressReviewedAt: "2026-10-19T09:00:00Z",
    });
    const waiting = request({
      id: "waiting",
      status: "approved",
      addressReview: "pending",
    });
    const closed = closedRequests([data, waiting, decided]);
    expect(closed.map((r) => r.id)).toEqual(["decided", "data"]);
    expect(closedAt(decided)).toBe("2026-10-19T09:00:00Z");
  });
});

describe("closed copy", () => {
  const KEYS = [
    "identityProofing.reviews.notWaiting.approved",
    "identityProofing.reviews.notWaiting.rejected",
    "identityProofing.reviews.dataRequest.found.closed",
  ] as const;

  it.each(["en", "nl"])("names no reviewer in %s", (language) => {
    const translate = i18n.getFixedT(language);
    for (const key of KEYS) {
      expect(translate(key)).not.toMatch(/review|beoordel/i);
    }
  });
});

describe("personName", () => {
  it("is the person's name, else a word for a purged one", () => {
    expect(personName(request(), t)).toBe("Noor");
    expect(personName(request({ subjectName: "", subjectEmail: "" }), t)).toBe(
      "Purged",
    );
  });
});

describe("askedLine", () => {
  const when = "16 Oct 2026";

  it("says who asked and when", () => {
    expect(askedLine(request(), when, t)).toBe("Asked by Noor on 16 Oct 2026.");
  });

  it("leaves out the name of a purged request", () => {
    const purged = request({ subjectName: "", subjectEmail: "" });
    expect(askedLine(purged, when, t)).toBe("Asked on 16 Oct 2026.");
  });
});

describe("askedAt", () => {
  it("is when a waiting request reached review, its month's start", () => {
    expect(askedAt(request({ flowKind: "data_erasure" }))).toBe(
      "2026-10-16T14:40:00Z",
    );
  });

  it("is when a closed one was made: the decision overwrote the other", () => {
    expect(
      askedAt(request({ flowKind: "data_erasure", status: "approved" })),
    ).toBe("2026-10-16T14:00:00Z");
  });
});

describe("ownReview", () => {
  const check = request({ requestedById: "sam", subjectUserId: "alex" });

  const reader = (id: string, reviewsOwn = false) => ({ id, reviewsOwn });

  it("is a check the reader sent or that is about them", () => {
    expect(ownReview(check, reader("sam"))).toBe("sent");
    expect(ownReview(check, reader("alex"))).toBe("subject");
    expect(ownReview(check, reader("anna"))).toBeUndefined();
    expect(ownReview(check, undefined)).toBeUndefined();
  });

  it("is never a data request, which its link's sender may decide", () => {
    expect(
      ownReview({ ...check, flowKind: "data_erasure" }, reader("sam")),
    ).toBeUndefined();
  });

  it("is none for a reader the backend lets decide their own", () => {
    expect(ownReview(check, reader("sam", true))).toBeUndefined();
  });
});

describe("answerBy", () => {
  const purgeAt = "2026-11-15T14:40:00Z";

  it("is when a data request in review lapses", () => {
    expect(answerBy(request({ flowKind: "data_erasure", purgeAt }))).toBe(
      purgeAt,
    );
  });

  it("is when a waiting step review lapses", () => {
    const due = "2026-11-13T10:00:00Z";
    expect(
      answerBy(
        request({
          status: "approved",
          employmentReview: "pending",
          stepReviewDueAt: due,
        }),
      ),
    ).toBe(due);
  });

  it("is absent for a check, and for a request already decided", () => {
    expect(answerBy(request({ purgeAt }))).toBeUndefined();
    expect(
      answerBy(
        request({ flowKind: "data_access", status: "approved", purgeAt }),
      ),
    ).toBeUndefined();
  });
});

describe("check decision", () => {
  const base = {
    choice: "approve" as const,
    rejectReason: "someoneElse" as const,
    reason: "Matches",
  };

  it("needs a choice and a reason", () => {
    expect(
      checkDecisionProblems({ ...base, choice: undefined, reason: "  " }),
    ).toEqual(["choice", "reason"]);
    expect(checkDecisionProblems(base)).toEqual([]);
  });

  it("refuses a reason longer than the service takes", () => {
    const reason = "x".repeat(REVIEW_REASON_MAX_CHARS + 1);
    expect(checkDecisionProblems({ ...base, reason })).toEqual([
      "reasonTooLong",
    ]);
    expect(
      checkDecisionProblems({
        ...base,
        reason: "x".repeat(REVIEW_REASON_MAX_CHARS),
      }),
    ).toEqual([]);
  });

  it("sends an approval without an error code", () => {
    expect(checkDecisionInput({ ...base, reason: " Looks right " })).toEqual({
      decision: "approve",
      reason: "Looks right",
    });
  });

  it("sends a rejection with the code of what is wrong", () => {
    expect(
      checkDecisionInput({
        ...base,
        choice: "reject",
        rejectReason: "altered",
      }),
    ).toEqual({
      decision: "reject",
      reason: "Matches",
      errorCode: "REVIEW_ALTERED",
    });
  });

  it("names what a reviewer found with the reviewer's own codes", () => {
    // A wallet code would mean something else: IDENTITY_MISMATCH hides the
    // session from a later data request, DOC_TAMPERED is the chip check's.
    const codes = REJECT_REASONS.map(({ errorCode }) => errorCode);
    expect(codes).toEqual([
      "REVIEW_NOT_HOLDER",
      "REVIEW_ALTERED",
      "EVIDENCE_NOT_AS_REQUESTED",
      undefined,
    ]);
  });

  it("sends no code for something else, so the service uses its own", () => {
    expect(
      checkDecisionInput({ ...base, choice: "reject", rejectReason: "other" }),
    ).toEqual({ decision: "reject", reason: "Matches" });
  });

  it("names every code the service accepts and the page can word", () => {
    for (const { errorCode } of REJECT_REASONS) {
      if (errorCode === undefined) continue;
      expect(errorCode).toMatch(/^[A-Z0-9_]{1,64}$/);
      // An unknown code is shown as is: a worded one differs from it.
      expect(proofingRejectionReason(errorCode, t)).not.toBe(errorCode);
    }
  });
});

describe("automaticChecks", () => {
  // Null is a check the flow asked for and did not get; absent, one it never
  // asked for.
  it("shows an asked-for check it did not get as not performed", () => {
    expect(
      automaticChecks({
        type: "document_photo",
        liveness: null,
        faceMatch: null,
      }),
    ).toEqual([
      { key: "livePerson", outcome: "notPerformed" },
      { key: "faceMatch", outcome: "notPerformed" },
    ]);
  });

  it("lists the checks the engine reported, in the page's order", () => {
    expect(
      automaticChecks({
        type: "document",
        passiveAuth: "valid",
        activeAuth: "not_performed",
        liveness: "passed",
        faceMatch: 0.87,
      }),
    ).toEqual([
      { key: "chipGenuine", outcome: "passed" },
      { key: "chipNotCopy", outcome: "notPerformed" },
      { key: "livePerson", outcome: "passed" },
      { key: "faceMatch", outcome: undefined, score: 0.87 },
    ]);
  });

  it.each([
    ["authentic", "passed"],
    ["doubtful", "doubtful"],
    ["fake", "failed"],
    ["", "notPerformed"],
  ] as const)(
    "lists the document scan's own checks (verdict %s)",
    (verdict, outcome) => {
      expect(
        automaticChecks({
          type: "document_photo",
          documentCheck: { verdict, fields: "valid", zones: "invalid" },
        }),
      ).toEqual([
        { key: "documentGenuine", outcome },
        { key: "documentFields", outcome: "passed" },
        { key: "documentZones", outcome: "failed" },
      ]);
    },
  );

  it.each([
    [true, "passed"],
    [false, "failed"],
  ] as const)(
    "says whether the face matched (%s) when the flow asks no score",
    (faceMatched, outcome) => {
      expect(automaticChecks({ type: "document", faceMatched })).toEqual([
        { key: "faceMatch", outcome },
      ]);
    },
  );

  it("shows a document scan it did not get as not performed", () => {
    expect(
      automaticChecks({ type: "document_photo", documentCheck: null }),
    ).toEqual([{ key: "documentGenuine", outcome: "notPerformed" }]);
  });

  it("leaves out what the engine did not report or words unknown", () => {
    expect(automaticChecks({ type: "document", liveness: "mystery" })).toEqual(
      [],
    );
    expect(automaticChecks(undefined)).toEqual([]);
  });
});

describe("provenWithParts", () => {
  it("names the chip read and the face match when the evidence has them", () => {
    expect(
      provenWithParts({
        type: "document",
        passiveAuth: "valid",
        faceMatch: 0.9,
      }),
    ).toEqual(["chip", "faceMatch"]);
    expect(
      provenWithParts({ type: "reference_photo", faceMatch: 0.9 }),
    ).toEqual(["faceMatch"]);
    expect(provenWithParts({ type: "document", faceMatched: true })).toEqual([
      "faceMatch",
    ]);
    expect(provenWithParts(undefined)).toEqual([]);
  });

  it("leaves out a part the flow asked for and did not get", () => {
    expect(
      provenWithParts({ type: "document", passiveAuth: null, faceMatch: null }),
    ).toEqual([]);
  });
});

describe("address reviews", () => {
  const address = request({
    id: "address",
    status: "approved",
    addressMode: "required",
    addressReview: "pending",
    completedAt: "2026-10-17T09:00:00Z",
  });

  it("waits while the address is pending, beside the checks in review", () => {
    const decided = request({
      id: "decided",
      status: "approved",
      addressReview: "confirmed",
    });
    expect(
      waitingOldestFirst([address, decided, request()]).map((r) => r.id),
    ).toEqual(["r1", "address"]);
  });

  it("asks for a reason of at most the bound", () => {
    expect(reasonProblem("  ")).toBe("reason");
    expect(reasonProblem("x".repeat(REVIEW_REASON_MAX_CHARS + 1))).toBe(
      "reasonTooLong",
    );
    expect(reasonProblem(" moved last month ")).toBeUndefined();
  });

  it("is an address review only once the check is decided", () => {
    expect(isAddressReview(address)).toBe(true);
    expect(isAddressReview(request())).toBe(false);
    expect(
      isAddressReview(request({ flowKind: "data_access", status: "approved" })),
    ).toBe(false);
  });
});

// The wallet's own review reasons are the ones backend/internal/proofing
// opens a review with, both ways.
describe("wallet review reasons mirror the backend", () => {
  const source = readFileSync(
    fileURLToPath(
      new URL(
        "../../../backend/internal/proofing/employment.go",
        import.meta.url,
      ),
    ),
    "utf8",
  );
  const backend = [...source.matchAll(/\bReview[A-Z]\w*\s*= "(\w+)"/g)].map(
    (m) => m[1],
  );

  it("has every backend reason and no other", () => {
    expect(backend.length).toBeGreaterThan(0);
    expect([...WALLET_REVIEW_REASONS].sort()).toEqual(backend.sort());
  });

  it("reads only a known reason", () => {
    expect(walletReviewReason({ reviewReason: "current_benefit" })).toBe(
      "current_benefit",
    );
    expect(walletReviewReason({ reviewReason: "other" })).toBeUndefined();
    expect(walletReviewReason({})).toBeUndefined();
  });
});

describe("step review whys", () => {
  const at = (
    verification: "registered" | "registered_mismatch" | "verified",
  ) =>
    ({
      street: "Kerkstraat",
      houseNumber: "12",
      postalCode: "6511AB",
      city: "Nijmegen",
      country: "Nederland",
      verification,
    }) as const;

  it("names the registered address on a flow that reviews every one", () => {
    expect(addressReviewWhys({ address: at("registered") })).toEqual([
      "addressAlways",
    ]);
    expect(addressReviewWhys({ address: at("registered_mismatch") })).toEqual([
      "addressMismatch",
    ]);
    expect(addressReviewWhys({ address: at("verified") })).toEqual(["address"]);
    expect(addressReviewWhys({})).toEqual(["address"]);
  });

  it("tells the flow reviews every address next to the address's own reason", () => {
    const addressMode = "always_review" as const;
    expect(
      addressReviewWhys({ addressMode, address: at("registered_mismatch") }),
    ).toEqual(["addressMismatch", "addressAlways"]);
    expect(addressReviewWhys({ addressMode, address: at("verified") })).toEqual(
      ["address", "addressAlways"],
    );
    expect(
      addressReviewWhys({ addressMode, address: at("registered") }),
    ).toEqual(["addressAlways"]);
  });

  it("tells a seal could not be checked, before the flow's rule", () => {
    expect(
      diplomasReviewWhys({ diplomaMode: "required", uncheckedDiplomas: 1 }),
    ).toEqual(["sealUnchecked"]);
    expect(
      diplomasReviewWhys({
        diplomaMode: "always_review",
        uncheckedDiplomas: 1,
      }),
    ).toEqual(["sealUnchecked", "diplomasAlways"]);
    expect(diplomasReviewWhys({ diplomaMode: "always_review" })).toEqual([
      "diplomasAlways",
    ]);
    expect(
      employmentReviewWhys({
        employmentMode: "required",
        uncheckedEmployment: true,
      }),
    ).toEqual(["sealUnchecked"]);
    expect(
      employmentReviewWhys({
        employmentMode: "always_review",
        uncheckedEmployment: true,
      }),
    ).toEqual(["sealUnchecked", "employmentAlways"]);
  });

  it("reads the statement's reason before the flow's", () => {
    expect(
      employmentReviewWhys({
        reviewReason: "current_benefit",
        employmentMode: "always_review",
      }),
    ).toEqual(["current_benefit", "employmentAlways"]);
    expect(employmentReviewWhys({ employmentMode: "always_review" })).toEqual([
      "employmentAlways",
    ]);
    expect(employmentReviewWhys({ employmentMode: "required" })).toEqual([
      "no_current_employment",
    ]);
  });

  it("lists everything on the statement that sends it to review", () => {
    const relation = {
      employer: "UWV",
      payrollTaxNumber: "",
      contractForm: "",
      from: "2026-01-01",
      to: "2026-12-01",
    };
    expect(
      employmentReviewWhys({
        reviewReason: "no_current_employment",
        employmentMode: "required",
        employment: {
          statementDate: "2026-12-30",
          employed: false,
          relations: [
            { ...relation, kind: "other_income" },
            { ...relation, kind: "benefit" },
          ],
        },
      }),
    ).toEqual([
      "no_current_employment",
      "current_benefit",
      "current_other_income",
    ]);
  });

  it("has copy for every why in the list and on the review pages", () => {
    for (const why of [
      "address",
      "addressMismatch",
      "addressAlways",
      "employmentAlways",
      "diplomasAlways",
      "sealUnchecked",
    ]) {
      expect(i18n.exists(`identityProofing.reviews.why.${why}`)).toBe(true);
    }
    for (const key of ["why", "whyMismatch", "whyAlways"]) {
      expect(i18n.exists(`identityProofing.reviews.address.${key}`)).toBe(true);
    }
    expect(i18n.exists("identityProofing.reviews.employment.whyAlways")).toBe(
      true,
    );
    expect(i18n.exists("identityProofing.reviews.why.diplomasAlways")).toBe(
      true,
    );
    expect(i18n.exists("identityProofing.reviews.diplomas.whyAlways")).toBe(
      true,
    );
  });
});

describe("checkReviewReasons", () => {
  it("lists every reason, the flow's rule last and once", () => {
    const doubt = { code: "document_doubtful", score: 0.62 };
    const always = { code: "flow_always_review" };
    expect(checkReviewReasons({})).toEqual([]);
    expect(checkReviewReasons({ flowAlwaysReview: true })).toEqual([always]);
    expect(
      checkReviewReasons({
        flowAlwaysReview: true,
        checkReviewReasons: [doubt, always],
      }),
    ).toEqual([doubt, always]);
    expect(
      checkReviewReasons({ checkReviewReasons: [{ code: "mystery" }] }),
    ).toEqual([]);
  });

  it("says what each reason is about", () => {
    const text = (
      reason: NonNullable<ProofingRequest["checkReviewReasons"]>[number],
    ): string[] =>
      checkReviewReasons({ checkReviewReasons: [reason] }).map((r) =>
        checkReviewText(r, "en", t),
      );
    const fields = ["surname", "date_of_birth"];
    expect(text({ code: "document_doubtful", score: 0.62 })).toEqual([
      "The document scan is 62% sure the document is genuine; it takes 90% to approve it",
    ]);
    expect(text({ code: "document_zones_mismatch", fields })).toEqual([
      "The MRZ and the printed text on the document differ: surname and date of birth",
    ]);
    expect(
      text({ code: "document_fields_invalid", fields: ["date_of_birth"] }),
    ).toEqual(["The document scan found an invalid value: date of birth"]);
    expect(
      text({
        code: "document_holder_unread",
        fields,
        comparedWith: "personal_data",
      }),
    ).toEqual([
      "Could not be compared with the registered data (BRP): surname and date of birth",
    ]);
    // A flow without the registered data never names the BRP.
    expect(
      text({
        code: "document_holder_unread",
        fields: ["surname"],
        comparedWith: "document",
      }),
    ).toEqual([
      "Could not be compared with the document shared from the Yivi app: surname",
    ]);
  });

  it("tells how the two readings of a value relate", () => {
    expect(compareReadings("JANSEN ANNA", "Jansen, Anna Maria")).toEqual({
      relation: "mrzShorter",
      missing: "Maria",
    });
    expect(compareReadings("VOORBEELDEN", "Voorbeeldenburg")).toEqual({
      relation: "mrzShorter",
      missing: "Voorbeeldenburg",
    });
    expect(
      compareReadings("VANDERBERG ANNA", "van der Berg Anna Maria").missing,
    ).toBe("Maria");
    expect(compareReadings("JANSEN ANNA MARIA", "Jansen Anna")).toEqual({
      relation: "printedShorter",
      missing: "MARIA",
    });
    expect(compareReadings("DE VRIES", "de Vriés").relation).toBe("same");
    // Letters the MRZ spells differently are not cut off.
    expect(compareReadings("MICHAL", "Michał").relation).toBe("different");
    expect(compareReadings("SOERENSEN", "Sørensen").relation).toBe("different");
    expect(compareReadings("2001-10-24", "24 OCT ?201").relation).toBe(
      "different",
    );
    expect(compareReadings("", "Jansen").relation).toBe("different");
  });

  it("tells the value an approval takes off a document photo", () => {
    const photo = {
      readOffPhoto: true,
      identity: {
        givenName: "ANNA",
        familyName: "JANSEN",
        birthDate: "2001-10-24",
      },
      evidence: [{ type: "document_photo", expiryDate: "2031-07-14" }],
    };
    expect(valueOnceApproved("surname", photo, t)).toBe("JANSEN");
    expect(valueOnceApproved("date_of_birth", photo, t)).toBe("2001-10-24");
    expect(valueOnceApproved("date_of_expiry", photo, t)).toBe("2031-07-14");
    // With the registered data the document is still the photographed one.
    const registered = { ...photo, evidence: [{ type: "yivi_disclosure" }] };
    expect(valueOnceApproved("given_names", registered, t)).toBe("ANNA");
    // Nothing released, or a value read off the chip or shared from Yivi.
    expect(valueOnceApproved("sex", photo, t)).toBeUndefined();
    expect(
      valueOnceApproved("surname", { ...photo, identity: undefined }, t),
    ).toBeUndefined();
    expect(
      valueOnceApproved("surname", { ...photo, readOffPhoto: undefined }, t),
    ).toBeUndefined();
    // An age check keeps the answer, not the date; the registered data's
    // answer does not come off the photo.
    const identity = { ageOver: { age: 18, over: true } };
    expect(
      valueOnceApproved("date_of_birth", { ...photo, identity }, t),
    ).toMatch(/18.*: Yes/);
    expect(
      valueOnceApproved("date_of_birth", { ...registered, identity }, t),
    ).toBeUndefined();
  });

  it("shows once what was read of each field a reason names", () => {
    const reasons = checkReviewReasons({
      checkReviewReasons: [
        { code: "document_fields_invalid", fields: ["date_of_birth"] },
        {
          code: "document_zones_mismatch",
          fields: ["date_of_birth", "surname", "personal_number"],
        },
        {
          code: "document_holder_unread",
          fields: ["given_names"],
          comparedWith: "document",
        },
      ],
    });
    const birth = {
      field: "date_of_birth",
      mrz: "2001-10-24",
      printed: "24 OCT ?201",
    };
    const surname = { field: "surname", mrz: "JANSEN", printed: "" };
    expect(reviewReadings(reasons, [surname, birth])).toEqual([
      { field: "date_of_birth", read: birth },
      { field: "surname", read: surname },
      // A BSN is named, its values never sent.
      { field: "personal_number", read: undefined },
    ]);
    expect(reviewReadings(reasons, undefined)).toHaveLength(3);
  });

  it("shows both values of each field held against shared data", () => {
    const reasons = checkReviewReasons({
      checkReviewReasons: [
        { code: "document_zones_mismatch", fields: ["sex"] },
        {
          code: "document_holder_unread",
          fields: ["date_of_birth"],
          comparedWith: "personal_data",
        },
        {
          code: "personal_data_mismatch",
          fields: ["surname"],
          comparedWith: "personal_data",
        },
      ],
    });
    const surname = {
      field: "surname",
      document: "JANSEN",
      compared: "de Vries",
      comparedWith: "personal_data",
    };
    expect(reviewComparisons(reasons, [surname])).toEqual([
      { field: "date_of_birth", read: undefined },
      { field: "surname", read: surname },
    ]);
  });

  it("has words for every reason without its details", () => {
    for (const code of CHECK_REVIEW_CODES) {
      expect(checkReviewText({ code }, "en", t)).not.toMatch(
        /identityProofing|\{\{/,
      );
    }
    for (const reason of WALLET_REVIEW_REASONS) {
      expect(i18n.exists(`identityProofing.reviews.why.${reason}`)).toBe(true);
      expect(i18n.exists(`identityProofing.reviews.check.why.${reason}`)).toBe(
        true,
      );
    }
  });
});

describe("waitingParts", () => {
  it("walks a session's waiting parts: identity, Verzekeringsbericht, address", () => {
    const all = request({
      employmentReview: "pending",
      addressReview: "pending",
    });
    expect(waitingParts(all)).toEqual(["identity", "employment", "address"]);
    expect(nextPart(all, "identity")).toBe("employment");
    expect(
      nextPart(
        request({ status: "approved", addressReview: "pending" }),
        "address",
      ),
    ).toBeUndefined();
    expect(waitingParts(request({ flowKind: "data_access" }))).toEqual([]);
  });

  it("puts the diplomas between the Verzekeringsbericht and the address", () => {
    const steps = request({
      status: "approved",
      employmentReview: "pending",
      diplomasReview: "pending",
      addressReview: "pending",
    });
    expect(waitingParts(steps)).toEqual(["employment", "diplomas", "address"]);
    expect(nextPart(steps, "employment")).toBe("diplomas");
    expect(
      stepReviewOf(request({ status: "approved", diplomasReview: "pending" })),
    ).toBe("diplomas");
  });
});

describe("reviewSteps", () => {
  it("lists the decided parts, then those that wait, at the first waiting", () => {
    expect(
      reviewSteps(
        request({ employmentReview: "pending", addressReview: "pending" }),
      ),
    ).toEqual({ parts: ["identity", "employment", "address"], current: 0 });
    expect(
      reviewSteps(
        request({
          status: "approved",
          identityReviewedAt: "2026-11-06T10:00:00Z",
          employmentReview: "rejected",
          addressReview: "pending",
        }),
      ),
    ).toEqual({ parts: ["identity", "employment", "address"], current: 2 });
  });

  it("leaves out an identity the engine decided", () => {
    expect(
      reviewSteps(request({ status: "approved", addressReview: "pending" })),
    ).toEqual({ parts: ["address"], current: 0 });
  });

  it("marks every part done once nothing waits", () => {
    expect(
      reviewSteps(
        request({
          status: "approved",
          identityReviewedAt: "2026-11-06T10:00:00Z",
          addressReview: "confirmed",
        }),
      ),
    ).toEqual({ parts: ["identity", "address"], current: 2 });
  });

  it("has no steps for a data request", () => {
    expect(reviewSteps(request({ flowKind: "data_access" }))).toEqual({
      parts: [],
      current: 0,
    });
  });
});

describe("a closed session", () => {
  it("is one row once every part is decided, closed at the last decision", () => {
    const both = request({
      status: "approved",
      identityReviewedAt: "2026-11-06T10:00:00Z",
      addressReview: "confirmed",
      addressReviewedAt: "2026-11-06T10:05:00Z",
    });
    expect(decidedParts(both)).toEqual(["identity", "address"]);
    expect(isClosedSession(both)).toBe(true);
    expect(closedAt(both)).toBe("2026-11-06T10:05:00Z");
  });

  it("is not closed while a part still waits", () => {
    const halfway = request({
      status: "approved",
      identityReviewedAt: "2026-11-06T10:00:00Z",
      addressReview: "pending",
    });
    expect(isClosedSession(halfway)).toBe(false);
  });
});

describe("uncheckedSeals", () => {
  it("counts a step's files whose seal waits", () => {
    expect(uncheckedSeals({ uncheckedDiplomas: 2 }, "diplomas")).toBe(2);
    expect(uncheckedSeals({}, "diplomas")).toBe(0);
    expect(uncheckedSeals({ uncheckedEmployment: true }, "employment")).toBe(1);
    expect(uncheckedSeals({ uncheckedDiplomas: 2 }, "employment")).toBe(0);
  });
});

describe("seal checks", () => {
  it("lists a step's files and reads where each stands", () => {
    const sealChecks = [
      {
        kind: "diplomas" as const,
        fileName: "a.pdf",
        outcome: "",
        uploadedAt: "",
      },
      {
        kind: "employment" as const,
        fileName: "b.pdf",
        outcome: "kept",
        uploadedAt: "",
      },
      {
        kind: "diplomas" as const,
        fileName: "c.pdf",
        outcome: "signature_invalid",
        uploadedAt: "",
      },
    ];
    expect(
      sealChecksOf({ sealChecks }, "diplomas").map((c) => c.fileName),
    ).toEqual(["a.pdf", "c.pdf"]);
    expect(sealChecksOf({}, "employment")).toEqual([]);
    expect(sealCheckState("")).toBe("waiting");
    expect(sealCheckState("kept")).toBe("kept");
    expect(sealCheckState("not_checked")).toBe("notChecked");
    expect(sealCheckState("duplicate")).toBe("refused");
  });

  it("explains every refusal the checks give", () => {
    const t = i18n.getFixedT("en");
    for (const reason of [
      "signature_invalid",
      "holder_mismatch",
      "not_a_diploma",
      "not_a_statement",
      "stale",
      "duplicate",
    ]) {
      const key = SEAL_REFUSAL_KEYS[reason];
      expect(key).toBeDefined();
      if (key !== undefined) expect(t(key)).not.toBe(key);
    }
  });
});
