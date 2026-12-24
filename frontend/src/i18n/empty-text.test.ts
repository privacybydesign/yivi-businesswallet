import { expect, test } from "vitest";
import i18n, { loadLanguage } from ".";

// A text left empty on purpose shows nothing, not its key.
test("an empty text stays empty", async () => {
  await loadLanguage("en");
  const t = i18n.getFixedT("en");
  expect(t("identityProofingFlows.wizard.start.templates.empty.tag")).toBe("");
});
