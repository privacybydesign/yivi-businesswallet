import { BRAND_FIELD_KEYS } from "../api/identity-proofing";
import type {
  BrandingMailPreviewInput,
  ProofingBrand,
  ProofingBrandFields,
  ProofingBranding,
} from "../api/identity-proofing";
import type { OrgTheme, ThemeColorField } from "../api/theme";
import { isHexColor } from "./identity-proofing";

// The brand colours a form edits: only those a person visibly sees, each
// mapped to the theme colour it goes over. headerColor is the theme's top bar.
export const BRAND_COLOR_FIELDS = [
  { field: "primaryColor", over: "primaryColor" },
  { field: "headerColor", over: "topbarColor" },
  { field: "textColor", over: "textColor" },
  { field: "surfaceColor", over: "surfaceColor" },
  { field: "linkColor", over: "linkColor" },
] as const satisfies ReadonlyArray<{
  field: keyof ProofingBrandFields;
  over: ThemeColorField;
}>;

export type BrandColorField = (typeof BRAND_COLOR_FIELDS)[number]["field"];

export const EMPTY_BRAND: ProofingBrandFields = {
  displayName: "",
  supportContact: "",
  privacyUrl: "",
  primaryColor: "",
  headerColor: "",
  textColor: "",
  surfaceColor: "",
  linkColor: "",
  fontFamily: "",
};

export function brandFields(brand: ProofingBrand): ProofingBrandFields {
  return Object.fromEntries(
    BRAND_FIELD_KEYS.map((key) => [key, brand[key]]),
  ) as ProofingBrandFields;
}

export function sameBrandFields(
  a: ProofingBrandFields,
  b: ProofingBrandFields,
): boolean {
  return BRAND_FIELD_KEYS.every((key) => a[key] === b[key]);
}

// A colour the form holds that is neither empty nor #rrggbb.
export function invalidBrandColor(fields: ProofingBrandFields): boolean {
  return BRAND_COLOR_FIELDS.some(
    ({ field }) => fields[field] !== "" && !isHexColor(fields[field]),
  );
}

// The org theme with the brand's colours and font over it, each left empty or
// invalid the theme's: the look a session wearing the brand gets.
export function brandTheme(
  theme: OrgTheme,
  fields: ProofingBrandFields,
  logoUri: string,
): OrgTheme {
  const out = { ...theme, logoUri: logoUri || theme.logoUri };
  for (const { field, over } of BRAND_COLOR_FIELDS) {
    if (isHexColor(fields[field])) {
      out[over] = fields[field];
    }
  }
  if (fields.fontFamily) {
    out.fontFamily = fields.fontFamily;
  }
  return out;
}

// The org's branding with the brand's over it, as a session wearing it shows:
// the theme always, whatever the org's switch.
export function brandBranding(
  org: ProofingBranding,
  fields: ProofingBrandFields,
  logoUri: string,
): ProofingBranding {
  return {
    ...org,
    displayName: fields.displayName.trim() || org.displayName,
    primaryColor: isHexColor(fields.primaryColor)
      ? fields.primaryColor
      : org.primaryColor,
    supportContact: fields.supportContact.trim() || org.supportContact,
    privacyUrl: fields.privacyUrl.trim() || org.privacyUrl,
    logoUri: logoUri || org.logoUri,
    showTheme: true,
  };
}

// The brand's mail colours and font beside its main colour, each colour that
// is not #rrggbb left out.
export function mailLook(
  fields: ProofingBrandFields,
): NonNullable<BrandingMailPreviewInput["brandLook"]> {
  const hex = (value: string): string => (isHexColor(value) ? value : "");
  return {
    textColor: hex(fields.textColor),
    surfaceColor: hex(fields.surfaceColor),
    linkColor: hex(fields.linkColor),
    fontFamily: fields.fontFamily,
  };
}
