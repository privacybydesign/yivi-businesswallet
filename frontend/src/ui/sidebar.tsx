import { NavLink, useLocation, useMatches } from "react-router";
import { useTranslation } from "react-i18next";
import type { IconName } from "./icon";
import type { Me } from "../api/auth";
import type { Organization } from "../api/organization";
import { useOrganizationQuery } from "../api/organization.queries";
import { useReviewItemCountsQuery } from "../api/identity-proofing.queries";
import { waitingCount } from "../lib/proofing-reviews";
import { listedCount } from "../lib/identity-proofing";
import { useSigningAvailabilityQuery } from "../api/signing.queries";
import { useCredentialOffersQuery } from "../api/attestations.queries";
import { useQerdsUnreadQuery } from "../api/qerds.queries";
import { personInitials, fullName } from "../lib/name";
import { Icon } from "./icon";
import { Avatar } from "./avatar";
import { Logo } from "./logo";
import { OrgSwitcher } from "./org-switcher";
import * as React from "react";
import { useOrgEvents } from "../api/org-events.queries";
import { inWalletPreview } from "../lib/wallet-preview";

type NavLabelKey =
  | "nav.dashboard"
  | "nav.members"
  | "nav.identityProofing"
  | "nav.identityProofingOverview"
  | "nav.flows"
  | "nav.reviews"
  | "nav.developers"
  | "nav.qerds"
  | "nav.attestations"
  | "nav.verifications"
  | "nav.postguard"
  | "nav.signing"
  | "nav.credentialRequests"
  | "nav.auditLog"
  | "nav.settings"
  | "nav.adminDashboard"
  | "nav.allOrganizations"
  | "nav.identityReviews";

interface NavItem {
  to: string;
  labelKey: NavLabelKey;
  icon: IconName;
  end?: boolean;
  // A section's pages, listed under it while one of them is open.
  children?: NavChild[];
  // How many things wait on the reader here, shown beside the name.
  count?: number;
  // What count counts, read aloud after it; waiting unless said.
  countLabelKey?: CountLabelKey;
}

type CountLabelKey = "nav.reviewsWaiting" | "nav.messagesUnread";

type NavChild = Omit<NavItem, "icon" | "children">;

// Which optional items the org nav shows. signing gates "Sign documents" on the
// org having a CSC signing provider configured (see the sidebar body); it is a
// plugin, absent otherwise. admin adds the items only an organization admin can
// use. reviewer adds Reviews, which an admin or a member with the reviewer right
// can use.
interface OrgNavVisibility {
  signing: boolean;
  admin: boolean;
  reviewer: boolean;
  // What waits for the reader's decision under Identity proofing › Reviews.
  waitingReviews: number;
  // Credential offers waiting for an admin's accept or decline.
  waitingOffers: number;
  // Inbound secure-delivery messages no member has opened.
  unreadMessages: number;
}

function orgNavItems(slug: string, visible: OrgNavVisibility): NavItem[] {
  const items: NavItem[] = [
    { to: `/${slug}`, labelKey: "nav.dashboard", icon: "view", end: true },
    { to: `/${slug}/members`, labelKey: "nav.members", icon: "personal" },
  ];
  // Identity proofing is the org's flows. Defining them, and the API keys and
  // webhook, is for an admin. A member is sent a proofing request from their
  // detail page, not from here.
  const proofing = `/${slug}/identity-proofing`;
  const proofingChildren: NavChild[] = [
    { to: proofing, labelKey: "nav.identityProofingOverview", end: true },
  ];
  if (visible.admin) {
    proofingChildren.push({ to: `${proofing}/flows`, labelKey: "nav.flows" });
  }
  if (visible.reviewer) {
    proofingChildren.push({
      to: `${proofing}/reviews`,
      labelKey: "nav.reviews",
      count: visible.waitingReviews,
    });
  }
  if (visible.admin) {
    proofingChildren.push({
      to: `${proofing}/developers`,
      labelKey: "nav.developers",
    });
  }
  items.push({
    to: proofing,
    labelKey: "nav.identityProofing",
    icon: "scan_qrcode",
    children: proofingChildren,
    count: visible.waitingReviews,
  });
  items.push(
    {
      to: `/${slug}/qerds`,
      labelKey: "nav.qerds",
      icon: "email",
      count: visible.unreadMessages,
      countLabelKey: "nav.messagesUnread",
    },
    {
      to: `/${slug}/attestations`,
      labelKey: "nav.attestations",
      icon: "valid",
      count: visible.waitingOffers,
    },
    {
      to: `/${slug}/verifications`,
      labelKey: "nav.verifications",
      icon: "scan_qrcode",
    },
    { to: `/${slug}/postguard`, labelKey: "nav.postguard", icon: "lock" },
  );
  if (visible.signing) {
    items.push({
      to: `/${slug}/signing`,
      labelKey: "nav.signing",
      icon: "edit",
    });
  }
  if (visible.admin) {
    items.push({
      to: `/${slug}/credential-requests`,
      labelKey: "nav.credentialRequests",
      icon: "scan_qrcode",
    });
  }
  items.push(
    { to: `/${slug}/audit-log`, labelKey: "nav.auditLog", icon: "time" },
    { to: `/${slug}/settings`, labelKey: "nav.settings", icon: "settings" },
  );
  return items;
}

