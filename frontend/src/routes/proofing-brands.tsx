import { useState } from "react";
import { useTranslation } from "react-i18next";
import * as React from "react";
import {
  useDeleteBrandMutation,
  useProofingBrandsQuery,
  useProofingFlowsQuery,
  useSaveBrandMutation,
} from "../api/identity-proofing.queries";
import type {
  ProofingBrand,
  ProofingBrandFields,
  ProofingSettings,
} from "../api/identity-proofing";
import { absoluteApiUrl } from "../api/http";
import type { OrgTheme } from "../api/theme";
import {
  BRAND_COLOR_FIELDS,
  EMPTY_BRAND,
  brandBranding,
  brandFields,
  brandTheme,
  invalidBrandColor,
  mailLook,
  sameBrandFields,
} from "../lib/brands";
import type { BrandColorField } from "../lib/brands";
import { COLOR_FIELD_DEFAULTS, FONT_OPTIONS } from "../lib/theme";
import { isHexColor, proofingErrorMessage } from "../lib/identity-proofing";
import { useLogoPreview } from "../lib/use-logo-preview";
import { Button, Card, ConfirmDialog, Select } from "../ui";
import { BrandingPreviews } from "./branding-preview";
import {
  BrandingFields,
  CAPTION,
  ERROR,
  FALLBACK_PREVIEW_COLOR,
  HINT,
  LABEL,
} from "./proofing-branding-fields";
import type { BrandingDraft } from "./proofing-branding-fields";
import { InitialMark } from "./proofing-ui";
import { ColorField } from "./theme-settings";
import { UnsavedChanges } from "./unsaved-changes";

// The colour each brand colour falls back to, as its picker's seed: the org
// theme's, else the wallet's default.
function colorFallbacks(theme: OrgTheme): Record<BrandColorField, string> {
  return Object.fromEntries(
    BRAND_COLOR_FIELDS.map(({ field, over }) => [
      field,
      isHexColor(theme[over]) ? theme[over] : COLOR_FIELD_DEFAULTS[over],
    ]),
  ) as Record<BrandColorField, string>;
}

const COLOR_LABEL_KEYS = {
  primaryColor: "identityProofing.brands.colors.primary",
  headerColor: "identityProofing.brands.colors.header",
  textColor: "identityProofing.brands.colors.text",
  surfaceColor: "identityProofing.brands.colors.surface",
  linkColor: "identityProofing.brands.colors.link",
} as const satisfies Record<BrandColorField, string>;

const BRAND_COLORS = BRAND_COLOR_FIELDS.map(({ field }) => field);

