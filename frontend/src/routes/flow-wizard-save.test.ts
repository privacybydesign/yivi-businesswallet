import { describe, expect, it } from "vitest";
import { saveModes } from "./flow-wizard-save";
import type { FlowModes } from "../lib/flow-wizard";

describe("saveModes", () => {
  // The settings as the service holds them; address fails while down.
  function service(addressDown: boolean) {
    const held: FlowModes = {
      address: "off",
      diplomas: "off",
      employment: "off",
      vog: "off",
    };
    const state = { addressDown, held, finished: 0 };
    const save = (modes: FlowModes, saved: FlowModes): FlowModes => {
      let known = saved;
      saveModes(
        modes,
        saved,
        (setting, onSuccess) => {
          if (setting === "address" && state.addressDown) return;
          Object.assign(held, { [setting]: modes[setting] });
          onSuccess();
        },
        (setting) => {
          known = { ...known, [setting]: modes[setting] };
        },
        () => {
          state.finished++;
        },
      );
      return known;
    };
    return { state, save };
  }
  const off: FlowModes = {
    address: "off",
    diplomas: "off",
    employment: "off",
    vog: "off",
  };

  it("turns a setting off again after a later one failed", () => {
    const { state, save } = service(true);
    const known = save(
      { ...off, diplomas: "required", address: "required" },
      off,
    );
    expect(state.held.diplomas).toBe("required");
    expect(state.finished).toBe(0);

    state.addressDown = false;
    save({ ...off, address: "required" }, known);
    expect(state.held).toEqual({ ...off, address: "required" });
    expect(state.finished).toBe(1);
  });

  it("finishes at once when nothing changed", () => {
    const { state, save } = service(false);
    save(off, off);
    expect(state.finished).toBe(1);
  });
});