const ADMIN_NAV_ITEMS: NavItem[] = [
  { to: "/admin", labelKey: "nav.adminDashboard", icon: "view", end: true },
  {
    to: "/admin/organizations",
    labelKey: "nav.allOrganizations",
    icon: "personal",
  },
  {
    to: "/admin/identity-reviews",
    labelKey: "nav.identityReviews",
    icon: "warning",
  },
];

const NAV_ICON_SIZE = 16;

// The number of things that wait, read aloud with what it counts.
function CountBadge({
  count,
  labelKey = "nav.reviewsWaiting",
}: Readonly<{
  count: number;
  labelKey?: CountLabelKey;
}>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <span className="bg-ink text-surface ml-auto min-w-5 rounded-full px-1.5 text-center text-[11.5px] leading-5">
      {listedCount(count, false, t)}
      <span className="sr-only"> {t(labelKey)}</span>
    </span>
  );
}
const ORG_ADMIN_ROLE = "admin";

// Whether pathname is the section at base or one of its pages.
function isWithin(pathname: string, base: string): boolean {
  return pathname === base || pathname.startsWith(`${base}/`);
}

interface SidebarProps {
  me: Me;
  onLogout: () => void;
  loggingOut: boolean;
  organizations: Organization[];
  organizationsPending: boolean;
  // Whether the mobile drawer is open. Ignored at `lg` and up, where the
  // sidebar is always visible.
  open: boolean;
  // Called when a nav link is followed, so Root can close the mobile drawer.
  onNavigate: () => void;
  // The active org's custom logo, shown in place of the Yivi wordmark.
  brandLogoUri?: string;
  brandName?: string;
}

