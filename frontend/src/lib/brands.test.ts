import { describe, expect, it } from "vitest";
import type { ProofingBranding } from "../api/identity-proofing";
import type { OrgTheme } from "../api/theme";
import {
  BRAND_COLOR_FIELDS,
  EMPTY_BRAND,
  brandBranding,
  brandTheme,
  invalidBrandColor,
  mailLook,
  sameBrandFields,
} from "./brands";

const theme: OrgTheme = {
  configured: true,
  primaryColor: "#111111",
  accentColor: "#222222",
  textColor: "#333333",
  surfaceColor: "#444444",
  borderColor: "#555555",
  linkColor: "#666666",
  successColor: "#777777",
  warningColor: "#888888",
  errorColor: "#999999",
  sidebarColor: "#aaaaaa",
  topbarColor: "#bbbbbb",
  fontFamily: "Arial",
  logoUri: "/theme-logo",
};

const org: ProofingBranding = {
  displayName: "Acme",
  primaryColor: "",
  supportContact: "help@acme.example",
  privacyUrl: "https://acme.example/privacy",
  logoUri: "/theme-logo",
  hidePoweredBy: true,
  showTheme: false,
};

describe("brandTheme", () => {
  it("puts the brand's colours and font over the theme, the header over the top bar", () => {
    const got = brandTheme(
      theme,
      {
        ...EMPTY_BRAND,
        primaryColor: "#0055aa",
        headerColor: "#ffcc00",
        fontFamily: "Inter",
      },
      "",
    );
    expect(got.primaryColor).toBe("#0055aa");
    expect(got.topbarColor).toBe("#ffcc00");
    expect(got.fontFamily).toBe("Inter");
    expect(got.accentColor).toBe(theme.accentColor);
    expect(got.sidebarColor).toBe(theme.sidebarColor);
    expect(got.logoUri).toBe(theme.logoUri);
  });

  it("keeps the theme's colour for an invalid one, and takes the brand's logo", () => {
    const got = brandTheme(
      theme,
      { ...EMPTY_BRAND, linkColor: "blue" },
      "/brand-logo",
    );
    expect(got.linkColor).toBe(theme.linkColor);
    expect(got.logoUri).toBe("/brand-logo");
  });

  it("maps every brand colour onto a theme colour", () => {
    expect(BRAND_COLOR_FIELDS.map(({ field }) => field).sort()).toEqual(
      Object.keys(EMPTY_BRAND)
        .filter((key) => key.endsWith("Color"))
        .sort(),
    );
  });
});

describe("brandBranding", () => {
  it("shows the brand's name and colour over the org's, with the theme on", () => {
    const got = brandBranding(
      org,
      { ...EMPTY_BRAND, displayName: " Klant ", primaryColor: "#0055aa" },
      "",
    );
    expect(got.displayName).toBe("Klant");
    expect(got.primaryColor).toBe("#0055aa");
    expect(got.supportContact).toBe(org.supportContact);
    expect(got.hidePoweredBy).toBe(true);
    expect(got.showTheme).toBe(true);
  });
});

describe("brand form", () => {
  it("finds an invalid colour and compares fields", () => {
    expect(invalidBrandColor({ ...EMPTY_BRAND, linkColor: "red" })).toBe(true);
    expect(invalidBrandColor({ ...EMPTY_BRAND, linkColor: "#aa0000" })).toBe(
      false,
    );
    expect(sameBrandFields(EMPTY_BRAND, { ...EMPTY_BRAND })).toBe(true);
    expect(
      sameBrandFields(EMPTY_BRAND, { ...EMPTY_BRAND, fontFamily: "Inter" }),
    ).toBe(false);
  });
});

describe("mailLook", () => {
  it("sends the brand's mail colours and font, an invalid colour as empty", () => {
    expect(
      mailLook({
        ...EMPTY_BRAND,
        linkColor: "#123456",
        textColor: "dark",
        fontFamily: "Georgia, serif",
      }),
    ).toEqual({
      textColor: "",
      surfaceColor: "",
      linkColor: "#123456",
      fontFamily: "Georgia, serif",
    });
  });
});
