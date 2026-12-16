import { useState } from "react";
import { Link } from "react-router";
import { useTranslation } from "react-i18next";
import * as React from "react";
import { useOrganizationQuery } from "../api/organization.queries";
import { useOrgThemeQuery } from "../api/theme.queries";
import {
  useProofingBrandsQuery,
  useProofingFlowBrandQuery,
  useProofingFlowsQuery,
  useProofingSettingsQuery,
  useSaveFlowBrandMutation,
} from "../api/identity-proofing.queries";
import type {
  ProofingBrand,
  ProofingFlow,
  ProofingSettings,
} from "../api/identity-proofing";
import { absoluteApiUrl } from "../api/http";
import type { OrgTheme } from "../api/theme";
import {
  brandBranding,
  brandFields,
  brandTheme,
  mailLook,
} from "../lib/brands";
import { proofingErrorMessage } from "../lib/identity-proofing";
import { blockingError } from "../lib/query-state";
import { Button, Card, Select } from "../ui";
import { BrandingPreviews } from "./branding-preview";
import { ERROR, HINT, LABEL } from "./proofing-branding-fields";
import { BrandMark } from "./proofing-brands";

// A flow's Branding tab: the brand its sessions wear unless they name
// another, or the org's own branding, with a preview of what they show.
export function FlowBrandSettings({
  slug,
  flowId,
}: Readonly<{
  slug: string;
  flowId: string;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const saved = useProofingFlowBrandQuery(slug, flowId);
  const brands = useProofingBrandsQuery(slug);
  const settings = useProofingSettingsQuery(slug);
  const org = useOrganizationQuery(slug);
  const theme = useOrgThemeQuery(slug);
  const flows = useProofingFlowsQuery(slug);

  const error = blockingError(saved, brands, settings, org, theme);
  if (error !== null) {
    return (
      <p role="alert" className={ERROR}>
        {proofingErrorMessage(error, t)}
      </p>
    );
  }
  if (
    saved.data === undefined ||
    brands.data === undefined ||
    settings.data === undefined ||
    org.data === undefined ||
    theme.data === undefined
  ) {
    return <p className={HINT}>{t("common.loading")}</p>;
  }
  return (
    <BrandPicker
      // A save starts the form over from what was saved.
      key={saved.data.brandId ?? "org"}
      slug={slug}
      flowId={flowId}
      orgName={org.data.name}
      savedBrandId={saved.data.brandId ?? ""}
      brands={brands.data}
      settings={settings.data}
      theme={theme.data}
      flow={flows.data?.find((flow) => flow.id === flowId)}
    />
  );
}

function BrandPicker({
  slug,
  flowId,
  orgName,
  savedBrandId,
  brands,
  settings,
  theme,
  flow,
}: Readonly<{
  slug: string;
  flowId: string;
  orgName: string;
  // The saved brand's id; "" is the org's branding.
  savedBrandId: string;
  brands: readonly ProofingBrand[];
  settings: ProofingSettings;
  theme: OrgTheme;
  flow: ProofingFlow | undefined;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const save = useSaveFlowBrandMutation(slug, flowId);
  const [picked, setPicked] = useState(savedBrandId);
  const brand = brands.find((b) => b.id === picked);
  const dirty = picked !== savedBrandId;

  const orgBranding = {
    ...settings.branding,
    primaryColor: theme.primaryColor,
    logoUri: theme.logoUri,
  };
  const fields = brand ? brandFields(brand) : undefined;
  const logoUri = brand?.logoUri ? absoluteApiUrl(brand.logoUri) : "";
  const shown = fields
    ? brandBranding(orgBranding, fields, logoUri)
    : orgBranding;
  const shownTheme = fields ? brandTheme(theme, fields, logoUri) : theme;

  function submit(event: React.FormEvent): void {
    event.preventDefault();
    save.mutate(picked === "" ? null : picked);
  }

  return (
    <div className="grid grid-cols-1 items-start gap-6 xl:grid-cols-[minmax(0,1.3fr)_minmax(0,1fr)]">
      <Card>
        <form onSubmit={submit} noValidate>
          <div className="border-line border-b px-6 py-4">
            <h2 className="font-display text-[17px] font-bold">
              {t("identityProofingFlows.brand.title")}
            </h2>
            <p className={`${HINT} mt-1`}>
              {t("identityProofingFlows.brand.hint")}
            </p>
          </div>
          <div className="flex flex-col gap-1.5 px-6 py-5">
            <label htmlFor="flow-brand" className={LABEL}>
              {t("identityProofingFlows.brand.label")}
            </label>
            <div className="flex items-center gap-3">
              {brand && <BrandMark brand={brand} />}
              <Select
                id="flow-brand"
                value={picked}
                onChange={(event) => setPicked(event.target.value)}
              >
                <option value="">{t("identityProofingFlows.brand.org")}</option>
                {brands.map((b) => (
                  <option key={b.id} value={b.id}>
                    {b.displayName}
                  </option>
                ))}
              </Select>
            </div>
            <p className={HINT}>
              {brands.length === 0
                ? t("identityProofingFlows.brand.none")
                : t("identityProofingFlows.brand.override")}{" "}
              <Link
                to={`/${slug}/settings?tab=branding`}
                className="text-link underline"
              >
                {t("identityProofingFlows.brand.manage")}
              </Link>
            </p>
          </div>
          {save.isError && (
            <p role="alert" className={`${ERROR} px-6 pb-5`}>
              {proofingErrorMessage(save.error, t)}
            </p>
          )}
          <div className="border-line flex justify-end gap-2 border-t px-6 py-4">
            <Button
              type="button"
              variant="secondary"
              disabled={!dirty || save.isPending}
              onClick={() => setPicked(savedBrandId)}
            >
              {t("identityProofing.branding.discard")}
            </Button>
            <Button type="submit" loading={save.isPending} disabled={!dirty}>
              {t("identityProofing.branding.save")}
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
        flow={flow}
        dataRetentionDays={settings.dataRetentionDays}
        sessionTtlSeconds={settings.sessionTtlSeconds}
        mail={
          fields
            ? {
                brand: true,
                brandId: brand?.id,
                brandLook: mailLook(fields),
                displayName: fields.displayName,
                primaryColor: fields.primaryColor,
                supportContact: fields.supportContact,
                privacyUrl: fields.privacyUrl,
              }
            : {
                displayName: settings.branding.displayName,
                supportContact: settings.branding.supportContact,
                privacyUrl: settings.branding.privacyUrl,
              }
        }
      />
    </div>
  );
}