export function Sidebar({
  me,
  onLogout,
  loggingOut,
  organizations,
  organizationsPending,
  open,
  onNavigate,
  brandLogoUri,
  brandName,
}: Readonly<SidebarProps>): React.JSX.Element {
  const { t } = useTranslation();
  const matches = useMatches();
  const { pathname } = useLocation();

  // The org slug (if any) is on a descendant route match, not on this layout.
  const activeSlug = matches.find(
    (match) => (match.params as { orgSlug?: string }).orgSlug !== undefined,
  )?.params.orgSlug;
  // The "Sign documents" plugin appears only when a CSC signing provider is
  // configured for the org. The availability endpoint is member-safe (no secret),
  // so the item surfaces for every member who can use the feature — not just
  // admins. A query error simply leaves the item hidden.
  const signing = useSigningAvailabilityQuery(
    activeSlug ?? "",
    activeSlug !== undefined,
  );
  const showSigning = Boolean(signing.data?.available);

  // Platform admins outrank any single org; otherwise show the membership role
  // for the org currently in the URL.
  const activeOrg = useOrganizationQuery(activeSlug ?? "");
  const isOrgAdmin = activeOrg.data?.role === ORG_ADMIN_ROLE;
  const canReview = activeOrg.data?.canReview === true;
  // Asked with the page, not after the org read: the backend counts nothing
  // for who cannot decide.
  const waiting = useReviewItemCountsQuery(activeSlug ?? "", {
    enabled: activeSlug !== undefined,
  });
  // Only an admin decides an offer, so only an admin is counted it.
  const offers = useCredentialOffersQuery(activeSlug ?? "", isOrgAdmin);
  const unread = useQerdsUnreadQuery(
    activeSlug ?? "",
    activeOrg.data !== undefined,
  );
  // Every member follows what changes in the org, once the org is known to be
  // theirs to read; the branding settings' still preview of the wallet does not.
  useOrgEvents(
    activeSlug ?? "",
    activeOrg.data !== undefined && !inWalletPreview(),
  );
  const navItems = activeSlug
    ? orgNavItems(activeSlug, {
        signing: showSigning,
        admin: isOrgAdmin,
        reviewer: canReview,
        waitingReviews: waiting.data ? waitingCount(waiting.data) : 0,
        waitingOffers: offers.data?.length ?? 0,
        unreadMessages: unread.data?.unread ?? 0,
      })
    : me.isPlatformAdmin
      ? ADMIN_NAV_ITEMS
      : [];

  const roleLabel = me.isPlatformAdmin
    ? t("nav.platformAdmin")
    : activeOrg.data?.role;

  return (
    <aside
      className={[
        // Off-canvas drawer on small screens; a static column from `lg` up.
        "border-sidebar-line bg-sidebar text-sidebar-fg fixed inset-y-0 left-0 z-50 flex h-screen w-58 shrink-0 flex-col border-r transition-transform duration-200",
        open ? "translate-x-0" : "invisible -translate-x-full",
        "lg:visible lg:sticky lg:top-0 lg:z-auto lg:translate-x-0",
      ].join(" ")}
    >
      <div className="border-sidebar-line border-b px-4 pt-4.5 pb-3.5">
        <Logo src={brandLogoUri} alt={brandName} />
      </div>

      <OrgSwitcher
        organizations={organizations}
        isPending={organizationsPending}
        isPlatformAdmin={me.isPlatformAdmin}
        onNavigate={onNavigate}
      />

      <nav className="flex-1 overflow-y-auto px-2.5 py-1.5">
        {navItems.map((item) => (
          <React.Fragment key={item.to}>
            <NavLink
              to={item.to}
              end={item.end}
              onClick={onNavigate}
              className={({ isActive }) =>
                [
                  "relative flex h-8.5 items-center gap-2.5 rounded-md px-2.5 text-[13.5px] transition-colors",
                  isActive
                    ? "bg-sidebar-active text-sidebar-fg font-semibold"
                    : "text-sidebar-fg-soft hover:bg-sidebar-active hover:text-sidebar-fg font-medium",
                ].join(" ")
              }
            >
              {({ isActive }) => (
                <>
                  {isActive && (
                    <span className="bg-primary absolute left-0 h-4.5 w-0.75 rounded-r-[3px]" />
                  )}
                  <Icon name={item.icon} size={NAV_ICON_SIZE} />
                  {t(item.labelKey)}
                  {/* Open, the section lists its pages and the count sits on Reviews. */}
                  {item.count !== undefined &&
                    item.count > 0 &&
                    !(item.children && isWithin(pathname, item.to)) && (
                      <CountBadge
                        count={item.count}
                        labelKey={item.countLabelKey}
                      />
                    )}
                </>
              )}
            </NavLink>
            {item.children && isWithin(pathname, item.to) && (
              <div className="my-0.5 flex flex-col gap-0.5 pl-6.5">
                {item.children.map((child) => (
                  <NavLink
                    key={child.to}
                    to={child.to}
                    end={child.end}
                    onClick={onNavigate}
                    className={({ isActive }) =>
                      [
                        "flex h-7.5 items-center rounded-md px-2.5 text-[13px] transition-colors",
                        isActive
                          ? "bg-sidebar-active text-sidebar-fg font-semibold"
                          : "text-sidebar-fg-soft hover:bg-sidebar-active hover:text-sidebar-fg font-medium",
                      ].join(" ")
                    }
                  >
                    {t(child.labelKey)}
                    {child.count !== undefined && child.count > 0 && (
                      <CountBadge count={child.count} />
                    )}
                  </NavLink>
                ))}
              </div>
            )}
          </React.Fragment>
        ))}
      </nav>

      <div className="border-sidebar-line flex items-center gap-2.5 border-t px-3.5 py-2.5">
        <NavLink
          to="/profile"
          onClick={onNavigate}
          className="hover:bg-sidebar-active -mx-1.5 flex min-w-0 flex-1 items-center gap-2.5 rounded-md px-1.5 py-1 transition-colors"
        >
          <Avatar
            initials={personInitials(me)}
            src={me.avatarUri}
            fit="cover"
          />
          <div className="min-w-0 flex-1">
            <div className="text-sidebar-fg truncate text-[12.5px] font-semibold">
              {fullName(me)}
            </div>
            <div className="text-sidebar-fg-soft text-[10.5px] capitalize">
              {roleLabel}
            </div>
          </div>
        </NavLink>
        <button
          type="button"
          onClick={onLogout}
          disabled={loggingOut}
          aria-label={t("common.logOut")}
          className="text-sidebar-fg-soft hover:text-sidebar-fg transition-colors disabled:opacity-50"
        >
          <Icon name="logout" size={NAV_ICON_SIZE} />
        </button>
      </div>
    </aside>
  );
}
