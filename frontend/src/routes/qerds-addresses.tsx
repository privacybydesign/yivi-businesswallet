import { useParams } from "react-router";
import { useTranslation } from "react-i18next";
import { useQerdsAddressesQuery } from "../api/qerds.queries";
import { useOrganizationQuery } from "../api/organization.queries";
import { accessMessage } from "../lib/access-message";
import { Card, Tag, TopBar } from "../ui";
import * as React from "react";

export default function QerdsAddresses(): React.JSX.Element {
  const { t } = useTranslation();
  const { orgSlug } = useParams();
  // Guaranteed by the ":orgSlug" route segment this component mounts under.
  const slug = orgSlug!;

  const org = useOrganizationQuery(slug);
  const addresses = useQerdsAddressesQuery(slug, !org.isError);

  const body = (): React.JSX.Element => {
    if (org.isError) {
      return (
        <Card className="p-6">
          <p className="text-error text-[14px]">
            {accessMessage(org.error, t)}
          </p>
        </Card>
      );
    }
    return (
      <Card className="max-w-2xl p-7">
        <h2 className="text-[16px] font-semibold">
          {t("qerds.addresses.heading")}
        </h2>
        <p className="text-ink-soft mt-1 text-[13px]">
          {t("qerds.addresses.description")}
        </p>

        <div className="mt-5">
          {addresses.isError ? (
            <p className="text-error text-[13px]">
              {t("qerds.addresses.loadError", {
                message: addresses.error.message,
              })}
            </p>
          ) : org.isPending || addresses.isPending ? (
            <p className="text-ink-soft text-[13px]">{t("common.loading")}</p>
          ) : addresses.data.length === 0 ? (
            <p className="text-ink-soft text-[13px]">
              {t("qerds.addresses.empty")}
            </p>
          ) : (
            <ul className="rounded-yivi border-line divide-line divide-y border">
              {addresses.data.map((address) => (
                <li
                  key={address.id}
                  className="flex items-center gap-2 px-4 py-2.5"
                >
                  <span className="text-ink flex-1 truncate font-mono text-[13px]">
                    {address.address}
                  </span>
                  {address.isDefault && (
                    <Tag tone="green">{t("qerds.addresses.default")}</Tag>
                  )}
                </li>
              ))}
            </ul>
          )}
        </div>
      </Card>
    );
  };

  return (
    <>
      <TopBar
        title={t("qerds.addresses.title")}
        subtitle={t("qerds.addresses.subtitle")}
      />
      <div className="p-4 sm:p-8">{body()}</div>
    </>
  );
}
