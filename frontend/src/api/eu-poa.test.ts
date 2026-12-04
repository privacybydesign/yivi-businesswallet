import { describe, expect, it } from "vitest";
import { euPoaOutcomeSchema } from "./eu-poa";

describe("euPoaOutcomeSchema", () => {
  it("reads every power that failed", () => {
    const parsed = euPoaOutcomeSchema.parse({
      issued: [],
      failed: [{ power: "A" }, { power: "B" }],
    });
    expect(parsed.failed?.map((f) => f.power)).toEqual(["A", "B"]);
  });
});
