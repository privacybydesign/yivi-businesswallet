import { useParams, useSearchParams } from "react-router";
import { useTranslation } from "react-i18next";
import { useMandateAuthorityQuery } from "../api/mandates.queries";
import { useOrganizationQuery } from "../api/organization.queries";
import { accessMessage } from "../lib/access-message";
import {
  COMMUNICATION_SECTIONS,
  COMMUNICATION_TAB,
  SETTINGS_TABS,
  resolveSettingsLocation,
  settingsTabParam,
} from "../lib/settings-tabs";
import type { SettingsLocation, SettingsTab } from "../lib/settings-tabs";
import type { OrganizationDetail } from "../api/organization";
import { Card, TopBar } from "../ui";
import { EmailSettingsPanel } from "./email-settings";
import { EmailTemplatesPanel } from "./email-templates";
import { IdentitySettingsPanel } from "./identity-settings";
import { ScreeningSettingsPanel } from "./screening-settings";
import { IssuerSettingsPanel } from "./issuer-settings";
import { MandateSettings } from "./mandate-settings";
import { NotificationsSettingsPanel } from "./notifications-settings";
import { CscSettingsPanel } from "./csc-settings";
import { OrgProfileSettings } from "./org-profile-settings";
import { PostguardApiKeyCard } from "./postguard-api-key";
import { PostguardEncryptionKeyCard } from "./postguard-encryption-key";
import { PostguardNotificationsCard } from "./postguard-notifications";
import { BrandingSettings } from "./branding-settings";
import { DataExportCard, PrivacySettingsPanel } from "./settings-privacy";
import { ProvisioningSettingsPanel } from "./provisioning-settings";
import { SlackSettingsPanel } from "./slack-settings";
import { TeamsSettingsPanel } from "./teams-settings";
import { WalletUnitPanel } from "./wallet-unit-panel";
import { WscaWalletPanel } from "./wsca-wallet-settings";
import * as React from "react";