// Settings › Branding's brands: one per customer the org white-labels for.
// A session sent with one wears it on the hosted page, in the mail and in the
// Idem app, over the org's branding. onEdit opens a brand's form, or a new
// one's.
export function BrandsSection({
  slug,
  onEdit,
}: Readonly<{
  slug: string;
  onEdit: (brand: ProofingBrand | "new") => void;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const brands = useProofingBrandsQuery(slug);
  const remove = useDeleteBrandMutation(slug);
  const [removing, setRemoving] = useState<ProofingBrand | null>(null);
  const setEditing = onEdit;

  return (
    <Card>
      <div className="border-line flex flex-wrap items-start justify-between gap-3 border-b px-6 py-5">
        <div className="min-w-0">
          <h2 className="font-display text-[17px] font-bold">
            {t("identityProofing.brands.title")}
          </h2>
          <p className={`${HINT} mt-1 max-w-[60ch]`}>
            {t("identityProofing.brands.hint")}
          </p>
        </div>
        <Button size="sm" onClick={() => setEditing("new")}>
          {t("identityProofing.brands.add")}
        </Button>
      </div>
      {brands.isError && brands.data === undefined && (
        <p role="alert" className={`${ERROR} px-6 py-5`}>
          {proofingErrorMessage(brands.error, t)}
        </p>
      )}
      {brands.data?.length === 0 && (
        <p className={`${HINT} px-6 py-5`}>
          {t("identityProofing.brands.none")}
        </p>
      )}
      {brands.data !== undefined && brands.data.length > 0 && (
        <ul className="divide-line divide-y">
          {brands.data.map((brand) => (
            <li
              key={brand.id}
              className="flex flex-wrap items-center gap-3 px-6 py-3"
            >
              <BrandMark brand={brand} />
              <span className="grow basis-44 text-[14px] font-semibold wrap-anywhere">
                {brand.displayName}
              </span>
              <Button
                size="sm"
                variant="secondary"
                onClick={() => setEditing(brand)}
              >
                {t("identityProofing.brands.edit")}
              </Button>
              <Button
                size="sm"
                variant="ghost"
                onClick={() => setRemoving(brand)}
              >
                {t("identityProofing.brands.remove")}
              </Button>
            </li>
          ))}
        </ul>
      )}
      {removing && (
        <ConfirmDialog
          title={t("identityProofing.brands.removeConfirm.title", {
            name: removing.displayName,
          })}
          message={t("identityProofing.brands.removeConfirm.message")}
          confirmLabel={t("identityProofing.brands.removeConfirm.confirm")}
          busy={remove.isPending}
          error={
            remove.isError ? proofingErrorMessage(remove.error, t) : undefined
          }
          onClose={() => setRemoving(null)}
          onConfirm={() =>
            remove.mutate(removing.id, { onSuccess: () => setRemoving(null) })
          }
        />
      )}
    </Card>
  );
}

// A brand's logo in the list, else its initial in its colour.
export function BrandMark({
  brand,
}: Readonly<{ brand: ProofingBrand }>): React.JSX.Element {
  if (brand.logoUri) {
    return (
      <img
        src={absoluteApiUrl(brand.logoUri)}
        alt=""
        className="bg-surface-3 h-9 w-9 shrink-0 rounded-md object-contain"
      />
    );
  }
  return (
    <InitialMark
      name={brand.displayName}
      color={
        isHexColor(brand.primaryColor)
          ? brand.primaryColor
          : FALLBACK_PREVIEW_COLOR
      }
      className="h-9 w-9 rounded-md text-[15px]"
    />
  );
}

// The form of one brand, new or saved, with the preview of what a session
// wearing it shows.
export function BrandEditor({
  slug,
  orgName,
  theme,
  settings,
  saved,
  onDone,
}: Readonly<{
  slug: string;
  orgName: string;
  theme: OrgTheme;
  settings: ProofingSettings;
  saved: ProofingBrand | undefined;
  onDone: () => void;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const flows = useProofingFlowsQuery(slug);
  const save = useSaveBrandMutation(slug);
  const start = saved ? brandFields(saved) : EMPTY_BRAND;
  const [fields, setFields] = useState<ProofingBrandFields>(start);
  const [logo, setLogo] = useState<File | null>(null);
  const [removeLogo, setRemoveLogo] = useState(false);
  const logoPreview = useLogoPreview(logo);
  const savedLogo = saved?.logoUri ? absoluteApiUrl(saved.logoUri) : "";
  const ownLogo = logoPreview ?? (removeLogo ? "" : savedLogo);

  const dirty = logo !== null || removeLogo || !sameBrandFields(fields, start);
  const nameMissing = fields.displayName.trim() === "";
  const invalid = invalidBrandColor(fields) || nameMissing;
  const change = (patch: Partial<ProofingBrandFields>): void =>
    setFields((f) => ({ ...f, ...patch }));

  const orgBranding = {
    ...settings.branding,
    primaryColor: theme.primaryColor,
    logoUri: theme.logoUri,
  };
  const draft: BrandingDraft = {
    displayName: fields.displayName,
    primaryColor: fields.primaryColor,
    supportContact: fields.supportContact,
    privacyUrl: fields.privacyUrl,
    logo,
    removeLogo,
  };
  const shownTheme = brandTheme(theme, fields, ownLogo);
  const shown = brandBranding(orgBranding, fields, ownLogo);
  const orgLabel = settings.branding.displayName || orgName;

  function submit(event: React.FormEvent): void {
    event.preventDefault();
    if (invalid || !dirty) {
      return;
    }
    save.mutate(
      {
        id: saved?.id,
        input: { ...fields, logo: logo ?? undefined, removeLogo },
      },
      { onSuccess: onDone },
    );
  }

  return (
    <div className="grid grid-cols-1 items-start gap-6 xl:grid-cols-[minmax(0,1.3fr)_minmax(0,1fr)]">
      <Card>
        <form onSubmit={submit} noValidate>
          <div className="border-line border-b px-6 py-4">
            <h2 className="font-display text-[17px] font-bold">
              {saved
                ? t("identityProofing.brands.editTitle", {
                    name: saved.displayName,
                  })
                : t("identityProofing.brands.newTitle")}
            </h2>
            <p className={`${HINT} mt-1`}>
              {t("identityProofing.brands.editHint")}
            </p>
          </div>
          <BrandingFields
            idPrefix="brand"
            draft={draft}
            onChange={(patch) => {
              const { logo: file, removeLogo: drop, ...text } = patch;
              if (file !== undefined) {
                setLogo(file);
              }
              if (drop !== undefined) {
                setRemoveLogo(drop);
              }
              change(text);
            }}
            logo={{
              uri: ownLogo || theme.logoUri,
              source: logoSource(ownLogo, theme.logoUri),
            }}
            fallbackName={orgLabel}
            hideColor
            placeholders={{
              displayName: t("identityProofing.brands.namePlaceholder"),
              color: "",
              support:
                settings.branding.supportContact ||
                t("identityProofingFlows.branding.orgEmpty"),
              privacy:
                settings.branding.privacyUrl ||
                t("identityProofingFlows.branding.orgEmpty"),
            }}
          />
          <section className="border-line flex flex-col gap-4 border-t px-6 py-5">
            <div>
              <h3 className={LABEL}>{t("identityProofing.brands.look")}</h3>
              <p className={`${HINT} mt-1`}>
                {t("identityProofing.brands.lookHint")}
              </p>
            </div>
            <ColorGrid
              colors={BRAND_COLORS}
              fields={fields}
              fallbacks={colorFallbacks(theme)}
              onChange={change}
            >
              <span className={CAPTION}>
                {t("identityProofing.brands.font")}
              </span>
              <Select
                className="w-full max-w-[220px]"
                value={fields.fontFamily}
                onChange={(e) => change({ fontFamily: e.target.value })}
                aria-label={t("identityProofing.brands.font")}
                style={{ fontFamily: fields.fontFamily || undefined }}
              >
                {FONT_OPTIONS.map((option) => (
                  <option
                    key={option.name}
                    value={option.value}
                    style={{ fontFamily: option.value || undefined }}
                  >
                    {option.value
                      ? option.name
                      : t("identityProofing.brands.orgFont")}
                  </option>
                ))}
              </Select>
            </ColorGrid>
            {invalidBrandColor(fields) && (
              <p role="alert" className={ERROR}>
                {t("identityProofing.branding.colorInvalid")}
              </p>
            )}
          </section>
          {save.isError && (
            <p role="alert" className={`${ERROR} px-6 pb-5`}>
              {proofingErrorMessage(save.error, t)}
            </p>
          )}
          <div className="border-line flex flex-wrap items-center justify-end gap-2 border-t px-6 py-4">
            {nameMissing && (
              <p className={`${HINT} mr-auto`}>
                {t("identityProofing.brands.nameRequired")}
              </p>
            )}
            <Button
              type="button"
              variant="secondary"
              disabled={save.isPending}
              onClick={onDone}
            >
              {t("identityProofing.brands.back")}
            </Button>
            <Button
              type="submit"
              loading={save.isPending}
              disabled={!dirty || invalid}
            >
              {t("identityProofing.brands.save")}
            </Button>
          </div>
        </form>
      </Card>
      <BrandingPreviews
        slug={slug}
        orgName={orgName}
        name={shown.displayName || orgName}
        branding={shown}
        theme={shownTheme}
        flow={flows.data?.find((flow) => flow.default)}
        dataRetentionDays={settings.dataRetentionDays}
        sessionTtlSeconds={settings.sessionTtlSeconds}
        mail={{
          brand: true,
          brandId: saved?.id,
          brandLook: mailLook(fields),
          displayName: fields.displayName,
          primaryColor: isHexColor(fields.primaryColor)
            ? fields.primaryColor
            : "",
          supportContact: fields.supportContact,
          privacyUrl: fields.privacyUrl,
          logo: logo ?? undefined,
          removeLogo,
        }}
      />
      <UnsavedChanges dirty={dirty && !save.isPending} />
    </div>
  );
}

function logoSource(own: string, org: string): "own" | "inherited" | "none" {
  if (own) {
    return "own";
  }
  return org ? "inherited" : "none";
}

// Brand colours as a label/control grid, the theme's colour each falls back
// to as its seed; children add rows.
function ColorGrid({
  colors,
  fields,
  fallbacks,
  onChange,
  children,
}: Readonly<{
  colors: readonly BrandColorField[];
  fields: ProofingBrandFields;
  fallbacks: Record<BrandColorField, string>;
  onChange: (patch: Partial<ProofingBrandFields>) => void;
  children?: React.ReactNode;
}>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <div className="grid grid-cols-[140px_1fr] items-center gap-x-5 gap-y-3.5">
      {colors.map((field) => (
        <React.Fragment key={field}>
          <ColorField
            label={t(COLOR_LABEL_KEYS[field])}
            value={fields[field]}
            fallback={fallbacks[field]}
            onChange={(next) => onChange({ [field]: next })}
            onClear={() => onChange({ [field]: "" })}
            clearLabel={t("themeSettings.reset")}
          />
          {field === "headerColor" && (
            <p className={`${HINT} col-start-2 -mt-2`}>
              {t("identityProofing.brands.colors.headerHint")}
            </p>
          )}
        </React.Fragment>
      ))}
      {children}
    </div>
  );
}