export default function Settings(): React.JSX.Element {
  const { t } = useTranslation();
  const { orgSlug } = useParams();
  // Guaranteed by the ":orgSlug" route segment this component mounts under.
  const slug = orgSlug!;
  const org = useOrganizationQuery(slug);
  const isAdmin = org.data?.role === "admin";
  // A full-mandate holder without the admin role may still grant: they get the
  // Mandates tab alone.
  const authority = useMandateAuthorityQuery(slug, org.isSuccess && !isAdmin);
  const mandatesOnly = !isAdmin && authority.data?.mayGrant === true;
  const [searchParams, setSearchParams] = useSearchParams();
  // Both nav levels are addressable via ?tab=<key> so links can deep-link to a
  // specific panel (e.g. ?tab=wallets for WSCA activation, ?tab=slack for the
  // Slack panel under Communication); see lib/settings-tabs.ts.
  const location = resolveSettingsLocation(searchParams.get("tab"));
  const { section } = location;
  const tab: SettingsTab = mandatesOnly ? "mandates" : location.tab;
  const tabs = mandatesOnly
    ? SETTINGS_TABS.filter((item) => item.key === "mandates")
    : SETTINGS_TABS;

  const goTo = (next: SettingsLocation): void => {
    setSearchParams(
      (prev) => {
        const params = new URLSearchParams(prev);
        const value = settingsTabParam(next);
        if (value === null) params.delete("tab");
        else params.set("tab", value);
        return params;
      },
      { replace: true },
    );
  };

  const body = (): React.ReactNode => {
    if (org.isError) {
      return (
        <Card className="p-6">
          <p className="text-error text-[14px]">
            {accessMessage(org.error, t)}
          </p>
        </Card>
      );
    }
    if (org.isPending) {
      return (
        <Card className="p-6">
          <p className="text-ink-soft text-[14px]">{t("common.loading")}</p>
        </Card>
      );
    }
    if (mandatesOnly) return <MandateSettings slug={slug} />;
    if (!isAdmin) {
      return (
        <Card className="p-6">
          <p className="text-ink-soft text-[14px]">{t("settings.adminOnly")}</p>
        </Card>
      );
    }
    if (tab === COMMUNICATION_TAB) {
      return (
        <div className="flex flex-col gap-6">
          <div
            role="group"
            aria-label={t("settings.tabCommunication")}
            className="bg-surface-3 rounded-yivi inline-flex w-fit flex-wrap gap-1 p-[3px]"
          >
            {COMMUNICATION_SECTIONS.map((item) => (
              <button
                key={item.key}
                type="button"
                onClick={() =>
                  goTo({ tab: COMMUNICATION_TAB, section: item.key })
                }
                aria-pressed={section === item.key}
                className={[
                  "h-[26px] cursor-pointer rounded-md px-2.5 text-[12.5px] font-semibold transition-colors",
                  section === item.key
                    ? "bg-surface text-ink shadow-sm"
                    : "text-ink-soft hover:text-ink",
                ].join(" ")}
              >
                {t(item.labelKey)}
              </button>
            ))}
          </div>
          <CommunicationPanel section={section} slug={slug} />
        </div>
      );
    }
    if (tab === "postguard") {
      return (
        <div className="flex max-w-2xl flex-col gap-6">
          <PostguardEncryptionKeyCard slug={slug} isAdmin={isAdmin} />
          <PostguardApiKeyCard slug={slug} isAdmin={isAdmin} />
          <PostguardNotificationsCard slug={slug} isAdmin={isAdmin} />
        </div>
      );
    }
    return <SettingsPanel tab={tab} slug={slug} org={org.data} />;
  };

  return (
    <>
      <TopBar title={t("settings.title")} subtitle={t("settings.subtitle")} />

      <div className="border-line bg-surface flex gap-1 overflow-x-auto border-b px-4 sm:px-8">
        {tabs.map((item) => {
          const active = tab === item.key;
          return (
            <button
              key={item.key}
              type="button"
              onClick={() => goTo({ tab: item.key, section })}
              className={[
                "h-11 shrink-0 border-b-2 px-3.5 text-[13.5px] whitespace-nowrap transition-colors",
                active
                  ? "border-primary text-ink font-semibold"
                  : "text-ink-soft hover:text-ink border-transparent font-medium",
              ].join(" ")}
            >
              {t(item.labelKey)}
            </button>
          );
        })}
      </div>

      <div className="p-4 sm:p-8">{body()}</div>
    </>
  );
}

// The panel of a settings tab that holds one panel, as an admin sees it.
function SettingsPanel({
  tab,
  slug,
  org,
}: Readonly<{
  tab: SettingsTab;
  slug: string;
  org: OrganizationDetail;
}>): React.JSX.Element {
  switch (tab) {
    case "org":
      return <OrgProfileSettings org={org} />;
    case "branding":
      return <BrandingSettings slug={slug} orgName={org.name} />;
    case "privacy":
      return (
        <div className="flex max-w-3xl flex-col gap-6">
          <DataExportCard slug={slug} />
          <PrivacySettingsPanel slug={slug} />
        </div>
      );
    case "mandates":
      return <MandateSettings slug={slug} />;
    case "identity":
      return <IdentitySettingsPanel slug={slug} />;
    case "screening":
      return <ScreeningSettingsPanel slug={slug} />;
    case "issuer":
      return <IssuerSettingsPanel slug={slug} />;
    case "provisioning":
      return <ProvisioningSettingsPanel slug={slug} />;
    case "signing":
      return <CscSettingsPanel slug={slug} />;
    default:
      return (
        <div className="flex flex-col gap-6">
          <WscaWalletPanel slug={slug} />
          <WalletUnitPanel slug={slug} />
        </div>
      );
  }
}

function CommunicationPanel({
  section,
  slug,
}: Readonly<{
  section: SettingsLocation["section"];
  slug: string;
}>): React.JSX.Element | null {
  switch (section) {
    case "notifications":
      return <NotificationsSettingsPanel slug={slug} />;
    case "email":
      return <EmailSettingsPanel slug={slug} />;
    case "mailTemplates":
      return <EmailTemplatesPanel slug={slug} />;
    case "slack":
      return <SlackSettingsPanel slug={slug} />;
    case "msteams":
      return <TeamsSettingsPanel slug={slug} />;
    default:
      return null;
  }
}
