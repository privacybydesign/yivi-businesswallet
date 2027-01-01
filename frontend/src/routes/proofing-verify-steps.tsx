import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useId,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import QRCode from "qrcode";
import type { TFunction } from "i18next";
import * as React from "react";
import {
  useNewClaimLinkMutation,
  useChooseMethodMutation,
  useFinishDocumentScanMutation,
  useStartDocumentScanMutation,
  useProofingAppQuery,
  useProofingProgressQuery,
  useYiviDisclosureQuery,
  useStartProofingYiviMutation,
  useSubmitAddressMutation,
  useAddressLookupQuery,
  useUploadDocumentsMutation,
} from "../api/identity-proofing.queries";
import type {
  AddressMode,
  RegisterAddress,
  ProofingAddressInput,
  AttributeReasons,
  DiplomaMode,
  DocumentVerdict,
  EmploymentMode,
  ProofingBranding,
  ProofingEmployment,
  HostedDiploma,
  HostedLegalRetention,
  ProofingApp,
  ProofingAppMethod,
  ProofingMethod,
  ProofingProgress,
  ProofingStep,
  ProofingVog,
  ProofingYiviStart,
  VerifyTarget,
  VogMode,
} from "../api/identity-proofing";
import { EMPLOYMENT_KIND } from "../api/identity-proofing";
import {
  scanDocumentKinds,
  addressLookup,
  documentRejectionReason,
  documentScanMessage,
  documentStepDone,
  splitVerdicts,
  isProofingLive,
  employmentOwed,
  employmentReview,
  formatDuration,
  isRequestedAttribute,
  matchingAddress,
  proofingErrorMessage,
  proofingRejectionReason,
  dataRequestRefusal,
  reasonIn,
  sessionStage,
  sessionStep,
  sessionView,
  pollFailedForGood,
  verifyErrorMessage,
} from "../lib/identity-proofing";
import type {
  DocumentKind,
  RequestedAttribute,
  SessionStage,
} from "../lib/identity-proofing";
import { useDateFormatter, useMonthFormatter } from "../lib/format-when";
import { useDebouncedValue } from "../lib/use-debounced-value";
import { useSecondsLeft } from "../lib/use-seconds-left";
import { legalReasonIn } from "../lib/legal-retention";
import { privacyPath } from "../lib/policy-document";
import {
  PERSON_STEP_TONES,
  isPartKind,
  personStepState,
} from "../lib/session-parts";
import {
  YIVI_APP_STORE_URL,
  YIVI_PLAY_STORE_URL,
  yiviUniversalLink,
} from "../lib/yivi-universal-link";
import {
  Button,
  DataDisclosure,
  Icon,
  Input,
  Outcome,
  StatusText,
} from "../ui";
import type { DataDisclosureItem, IconName } from "../ui";
import {
  CONSENT_ICONS,
  consentDetailKey,
  consentDocuments,
  consentItems,
  consentLabelKey,
  consentWording,
  joinSources,
} from "../lib/consent";
import type { ConsentBasis, ConsentWording } from "../lib/consent";

// The steps an external person goes through to be verified, shared by the
// on-screen page a member shows (proofing-verify) and the hosted page a link
// opens (proof): what is collected, the app to use, then that app's session.

const LABEL = "text-ink-soft text-[12px] font-semibold";
const HINT = "text-ink-soft text-[13px]";
const ERROR = "text-error text-[12.5px]";
const LINK_BUTTON =
  "rounded-yivi font-display bg-primary text-primary-fg hover:bg-primary-hover inline-flex h-11 items-center justify-center px-[18px] text-[15px] font-semibold";
const STEP_HEADING = "text-ink text-[22px] leading-[30px] font-bold";

const QR_SIZE = 240;
// An app link leaves a frame the page is embedded in: inside one, the app
// never opens.
const APP_LINK_TARGET = "_top";
// On a phone the QR, which that phone cannot scan, goes below the app button.
const QR_ON_PHONE =
  "flex flex-col items-center gap-4 pointer-coarse:order-last";

// Who asks: the org as the steps show it, with its branding.
export interface VerifyOrg {
  name: string;
  branding: ProofingBranding;
}

// What the flow collects, as the steps show it.
export interface VerifyFlowInfo {
  requestedAttributes?: string[];
  // Why each item is collected, by item and language; none for a flow saved
  // before reasons existed.
  attributeReasons?: AttributeReasons;
  // Whether the subject is asked for their DUO diploma extracts afterwards.
  diplomaMode?: DiplomaMode;
  // Whether the subject is asked for their postal address afterwards.
  addressMode?: AddressMode;
  // Whether the subject is asked for their UWV Verzekeringsbericht afterwards.
  employmentMode?: EmploymentMode;
  // Whether the subject is asked for their VOG afterwards.
  vogMode?: VogMode;
  // The most days the session's data is kept, as the server works it out:
  // the flow's retention when it sets one, else the org's.
  retentionDays: number;
}

// Where a subject logs in with DigiD to download the extract of a diploma.
const MIJN_DUO_URL = "https://mijn.duo.nl";
// Where a subject logs in with DigiD to download their Verzekeringsbericht.
const MIJN_UWV_URL = "https://mijn.uwv.nl";

// What the player reads when their kept statement sends the check to review.
const EMPLOYMENT_REVIEW_KEYS = {
  noJob: "identityProofing.employment.review",
  benefit: "identityProofing.employment.reviewBenefit",
  otherIncome: "identityProofing.employment.reviewOtherIncome",
} as const;
// How long typing a postal code or house number pauses before the address is
// looked up.
const ADDRESS_LOOKUP_DEBOUNCE_MS = 300;

const METHOD_ICONS: Record<ProofingAppMethod, IconName> = {
  yivi_app: "scan_qrcode",
  idem_app: "phone",
};

const METHOD_KEYS: Record<ProofingAppMethod, "yivi" | "idem"> = {
  yivi_app: "yivi",
  idem_app: "idem",
};

// The level of a step's heading: h1 on the hosted page, where the step is
// what the page is about, h2 under the on-screen page's own title.
type StepHeadingLevel = "h1" | "h2";
const StepHeadingLevelContext = createContext<StepHeadingLevel>("h2");

function StepHeading({
  children,
}: Readonly<{
  children: React.ReactNode;
}>): React.JSX.Element {
  return useContext(StepHeadingLevelContext) === "h1" ? (
    <h1 className={STEP_HEADING}>{children}</h1>
  ) : (
    <h2 className={STEP_HEADING}>{children}</h2>
  );
}

// What the consent screen says of a requested item, in the words of the
// sources the flow accepts (lib/consent.ts).
function consentText(
  t: TFunction,
  value: RequestedAttribute,
  requested: readonly string[],
  consent: ConsentNames,
): { label: string; detail: string } {
  const { wording, documents } = consent;
  const labelKey = consentLabelKey(value, requested, wording);
  const detailKey = consentDetailKey(
    value,
    requested,
    wording,
    documents,
    consent.passportBack,
  );
  const names = { documents: consent.documentNames };
  return {
    label: labelKey
      ? t(`identityProofing.onScreen.consent.${labelKey}`)
      : t(`identityProofingFlows.attributes.${value}`),
    detail: detailKey
      ? t(`identityProofing.onScreen.consent.${detailKey}`, names)
      : t(
          `identityProofing.onScreen.attributeDetails.${value as SourceFreeAttribute}`,
          names,
        ),
  };
}

// The items that say the same whatever the source.
type SourceFreeAttribute = Exclude<
  RequestedAttribute,
  "dg1" | "dg11" | "age_over" | "document_image"
>;

// The consent screen's wording, and the documents it names in words.
interface ConsentNames {
  wording: ConsentWording;
  documents: DocumentKind[];
  documentNames: string;
  passportBack: boolean;
}

// What is collected. Continue starts the session, starting while it is
// created; the app is chosen inside it.
export function Overview({
  org,
  flow,
  onlyApp,
  onContinue,
  cancel,
  starting = false,
  error,
  embedded = false,
  followUp = false,
  consent,
}: Readonly<{
  org: VerifyOrg;
  flow: VerifyFlowInfo;
  // The one app the flow allows: the overview names it, as there is no app
  // step to pick it.
  onlyApp?: ProofingAppMethod;
  onContinue: () => void;
  // A way out beside Continue, e.g. back to the overview; none when absent.
  cancel?: React.ReactNode;
  starting?: boolean;
  error?: string;
  // Framed in the org's own page, which already names the org.
  embedded?: boolean;
  // Follows another flow for the same person, whose screen already
  // introduced the check and the org's contact.
  followUp?: boolean;
  // What the flow accepts, which the texts follow.
  consent: ConsentBasis;
}>): React.JSX.Element {
  const { t, i18n } = useTranslation();
  const name = org.branding.displayName || org.name;
  const requested = flow.requestedAttributes ?? [];
  // The "Why" of an item, behind its info button, when the flow gives a
  // reason in this language.
  const why = (key: string, item: string): DataDisclosureItem["reason"] => {
    const text = reasonIn(flow.attributeReasons?.[key], i18n.language);
    return text === undefined
      ? undefined
      : {
          label: t("identityProofing.onScreen.overview.why"),
          text,
          toggleLabel: t("identityProofing.onScreen.overview.whyButton", {
            item,
          }),
        };
  };
  const [moreInfo, setMoreInfo] = useState(false);
  const moreInfoId = useId();
  const sources = joinSources(
    consent.sources.map((source) =>
      t(`identityProofing.onScreen.consent.sources.${source}`),
    ),
    i18n.language,
  );
  const documents = consentDocuments(consent.sources);
  const documentWords = (kinds: readonly DocumentKind[]): string =>
    joinSources(
      kinds.map((kind) =>
        t(`identityProofing.onScreen.consent.documents.${kind}`),
      ),
      i18n.language,
    );
  const names: ConsentNames = {
    wording: consentWording(consent.sources),
    documents,
    documentNames: documentWords(documents),
    passportBack: consent.keepsBsn,
  };
  const items: DataDisclosureItem[] = consentItems(requested, consent)
    .filter(isRequestedAttribute)
    .map((value) => {
      const text = consentText(t, value, requested, names);
      return {
        icon: CONSENT_ICONS[value],
        ...text,
        reason: why(value, text.label),
      };
    });
  if (flow.addressMode !== undefined && flow.addressMode !== "off") {
    const label = t("identityProofing.address.overview.label");
    items.push({
      icon: CONSENT_ICONS.address,
      label,
      // The Yivi app shares the registered address: the person enters none.
      detail:
        onlyApp === "yivi_app"
          ? t("identityProofing.address.overview.detailYivi")
          : t("identityProofing.address.overview.detail"),
      reason: why("address", label),
    });
  }
  if (flow.diplomaMode !== undefined && flow.diplomaMode !== "off") {
    const label = t("identityProofing.diplomas.overview.label");
    items.push({
      icon: CONSENT_ICONS.diplomas,
      label,
      detail: t("identityProofing.diplomas.overview.detail"),
      reason: why("diplomas", label),
    });
  }
  if (flow.employmentMode !== undefined && flow.employmentMode !== "off") {
    const label = t("identityProofing.employment.overview.label");
    items.push({
      icon: CONSENT_ICONS.employment,
      label,
      detail: t("identityProofing.employment.overview.detail"),
      reason: why("employment", label),
    });
  }
  if (flow.vogMode !== undefined && flow.vogMode !== "off") {
    const label = t("identityProofing.vog.overview.label");
    items.push({
      icon: "valid",
      label,
      detail: t("identityProofing.vog.overview.detail"),
      reason: why("vog", label),
    });
  }
  const { supportContact, privacyUrl } = org.branding;
  const support = followUp ? "" : supportContact;
  let heading: string = t("identityProofing.onScreen.overview.heading", {
    name,
  });
  if (followUp) {
    heading = t("identityProofing.onScreen.overview.headingFollowUp");
  } else if (embedded) {
    heading = t("identityProofing.onScreen.overview.headingEmbedded");
  }

  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-col gap-1">
        <StepHeading>{heading}</StepHeading>
        <p className={HINT}>
          {followUp
            ? t("identityProofing.onScreen.overview.introFollowUp", {
                name,
                sources,
              })
            : t("identityProofing.onScreen.overview.intro", { name, sources })}
        </p>
      </div>
      {/* Straight under "receives:", so nothing else reads as what the org
          receives. */}
      {items.length === 0 ? (
        <p className={HINT}>{t("identityProofing.onScreen.overview.noData")}</p>
      ) : (
        <DataDisclosure items={items} />
      )}
      {onlyApp && (
        <p className={HINT}>
          {t("identityProofing.onScreen.method.only", {
            app: t(
              `identityProofing.onScreen.method.${METHOD_KEYS[onlyApp]}.title`,
            ),
          })}
        </p>
      )}
      {/* How long the data is kept, folded away: read on the screen itself it
          passes for the org deleting what it must keep. "This data" is the
          list above, so with nothing listed there is nothing to say, and a
          follow-up screen leaves it to the first one. */}
      {items.length > 0 && !followUp && (
        <div className="flex flex-col items-start gap-1">
          <button
            type="button"
            aria-expanded={moreInfo}
            aria-controls={moreInfoId}
            onClick={() => setMoreInfo((open) => !open)}
            className="text-link inline-flex min-h-8 cursor-pointer items-center gap-1 text-[13px] font-semibold hover:underline"
          >
            {t("identityProofing.onScreen.overview.moreInfo")}
            <Icon name={moreInfo ? "chevron_up" : "chevron_down"} size={14} />
          </button>
          <div
            id={moreInfoId}
            hidden={!moreInfo}
            className="flex flex-col items-start gap-1"
          >
            <p className={HINT}>
              {t("identityProofing.onScreen.overview.retention", {
                count: flow.retentionDays,
              })}
            </p>
            {/* A new tab: the page can be framed, and the check must stay. */}
            <a
              href={privacyPath(i18n.language)}
              target="_blank"
              rel="noreferrer"
              className="text-link text-[13px] font-semibold hover:underline"
            >
              {t("identityProofing.onScreen.overview.yiviPrivacy")}
            </a>
          </div>
        </div>
      )}
      {(support !== "" || privacyUrl !== "") && (
        <div className="flex flex-col gap-1 text-[13px]">
          {support !== "" && (
            <span className="text-ink-soft">
              {t("identityProofing.onScreen.overview.support", {
                contact: support,
              })}
            </span>
          )}
          {privacyUrl !== "" && (
            <a
              href={privacyUrl}
              target="_blank"
              rel="noreferrer"
              className="text-link font-semibold hover:underline"
            >
              {t("identityProofing.onScreen.overview.privacy")}
            </a>
          )}
        </div>
      )}
      {error && (
        <p role="alert" className={ERROR}>
          {error}
        </p>
      )}
      <div className="flex flex-wrap justify-end gap-2.5">
        {cancel}
        <Button size="lg" loading={starting} onClick={onContinue}>
          {t("identityProofing.onScreen.overview.continue")}
        </Button>
      </div>
    </div>
  );
}

// The app step: tapping an app starts the session in it. A flow with one app
// has none (firstMethod).
export function MethodChoice({
  methods,
  yiviPersonalData = false,
  picked,
  onChoose,
  onBack,
  starting,
  error,
}: Readonly<{
  methods: ProofingAppMethod[];
  // The Yivi app shares the registered personal data, not a document.
  yiviPersonalData?: boolean;
  // The app last tapped: it shows as starting while the session is created.
  picked: ProofingMethod;
  onChoose: (method: ProofingAppMethod) => void;
  // Absent once the session runs: there is no going back to the overview.
  onBack?: () => void;
  starting: boolean;
  error?: string;
}>): React.JSX.Element {
  const { t } = useTranslation();

  return (
    <div className="flex flex-col gap-4">
      <StepHeading>{t("identityProofing.onScreen.method.heading")}</StepHeading>
      <div className="flex flex-col gap-3">
        {methods.map((value) => {
          const busy = starting && picked === value;
          return (
            <button
              key={value}
              type="button"
              disabled={starting}
              aria-busy={busy || undefined}
              onClick={() => onChoose(value)}
              className={[
                "rounded-yivi border-line-strong bg-surface enabled:hover:bg-surface-3 flex min-h-[88px] w-full cursor-pointer items-center gap-4 border px-5 py-[18px] text-left transition-colors duration-150 disabled:cursor-not-allowed",
                busy ? "" : "disabled:opacity-50",
              ].join(" ")}
            >
              <span className="bg-tile text-tile-fg rounded-yivi flex h-10 w-10 shrink-0 items-center justify-center">
                <Icon name={METHOD_ICONS[value]} size={20} />
              </span>
              <span className="flex min-w-0 flex-1 flex-col gap-1">
                <span className="text-ink text-[16px] font-semibold">
                  {t(
                    `identityProofing.onScreen.method.${METHOD_KEYS[value]}.title`,
                  )}
                </span>
                <span className="text-ink-soft text-[14px] leading-[21px]">
                  {value === "yivi_app" && yiviPersonalData
                    ? t(
                        "identityProofing.onScreen.method.yivi.detailPersonalData",
                      )
                    : t(
                        `identityProofing.onScreen.method.${METHOD_KEYS[value]}.detail`,
                      )}
                </span>
              </span>
              {busy ? (
                <span
                  aria-hidden="true"
                  className="text-ink h-[18px] w-[18px] shrink-0 animate-spin rounded-full border-2 border-current border-t-transparent"
                />
              ) : (
                <Icon
                  name="chevron_right"
                  size={18}
                  className="text-ink shrink-0"
                />
              )}
            </button>
          );
        })}
      </div>
      {error && (
        <p role="alert" className={ERROR}>
          {error}
        </p>
      )}
      {onBack && (
        <div>
          {/* Not while a session is created: its success moves the page on
              to that session, from whichever step is showing. */}
          <Button
            variant="secondary"
            size="lg"
            icon="arrow_back"
            disabled={starting}
            onClick={onBack}
          >
            {t("identityProofing.onScreen.method.back")}
          </Button>
        </div>
      )}
    </div>
  );
}

// A verify page's current step. When step changes after the first render,
// focus moves to the step's heading, so a screen reader reads the new step
// instead of focus dropping to the page. headingLevel is the level of the
// steps' headings: h1 on a page with no title of its own.
export function StepRegion({
  step,
  headingLevel = "h2",
  children,
}: Readonly<{
  step: string;
  headingLevel?: StepHeadingLevel;
  children: React.ReactNode;
}>): React.JSX.Element {
  const ref = useRef<HTMLDivElement>(null);
  const shown = useRef(step);
  useEffect(() => {
    if (shown.current === step) return;
    shown.current = step;
    const heading = ref.current?.querySelector<HTMLElement>("h1, h2, h3");
    const target = heading ?? ref.current;
    if (heading) heading.tabIndex = -1;
    target?.focus();
  }, [step]);
  return (
    <StepHeadingLevelContext.Provider value={headingLevel}>
      <div
        ref={ref}
        tabIndex={-1}
        className="flex flex-col gap-6 outline-none [&_h1]:outline-none [&_h2]:outline-none [&_h3]:outline-none"
      >
        {children}
      </div>
    </StepHeadingLevelContext.Provider>
  );
}

// What a page shows once its check ran out unfinished: that it ended, that
// nothing was shared (message), and what the person can do next (children).
export function CheckEnded({
  message,
  children,
}: Readonly<{
  message: string;
  children: React.ReactNode;
}>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <output className="flex flex-col gap-6">
      <div className="flex flex-col gap-2.5">
        <StepHeading>{t("identityProofing.onScreen.ended.title")}</StepHeading>
        <p className="text-ink-soft text-[15px] leading-[23px]">{message}</p>
      </div>
      {children}
    </output>
  );
}

// The running session: the app's QR code and link with a countdown, until
// the request settles or the session runs out. onRestart, when set, offers a
// new session after one ended; outcomeActions go under the outcome. Once the
// session or an unstarted link ran out, the page shows renderEnded(progress)
// instead, and is told through onEnded.
export function Session({
  target,
  initial,
  deepLink,
  deepLinkExpiresAt,
  method,
  methods = [],
  yiviPersonalData = false,
  scanDocuments = [],
  passportBack = false,
  onStage,
  onMethod,
  onRestart,
  outcomeActions,
  renderEnded,
  onEnded,
  onSettled,
  diplomaMode = "off",
  diplomas = [],
  dataRequest = false,
  addressMode = "off",
  onAddressStep,
  employmentMode = "off",
  vogMode = "off",
  onDocumentStep,
}: Readonly<{
  target: VerifyTarget;
  initial: ProofingProgress;
  deepLink?: string;
  deepLinkExpiresAt?: string;
  method: ProofingMethod;
  // The apps to choose from once the document photo is in, for a session
  // started with the flow (method pending).
  methods?: ProofingAppMethod[];
  // The Yivi app shares the registered personal data (MethodChoice).
  yiviPersonalData?: boolean;
  // The documents the document photo takes, which its text names; empty is any.
  scanDocuments?: readonly string[];
  // The document photo takes a passport's back, its BSN page: the flow keeps
  // the BSN.
  passportBack?: boolean;
  // Told where the session stands, for the page's stepper.
  onStage?: (stage: SessionStage) => void;
  // Told the app picked in the session (method pending).
  onMethod?: (method: ProofingAppMethod) => void;
  onRestart?: () => void;
  outcomeActions?: React.ReactNode;
  renderEnded: (progress: ProofingProgress) => React.ReactNode;
  onEnded?: () => void;
  // Called with the progress once the session has an outcome, and the subject
  // is done adding documents when it asks for them; again whenever that
  // outcome changes (a data request's review decided).
  onSettled?: (progress: ProofingProgress) => void;
  // Whether an approved session goes on to the document step for diplomas,
  // and the extracts already added (a hosted page reopened).
  diplomaMode?: DiplomaMode;
  diplomas?: HostedDiploma[];
  // A data request: a refusal reads as the request refused, not the person
  // unverified.
  dataRequest?: boolean;
  // Whether an approved session goes on to the address step, before the
  // document step; onAddressStep is told whether it shows.
  addressMode?: AddressMode;
  onAddressStep?: (active: boolean) => void;
  // Whether an approved session goes on to the document step for the
  // Verzekeringsbericht; onDocumentStep is told whether that step shows.
  employmentMode?: EmploymentMode;
  // Whether an approved session goes on to the document step for a VOG.
  vogMode?: VogMode;
  onDocumentStep?: (active: boolean) => void;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const progress = useProofingProgressQuery(target);
  const current = progress.data ?? initial;
  const [addressDone, setAddressDone] = useState(false);
  const [documentsDone, setDocumentsDone] = useState(false);
  // The window of a statement just kept: the progress drops employmentUntil
  // once one is held, and a poll would otherwise leave the step before the
  // subject has seen what was accepted.
  const [keptUntil, setKeptUntil] = useState<string>();
  const employmentUntil = current.employmentUntil ?? keptUntil;
  // The same for a VOG just kept: the progress drops vogUntil.
  const [vogKeptUntil, setVogKeptUntil] = useState<string>();
  const vogUntil = current.vogUntil ?? vogKeptUntil;
  // The backend still waits for the statement: on continuing, the outcome is
  // the one read after it, kept or rejected for the window.
  const owed = employmentOwed(current);
  const secondsLeft = useSecondsLeft(current.linkExpiresAt);
  const view = sessionView({
    status: current.status,
    addressMode,
    addressUntil: current.addressUntil,
    addressDone,
    diplomaMode,
    diplomasUntil: current.diplomasUntil,
    employmentMode,
    employmentUntil,
    vogMode,
    vogUntil,
    documentsDone,
    employmentOwed: owed,
    secondsLeft,
  });
  const askAddress = view === "address";
  const askDocuments = view === "documents";
  const showsOutcome = view === "outcome";
  // The steps after the identity check open while it is still reviewed.
  const inReview = current.status === "needs_review";
  useEffect(() => {
    if (showsOutcome) {
      onSettled?.(current);
    }
  }, [showsOutcome, current, onSettled]);
  useEffect(() => {
    onAddressStep?.(askAddress);
  }, [askAddress, onAddressStep]);
  useEffect(() => {
    onDocumentStep?.(askDocuments);
  }, [askDocuments, onDocumentStep]);
  const over = current.status === "expired" || view === "expired";
  // Before paint, so the page drops its stepper in the same frame.
  useLayoutEffect(() => {
    if (over) {
      onEnded?.();
    }
  }, [over, onEnded]);
  const [link, setLink] = useState(deepLink);
  const [chosen, setChosen] = useState(method);
  const [picked, setPicked] = useState<ProofingAppMethod>();
  const [appLink, setAppLink] = useState({
    deepLink,
    expiresAt: deepLinkExpiresAt,
  });
  const choose = useChooseMethodMutation(target);
  // The Yivi app is done and its disclosure waits for the ID scan.
  const [yiviDone, setYiviDone] = useState(false);
  // The Idem app's phone did its part and no longer holds the session.
  const [idemDone, setIdemDone] = useState(false);
  // The ID scan comes after the app's part: once the Yivi app or the Idem
  // app did its part, or at once with no app.
  const scanning =
    current.documentScan === "pending" &&
    isProofingLive(current.status) &&
    (chosen === "browser" || current.appDone === true || yiviDone || idemDone);
  const stage = sessionStage({
    ended: showsOutcome || over,
    method: chosen,
    scanning,
  });
  useEffect(() => {
    onStage?.(stage);
  }, [stage, onStage]);
  const fresh = useNewClaimLinkMutation(target);
  const newCode = (
    <div className="flex flex-col items-center gap-1">
      <Button
        size="sm"
        variant="secondary"
        icon="scan_qrcode"
        loading={fresh.isPending}
        onClick={() =>
          fresh.mutate(undefined, {
            onSuccess: (claim) => setLink(claim.deepLink),
          })
        }
      >
        {t("identityProofing.onScreen.scan.newCode")}
      </Button>
      <p className={`${HINT} text-center`}>
        {t("identityProofing.onScreen.scan.newCodeHint")}
      </p>
      {fresh.isError && (
        <p role="alert" className={`${ERROR} text-center`}>
          {verifyErrorMessage(target, fresh.error, t)}
        </p>
      )}
    </div>
  );

  // The statement is still to give, or was just kept on this page.
  const statementAsked =
    employmentMode !== "off" && employmentUntil !== undefined;
  // The VOG likewise.
  const vogAsked = vogMode !== "off" && vogUntil !== undefined;
  const documentsUntil = current.diplomasUntil ?? employmentUntil ?? vogUntil;
  const step = sessionStep({
    view,
    status: current.status,
    method: chosen,
    scanning,
  });
  switch (step) {
    case "address":
      return (
        <AddressStep
          target={target}
          // sessionView names this step only once the window is known.
          until={current.addressUntil ?? ""}
          inReview={inReview}
          onDone={() => setAddressDone(true)}
        />
      );
    case "documents":
      return (
        <DocumentStep
          target={target}
          // sessionView names this step only once a window is known.
          until={documentsUntil ?? ""}
          diplomasAsked={
            diplomaMode !== "off" && current.diplomasUntil !== undefined
          }
          statementAsked={statementAsked}
          vogAsked={vogAsked}
          initialDiplomas={diplomas}
          initialUnchecked={current.uncheckedDiplomas ?? 0}
          inReview={inReview}
          settling={documentsDone}
          onKept={() => setKeptUntil(employmentUntil)}
          onVogKept={() => setVogKeptUntil(vogUntil)}
          onDone={() => {
            setDocumentsDone(true);
            // What was read before the statement is not handed back: a kept
            // one can open a review, and none rejects the session.
            if (statementAsked) void progress.refetch();
          }}
        />
      );
    case "ended":
      return <>{renderEnded(current)}</>;
    case "outcome":
      return (
        <SessionOutcome
          progress={current}
          actions={outcomeActions}
          dataRequest={dataRequest}
        />
      );
    // The app is chosen first: it gives the QR code, and the ID scan follows.
    case "method":
      return (
        <MethodChoice
          methods={methods}
          yiviPersonalData={yiviPersonalData}
          picked={picked ?? chosen}
          onChoose={(app) => {
            setPicked(app);
            choose.mutate(app, {
              onSuccess: (out) => {
                setAppLink({
                  deepLink: out.deepLink,
                  expiresAt: out.deepLinkExpiresAt,
                });
                setLink(out.deepLink);
                setChosen(app);
                onMethod?.(app);
              },
            });
          }}
          starting={choose.isPending}
          error={
            choose.isError
              ? verifyErrorMessage(target, choose.error, t)
              : undefined
          }
        />
      );
    // The ID scan follows the app's part, in the browser.
    case "scan":
      return (
        <DocumentScanStep
          target={target}
          documents={scanDocuments}
          passportBack={passportBack}
          sessionSecondsLeft={secondsLeft}
        />
      );
    // With no app, the photo decides the session: its outcome is on its way.
    case "finishing":
      return (
        <p className={`${HINT} text-center`}>
          {t("identityProofing.onScreen.documentScan.finishing")}
        </p>
      );
    case "app":
      break;
  }

  // The page's own link, which lasts the session: the hosted page's view,
  // and the on-screen one's when where the phone is cannot be read.
  const manualIdem = link ? (
    <>
      <StepHeading>
        {t("identityProofing.onScreen.scan.idemHeading")}
      </StepHeading>
      <div className={QR_ON_PHONE}>
        <QrCode value={link} />
        <p className={`${HINT} text-center`}>
          {t("identityProofing.onScreen.scan.idemHint")}
        </p>
      </div>
      <a href={link} target={APP_LINK_TARGET} className={LINK_BUTTON}>
        {t("identityProofing.onScreen.scan.openIdem")}
      </a>
      <Countdown seconds={secondsLeft} />
    </>
  ) : (
    // The link was shown in another window: the app carries on there,
    // unless it was closed and a new code hands the session over.
    <>
      <p className={`${HINT} text-center`}>
        {t("identityProofing.onScreen.scan.startedElsewhere")}
      </p>
      {newCode}
    </>
  );

  return (
    <div className="flex flex-col items-center gap-4">
      {chosen === "yivi_app" && (
        <YiviSession
          target={target}
          sessionSecondsLeft={secondsLeft}
          onRestart={onRestart}
          onWaitsForDocumentScan={() => setYiviDone(true)}
        />
      )}
      {chosen !== "yivi_app" && target.kind === "request" && (
        <IdemOnScreen
          target={target}
          deepLink={appLink.deepLink}
          deepLinkExpiresAt={appLink.expiresAt}
          sessionSecondsLeft={secondsLeft}
          fallback={manualIdem}
          onFinished={() => setIdemDone(true)}
        />
      )}
      {chosen !== "yivi_app" && target.kind !== "request" && manualIdem}
      {current.status === "in_progress" &&
        chosen === "idem_app" &&
        target.kind === "hosted" && (
          <p className="text-link text-[13px] font-semibold">
            {t("identityProofing.onScreen.scan.inProgress")}
          </p>
        )}
    </div>
  );
}

// The ID scan's frame: the scan page needs at least this width, and this
// height fits its steps. On a narrower screen it takes the full width.
const DOCUMENT_SCAN_FRAME_MIN_WIDTH = 650;
const DOCUMENT_SCAN_FRAME_HEIGHT = 600;

// Widens a verify page while the ID scan's frame shows: the frame's 650 px
// plus the card's and the page's padding.
export const DOCUMENT_SCAN_WIDE_PAGE =
  "has-[[data-document-scan]]:max-w-[730px]";

// The document photo, taken in the browser on the scan page (CM.com's, or
// the wallet's own for Regula DocReader), embedded
// here: the page posts this one its transaction and result when done
// (documentScanMessage), and the result is handed to the backend once.
function DocumentScanStep({
  target,
  documents,
  passportBack,
  sessionSecondsLeft,
}: Readonly<{
  target: VerifyTarget;
  documents: readonly string[];
  passportBack: boolean;
  sessionSecondsLeft: number;
}>): React.JSX.Element {
  const { t, i18n } = useTranslation();
  const start = useStartDocumentScanMutation(target);
  const finish = useFinishDocumentScanMutation(target);
  const { mutate: finishScan } = finish;
  const frame = useRef<HTMLIFrameElement>(null);
  const [unfinished, setUnfinished] = useState(false);
  const [loaded, setLoaded] = useState(false);
  // The start's own outcome, not the mutation's state (see YiviSession): a
  // start made as the step mounts is lost to the mutation's state when
  // StrictMode remounts it.
  const [scan, setScan] = useState<{ url?: string; error?: Error }>({});
  const [starting, setStarting] = useState(true);
  const scanUrl = scan.url;
  const showsFrame = scanUrl !== undefined && !unfinished && finish.isIdle;
  const locale = i18n.resolvedLanguage ?? i18n.language;
  const kinds = scanDocumentKinds(documents);
  const { mutateAsync: startScan } = start;
  const begin = useCallback((): void => {
    setStarting(true);
    setScan({});
    setUnfinished(false);
    setLoaded(false);
    startScan({ locale })
      .then(
        ({ url }) => setScan({ url }),
        (error: unknown) =>
          setScan({
            error: error instanceof Error ? error : new Error(String(error)),
          }),
      )
      .finally(() => setStarting(false));
  }, [startScan, locale]);
  // Started as the step shows, so the scan page loads while the person reads
  // what to do; once only, as each start is a new transaction.
  const started = useRef(false);
  useEffect(() => {
    if (started.current) return;
    started.current = true;
    begin();
  }, [begin]);
  useEffect(() => {
    if (!showsFrame) return;
    const scanOrigin = new URL(scanUrl).origin;
    function onMessage(event: MessageEvent): void {
      if (event.origin !== scanOrigin) return;
      const scan = documentScanMessage(
        event,
        scanUrl!,
        frame.current?.contentWindow ?? null,
      );
      if (scan?.kind === "finished") {
        finishScan({
          transactionId: scan.transactionId,
          resultId: scan.resultId,
        });
      } else if (scan) {
        setUnfinished(true);
        finishScan({ transactionId: scan.transactionId });
      }
    }
    window.addEventListener("message", onMessage);
    return () => window.removeEventListener("message", onMessage);
  }, [showsFrame, scanUrl, finishScan]);

  if (finish.isPending || finish.isSuccess) {
    return (
      <output className={`${HINT} block text-center`}>
        {t("identityProofing.onScreen.documentScan.finishing")}
      </output>
    );
  }
  function retry(): void {
    finish.reset();
    begin();
  }
  let problem: string | undefined;
  if (scan.error) {
    problem = verifyErrorMessage(target, scan.error, t);
  } else if (unfinished) {
    // Attempts left: the backend answers document_scan_failed, and a new
    // scan gives the person another go.
    problem = t("identityProofing.onScreen.documentScan.cancelled");
  } else if (finish.isError) {
    problem = verifyErrorMessage(target, finish.error, t);
  }
  return (
    <div className="flex flex-col items-center gap-4 text-center">
      <span className="bg-tile text-tile-fg rounded-yivi flex h-12 w-12 items-center justify-center">
        <Icon name="personal" size={24} />
      </span>
      <StepHeading>
        {kinds.length === 1
          ? t(`identityProofing.onScreen.documentScan.headings.${kinds[0]}`)
          : t("identityProofing.onScreen.documentScan.heading")}
      </StepHeading>
      <p className={HINT}>
        {t("identityProofing.onScreen.documentScan.hint", {
          documents: new Intl.ListFormat(locale, {
            type: "disjunction",
          }).format(
            kinds.map((kind) =>
              kind === "passport" && !passportBack
                ? t("identityProofing.onScreen.documentScan.passportFront")
                : t(`identityProofing.onScreen.documentScan.sides.${kind}`),
            ),
          ),
        })}
      </p>
      {passportBack && kinds.includes("passport") && (
        <p className={HINT}>
          {t("identityProofing.onScreen.documentScan.passportHint")}
        </p>
      )}
      {starting || showsFrame ? (
        <div
          className="relative w-full"
          style={{
            minWidth: `min(${DOCUMENT_SCAN_FRAME_MIN_WIDTH}px, 100%)`,
            height: DOCUMENT_SCAN_FRAME_HEIGHT,
          }}
        >
          {showsFrame && (
            <iframe
              ref={frame}
              src={scanUrl}
              title={t("identityProofing.onScreen.documentScan.frameTitle")}
              allow="camera"
              // The scan page posts its outcome to this origin, which Firefox
              // tells it by the referrer only.
              referrerPolicy="strict-origin"
              data-document-scan=""
              onLoad={() => setLoaded(true)}
              className="rounded-yivi border-line h-full w-full border"
            />
          )}
          {/* Until the scan page has loaded, so the step never looks stuck. */}
          {!loaded && (
            <output className="rounded-yivi border-line bg-surface absolute inset-0 flex flex-col items-center justify-center gap-3 border">
              <span
                aria-hidden="true"
                className="text-ink h-6 w-6 animate-spin rounded-full border-2 border-current border-t-transparent"
              />
              <span className={HINT}>
                {t("identityProofing.onScreen.documentScan.loading")}
              </span>
            </output>
          )}
        </div>
      ) : (
        <>
          {problem && (
            <p role="alert" className={ERROR}>
              {problem}
            </p>
          )}
          <Button size="lg" loading={starting} onClick={retry}>
            {t(
              problem
                ? "identityProofing.onScreen.documentScan.retry"
                : "identityProofing.onScreen.documentScan.start",
            )}
          </Button>
        </>
      )}
      <Countdown seconds={sessionSecondsLeft} />
    </div>
  );
}

// What a step after the identity check says of it: verified, or done and
// waiting for a reviewer while the subject goes on.
function IdentityCheckBanner({
  inReview,
  done,
}: Readonly<{ inReview: boolean; done: string }>): React.JSX.Element {
  const { t } = useTranslation();
  return inReview ? (
    <p className="bg-tile text-ink rounded-yivi flex items-center gap-2 px-3 py-2 text-[13px] font-semibold">
      <Icon name="time" className="text-tile-fg shrink-0" />
      {t("identityProofing.onScreen.identityInReview")}
    </p>
  ) : (
    <p className="bg-success-bg text-ink rounded-yivi flex items-center gap-2 px-3 py-2 text-[13px] font-semibold">
      <Icon name="valid" className="text-success shrink-0" />
      {done}
    </p>
  );
}

// A document the step asks for: where its owner downloads it.
const DOCUMENT_SOURCES = {
  diplomas: {
    href: MIJN_DUO_URL,
    open: "identityProofing.diplomas.how.openDuo",
  },
  employment: {
    href: MIJN_UWV_URL,
    open: "identityProofing.employment.how.openUwv",
  },
} as const;

// One document the step asks for: whether a file of it was kept, and how to
// get it, linking to where it is downloaded.
function AskedDocument({
  section,
  added,
}: Readonly<{
  section: "diplomas" | "employment";
  added: boolean;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const source = DOCUMENT_SOURCES[section];
  return (
    <AskedDocumentItem section={section} added={added}>
      <span className={HINT}>
        {t(`identityProofing.${section}.how.login`)}{" "}
        <a
          href={source.href}
          target="_blank"
          rel="noreferrer"
          className="text-link font-semibold hover:underline"
        >
          {t(source.open)}
        </a>
      </span>
      <span className={HINT}>
        {t(`identityProofing.${section}.how.download`)}
      </span>
    </AskedDocumentItem>
  );
}

// The VOG the step asks for: Justis sends it as a PDF, which is the file
// validatie.nl can check; there is no portal to download it again.
function AskedVog({ added }: Readonly<{ added: boolean }>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <AskedDocumentItem section="vog" added={added}>
      <span className={HINT}>{t("identityProofing.vog.how.file")}</span>
    </AskedDocumentItem>
  );
}

function AskedDocumentItem({
  section,
  added,
  children,
}: Readonly<{
  section: "diplomas" | "employment" | "vog";
  added: boolean;
  children: React.ReactNode;
}>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <li className="border-line rounded-yivi flex flex-col gap-1.5 border px-4 py-3">
      <span className="flex items-center justify-between gap-3">
        <span className="text-ink text-[14px] font-semibold">
          {t(`identityProofing.documents.kinds.${section}`)}
        </span>
        <StatusText tone={added ? "green" : "default"}>
          {t(
            added
              ? "identityProofing.documents.added"
              : "identityProofing.documents.needed",
          )}
        </StatusText>
      </span>
      {children}
    </li>
  );
}

// A VOG kept: the day Justis issued it and the screening it covers.
function KeptVog({ kept }: Readonly<{ kept: ProofingVog }>): React.JSX.Element {
  const { t } = useTranslation();
  const formatDate = useDateFormatter();
  return (
    <div className="bg-success-bg rounded-yivi flex items-start gap-3 px-4 py-3">
      <Icon name="valid" className="text-success mt-0.5 shrink-0" />
      <span className="flex min-w-0 flex-col gap-1">
        <span className="text-ink text-[14px] font-semibold">
          {t("identityProofing.vog.kept", {
            date: formatDate(kept.issueDate),
          })}
        </span>
        <span className="text-ink-soft text-[12.5px]">
          {t("identityProofing.vog.keptChecks")}
        </span>
      </span>
    </div>
  );
}

// A kept Verzekeringsbericht: its date, that it checked out, why it goes to
// review when it does, and the relations current on it.
function KeptStatement({
  kept,
}: Readonly<{ kept: ProofingEmployment }>): React.JSX.Element {
  const { t } = useTranslation();
  const formatDate = useDateFormatter();
  const formatMonth = useMonthFormatter();
  const review = employmentReview(kept);
  return (
    <div className="bg-success-bg rounded-yivi flex items-start gap-3 px-4 py-3">
      <Icon name="valid" className="text-success mt-0.5 shrink-0" />
      <span className="flex min-w-0 flex-col gap-1">
        <span className="text-ink text-[14px] font-semibold">
          {t("identityProofing.employment.kept", {
            date: formatDate(kept.statementDate),
          })}
        </span>
        <span className="text-ink-soft text-[12.5px]">
          {t("identityProofing.employment.keptChecks")}
        </span>
        {review !== undefined && (
          <span className="text-ink text-[12.5px] font-semibold">
            {t(EMPLOYMENT_REVIEW_KEYS[review])}
          </span>
        )}
        {kept.relations.length === 0 ? (
          <span className="text-ink-soft text-[12.5px]">
            {t("identityProofing.employment.noRelations")}
          </span>
        ) : (
          <ul className="flex flex-col gap-0.5">
            {kept.relations.map((r, i) => (
              <li
                key={`${r.payrollTaxNumber}-${i}`}
                className="text-ink text-[12.5px]"
              >
                <span className="font-semibold">{r.employer}</span>{" "}
                {r.kind === EMPLOYMENT_KIND.benefit && (
                  <span className="text-ink-soft">
                    {t("identityProofing.employment.benefit")}{" "}
                  </span>
                )}
                {r.kind === EMPLOYMENT_KIND.otherIncome && (
                  <span className="text-ink-soft">
                    {t("identityProofing.employment.otherIncome")}{" "}
                  </span>
                )}
                <span className="text-ink-soft">
                  {t("identityProofing.employment.period", {
                    from: formatMonth(r.from),
                    to: formatMonth(r.to),
                  })}
                </span>
              </li>
            ))}
          </ul>
        )}
      </span>
    </div>
  );
}

// After the identity check: the subject uploads the documents the flow asks
// for, their DUO diploma extracts and UWV's Verzekeringsbericht, as many as
// they like in one go. Each file is read as the document its seal names and
// checked at once against that issuer's seal and their proven name and date
// of birth. The step ends when the subject continues once every asked
// document has a kept file, or when the time to add them is up. A file whose
// seal could not be checked counts as given: a reviewer checks it.
// settling is the subject having continued while the page waits for what
// the backend holds after it.
function DocumentStep({
  target,
  until,
  diplomasAsked,
  statementAsked,
  vogAsked,
  initialDiplomas,
  initialUnchecked,
  inReview,
  settling,
  onKept,
  onVogKept,
  onDone,
}: Readonly<{
  target: VerifyTarget;
  until: string;
  diplomasAsked: boolean;
  statementAsked: boolean;
  vogAsked: boolean;
  initialDiplomas: HostedDiploma[];
  initialUnchecked: number;
  inReview: boolean;
  settling: boolean;
  onKept: () => void;
  onVogKept: () => void;
  onDone: () => void;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const formatDate = useDateFormatter();
  const upload = useUploadDocumentsMutation(target);
  const fileInput = useRef<HTMLInputElement>(null);
  const [held, setHeld] = useState<HostedDiploma[]>(initialDiplomas);
  const [kept, setKept] = useState<ProofingEmployment>();
  const [keptVog, setKeptVog] = useState<ProofingVog>();
  const [refused, setRefused] = useState<DocumentVerdict[]>([]);
  const [uncheckedNow, setUncheckedNow] = useState<DocumentVerdict[]>([]);
  // Read once: the progress poll counts this page's uploads too.
  const [uncheckedAtStart] = useState(initialUnchecked);
  const uncheckedDiplomas =
    uncheckedAtStart + uncheckedNow.filter((v) => v.kind === "diploma").length;
  const statementsUnchecked = uncheckedNow.filter(
    (v) => v.kind === "employment",
  ).length;
  const statementGiven = kept !== undefined || statementsUnchecked > 0;
  const diplomasGiven = held.length + uncheckedDiplomas;
  const uncheckedCount = uncheckedDiplomas + statementsUnchecked;
  // What the last upload decided, for a screen reader: the lists below
  // appear without moving focus.
  const [announced, setAnnounced] = useState("");
  const secondsLeft = useSecondsLeft(until);
  const open = secondsLeft > 0;
  const canFinish = documentStepDone({
    diplomasAsked,
    diplomasHeld: diplomasGiven,
    statementAsked,
    statementKept: statementGiven,
    vogAsked,
    vogKept: keptVog !== undefined,
    secondsLeft,
  });
  // A diploma can always be added while open; the statement until one is
  // kept, as one whose seal waits may be the wrong file; the VOG until one
  // is kept.
  const takesMore =
    open &&
    (diplomasAsked ||
      (statementAsked && kept === undefined) ||
      (vogAsked && keptVog === undefined));
  const nothingYet =
    diplomasGiven === 0 && !statementGiven && keptVog === undefined;

  function check(files: File[]): void {
    if (files.length === 0) return;
    upload.mutate(files, {
      onSuccess: (verdicts) => {
        setHeld((current) => [
          ...current,
          ...verdicts.flatMap((v) => (v.diploma ? [v.diploma] : [])),
        ]);
        const statement = verdicts.find((v) => v.employment)?.employment;
        const split = splitVerdicts(verdicts);
        if (statement !== undefined) {
          setKept(statement);
        }
        if (statement !== undefined || split.statementUnchecked) {
          onKept();
        }
        const vog = verdicts.find((v) => v.vog)?.vog;
        if (vog !== undefined) {
          setKeptVog(vog);
          onVogKept();
        }
        setUncheckedNow((current) => [...current, ...split.unchecked]);
        setRefused(split.refused);
        setAnnounced(
          t("identityProofing.documents.verdictsAnnounced", {
            accepted: verdicts.length - split.refused.length,
            refused: split.refused.length,
          }),
        );
      },
    });
  }

  let uploadLabel: string = t("identityProofing.documents.chooseAnother");
  if (upload.isPending) {
    uploadLabel = t("identityProofing.documents.checking");
  } else if (nothingYet) {
    uploadLabel = t("identityProofing.documents.choose");
  }

  return (
    <div className="flex w-full flex-col gap-5">
      {/* Mounted throughout, so each upload's verdicts are announced. */}
      <output className="sr-only">{announced}</output>
      <IdentityCheckBanner
        inReview={inReview}
        done={t("identityProofing.documents.identityDone")}
      />

      <div className="flex flex-col gap-1">
        <StepHeading>{t("identityProofing.documents.heading")}</StepHeading>
        <p className={HINT}>{t("identityProofing.documents.intro")}</p>
      </div>

      <ul className="flex flex-col gap-2">
        {diplomasAsked && (
          <AskedDocument section="diplomas" added={diplomasGiven > 0} />
        )}
        {statementAsked && (
          <AskedDocument section="employment" added={statementGiven} />
        )}
        {vogAsked && <AskedVog added={keptVog !== undefined} />}
      </ul>

      {held.length > 0 && (
        <ul className="flex flex-col gap-2">
          {held.map((d, i) => (
            <li
              key={`${d.qualification}-${i}`}
              className="bg-success-bg rounded-yivi flex items-start gap-3 px-4 py-3"
            >
              <Icon name="valid" className="text-success mt-0.5 shrink-0" />
              <span className="flex min-w-0 flex-col gap-0.5">
                <span className="text-ink text-[14px] font-semibold">
                  {d.qualification}
                </span>
                <span className="text-ink-soft text-[12.5px]">
                  {diplomaDetail(d, formatDate, t)}
                </span>
              </span>
            </li>
          ))}
        </ul>
      )}

      {kept !== undefined && <KeptStatement kept={kept} />}
      {keptVog !== undefined && <KeptVog kept={keptVog} />}

      {uncheckedCount > 0 && (
        <p className="bg-tile text-ink rounded-yivi flex items-start gap-3 px-4 py-3 text-[13px]">
          <Icon name="time" className="text-tile-fg mt-0.5 shrink-0" />
          {t("identityProofing.documents.sealPending", {
            count: uncheckedCount,
          })}
        </p>
      )}

      {refused.length > 0 && (
        <ul className="flex flex-col gap-2">
          {refused.map((v, i) => (
            <li
              key={`${v.fileName}-${i}`}
              className="bg-error-bg rounded-yivi flex items-start gap-3 px-4 py-3"
            >
              <Icon name="invalid" className="text-error mt-0.5 shrink-0" />
              <span className="flex min-w-0 flex-col gap-0.5">
                <span className="text-ink truncate text-[13.5px] font-semibold">
                  {v.fileName}
                </span>
                <span className="text-ink-soft text-[12.5px]">
                  {documentRejectionReason(v, t)}
                </span>
              </span>
            </li>
          ))}
        </ul>
      )}

      {takesMore && (
        <div className="flex flex-col gap-2">
          <input
            ref={fileInput}
            type="file"
            accept="application/pdf"
            multiple
            className="hidden"
            onChange={(event) => {
              const files = Array.from(event.target.files ?? []);
              // Reset so picking the same file again fires onChange.
              event.target.value = "";
              check(files);
            }}
          />
          <Button
            variant={nothingYet ? "primary" : "secondary"}
            icon="add"
            className="w-full"
            loading={upload.isPending}
            onClick={() => fileInput.current?.click()}
          >
            {uploadLabel}
          </Button>
          <p className={HINT}>{t("identityProofing.documents.unchanged")}</p>
          {upload.isError && (
            <p role="alert" className={ERROR}>
              {verifyErrorMessage(target, upload.error, t)}
            </p>
          )}
        </div>
      )}
      {!open && (
        <p className={HINT}>{t("identityProofing.documents.closed")}</p>
      )}

      <div className="border-line flex items-center justify-between gap-3 border-t pt-4">
        {open ? <Countdown seconds={secondsLeft} /> : <span />}
        <Button
          variant={canFinish ? "primary" : "secondary"}
          icon="arrow_front"
          disabled={!canFinish || upload.isPending}
          loading={settling}
          onClick={onDone}
        >
          {t("identityProofing.documents.continue")}
        </Button>
      </div>
      {!canFinish && (
        <p className={`${HINT} -mt-3 text-right`}>
          {t("identityProofing.documents.needAll")}
        </p>
      )}
    </div>
  );
}

// Postal code and house number first: in the Netherlands they fill in the
// street and city.
const ADDRESS_FIELDS = [
  "postalCode",
  "houseNumber",
  "street",
  "city",
  "country",
] as const satisfies readonly (keyof ProofingAddressInput)[];

const ADDRESS_AUTOCOMPLETE: Record<keyof ProofingAddressInput, string> = {
  street: "address-line1",
  houseNumber: "off",
  postalCode: "postal-code",
  city: "address-level2",
  country: "country-name",
};

const EMPTY_ADDRESS: ProofingAddressInput = {
  street: "",
  houseNumber: "",
  postalCode: "",
  city: "",
  country: "",
};

// After the identity check: the subject enters their postal address. It is
// what they declare, kept beside the proven identity. The step ends once it
// is kept, or the time to enter it is up.
function AddressStep({
  target,
  until,
  inReview,
  onDone,
}: Readonly<{
  target: VerifyTarget;
  until: string;
  inReview: boolean;
  onDone: () => void;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const submit = useSubmitAddressMutation(target);
  const [address, setAddress] = useState<ProofingAddressInput>(EMPTY_ADDRESS);
  const [touched, setTouched] = useState(false);
  const postalCode = useDebouncedValue(
    address.postalCode,
    ADDRESS_LOOKUP_DEBOUNCE_MS,
  );
  const houseNumber = useDebouncedValue(
    address.houseNumber,
    ADDRESS_LOOKUP_DEBOUNCE_MS,
  );
  const lookupInput = addressLookup(postalCode, houseNumber);
  const lookup = useAddressLookupQuery(target, lookupInput);
  const match = lookup.data && matchingAddress(lookup.data, houseNumber);

  // The address the form was last filled in from, so a field edited after it
  // is left as typed.
  const [filledFor, setFilledFor] = useState("");
  const matchKey = `${lookupInput?.postalCode} ${match?.houseNumber}`;
  if (match !== undefined && matchKey !== filledFor) {
    setFilledFor(matchKey);
    fill(match);
  }

  const secondsLeft = useSecondsLeft(until);
  const open = secondsLeft > 0;
  const missing = ADDRESS_FIELDS.filter((f) => address[f].trim() === "");

  function save(event: React.SubmitEvent<HTMLFormElement>): void {
    event.preventDefault();
    setTouched(true);
    if (missing.length > 0) return;
    submit.mutate(address, { onSuccess: onDone });
  }

  // The register's address fills the form as the register writes it; the
  // house number is kept as typed until it is picked.
  function fill(found: RegisterAddress, houseNumber?: string): void {
    setAddress((current) => ({
      ...found,
      houseNumber: houseNumber ?? current.houseNumber,
      country: t("identityProofing.address.netherlands"),
    }));
  }

  return (
    <form className="flex w-full flex-col gap-5" onSubmit={save} noValidate>
      <IdentityCheckBanner
        inReview={inReview}
        done={t("identityProofing.address.identityDone")}
      />

      <div className="flex flex-col gap-1">
        <StepHeading>{t("identityProofing.address.heading")}</StepHeading>
        <p className={HINT}>{t("identityProofing.address.intro")}</p>
      </div>

      {open ? (
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-[2fr_1fr]">
          {ADDRESS_FIELDS.map((field) => {
            const invalid = touched && missing.includes(field);
            return (
              <div
                key={field}
                className={`flex flex-col gap-1 ${field === "country" ? "sm:col-span-2" : ""}`}
              >
                <label htmlFor={`proofing-address-${field}`} className={LABEL}>
                  {t(`identityProofing.address.fields.${field}`)}
                </label>
                <Input
                  id={`proofing-address-${field}`}
                  autoComplete={ADDRESS_AUTOCOMPLETE[field]}
                  value={address[field]}
                  aria-invalid={invalid}
                  aria-describedby={
                    invalid ? `proofing-address-${field}-error` : undefined
                  }
                  onChange={(event) =>
                    setAddress((current) => ({
                      ...current,
                      [field]: event.target.value,
                    }))
                  }
                />
                {invalid && (
                  <p id={`proofing-address-${field}-error`} className={ERROR}>
                    {t("identityProofing.address.required")}
                  </p>
                )}
              </div>
            );
          })}
          <div aria-live="polite" className="sm:col-span-2">
            {match === undefined && lookup.isFetched && (
              <AddressLookupResult
                found={lookup.data}
                unavailable={lookup.isError}
                onPick={(a) => fill(a, a.houseNumber)}
              />
            )}
          </div>
        </div>
      ) : (
        <p className={HINT}>{t("identityProofing.address.closed")}</p>
      )}
      {submit.isError && (
        <p role="alert" className={ERROR}>
          {proofingErrorMessage(submit.error, t)}
        </p>
      )}

      <div className="border-line flex items-center justify-between gap-3 border-t pt-4">
        {open ? <Countdown seconds={secondsLeft} /> : <span />}
        {open ? (
          <Button type="submit" icon="arrow_front" loading={submit.isPending}>
            {t("identityProofing.address.save")}
          </Button>
        ) : (
          <Button variant="secondary" icon="arrow_front" onClick={onDone}>
            {t("identityProofing.address.continue")}
          </Button>
        )}
      </div>
    </form>
  );
}

// What the lookup found at a postal code and house number that is none of the
// register's addresses: the addresses at that number to pick from, or why
// there are none.
function AddressLookupResult({
  found,
  unavailable,
  onPick,
}: Readonly<{
  found: RegisterAddress[] | undefined;
  unavailable: boolean;
  onPick: (address: RegisterAddress) => void;
}>): React.JSX.Element | null {
  const { t } = useTranslation();
  if (unavailable) {
    return (
      <p className={HINT}>{t("identityProofing.address.lookup.unavailable")}</p>
    );
  }
  if (found === undefined) {
    return null;
  }
  if (found.length === 0) {
    return <p className={HINT}>{t("identityProofing.address.lookup.none")}</p>;
  }
  return (
    <div className="flex flex-col gap-1">
      <p className={HINT}>{t("identityProofing.address.lookup.choose")}</p>
      <ul className="border-line rounded-yivi divide-line flex flex-col divide-y border">
        {found.map((a) => (
          <li key={a.houseNumber}>
            <button
              type="button"
              className="text-ink hover:bg-surface-3 w-full px-3 py-2 text-left text-[13px]"
              onClick={() => onPick(a)}
            >
              {`${a.street} ${a.houseNumber}, ${a.postalCode} ${a.city}`}
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}

// The line under a diploma's qualification: who awarded it, when, its level.
function diplomaDetail(
  d: HostedDiploma,
  formatDate: (iso: string) => string,
  t: TFunction,
): string {
  const parts = [d.institution, formatDate(d.dateAwarded)];
  if (d.nlqfLevel) {
    parts.push(t("identityProofing.diplomas.level", { level: d.nlqfLevel }));
  }
  return parts.join(" · ");
}

// A code the page shows for the Idem app: a claim while no phone scanned
// (for "waiting"), a handover once the app left (for "away"); expiresAt is
// absent when unknown.
interface IdemCode {
  deepLink: string;
  expiresAt?: string;
  for: ProofingApp;
}

// The Idem app's part on the member's screen, following the phone: its QR
// while nobody scanned (renewed as it lapses), hidden while the app holds the
// session, and a handover QR the moment the app is closed, so whoever is beside
// the subject scans it without asking. fallback is the manual "new code" for
// when where the phone is cannot be read. Once the app did its part the
// phone no longer holds the session: no code, and onFinished hands the page on.
function IdemOnScreen({
  target,
  deepLink,
  deepLinkExpiresAt,
  sessionSecondsLeft,
  fallback,
  onFinished,
}: Readonly<{
  target: Extract<VerifyTarget, { kind: "request" }>;
  deepLink?: string;
  deepLinkExpiresAt?: string;
  sessionSecondsLeft: number;
  fallback: React.ReactNode;
  onFinished?: () => void;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const app = useProofingAppQuery(target.slug, target.requestId, true);
  const fresh = useNewClaimLinkMutation(target);
  const { mutate, isPending } = fresh;
  const [code, setCode] = useState<IdemCode | undefined>(
    deepLink
      ? { deepLink, expiresAt: deepLinkExpiresAt, for: "waiting" }
      : undefined,
  );
  const codeSecondsLeft = useSecondsLeft(code?.expiresAt);
  const codeLapsed = code?.expiresAt !== undefined && codeSecondsLeft === 0;
  // Until the first read, the page's own claim is what shows.
  const state = app.data ?? "waiting";
  const shown = code?.for === state && !codeLapsed ? code : undefined;

  // Once the app holds the session its claim was used, or its return
  // cancelled the handover: neither code may show again.
  const [seen, setSeen] = useState(app.data);
  if (app.data !== seen) {
    setSeen(app.data);
    if (app.data === "connected" || app.data === "finished") setCode(undefined);
  }
  const finished = app.data === "finished";
  useEffect(() => {
    if (finished) onFinished?.();
  }, [finished, onFinished]);
  // The latest read, for a mint that answers after the app came back.
  const latest = useRef(app.data);
  // The poll the last mint was for: a refused one waits for the next poll.
  const mintedFor = useRef(0);
  useEffect(() => {
    latest.current = app.data;
    if (
      app.data === undefined ||
      app.data === "connected" ||
      app.data === "finished"
    ) {
      return;
    }
    if (shown || isPending || mintedFor.current === app.dataUpdatedAt) return;
    mintedFor.current = app.dataUpdatedAt;
    const wanted = app.data;
    mutate(undefined, {
      onSuccess: (claim) => {
        if (latest.current === wanted) setCode({ ...claim, for: wanted });
      },
    });
  }, [app.data, app.dataUpdatedAt, shown, isPending, mutate]);

  if (app.data === undefined && app.isError) {
    return <>{fallback}</>;
  }
  if (finished) {
    return (
      <div className="flex flex-col items-center gap-2 text-center">
        <span className="bg-tile text-tile-fg rounded-yivi flex h-12 w-12 items-center justify-center">
          <Icon name="phone" size={24} />
        </span>
        <StepHeading>
          {t("identityProofing.onScreen.scan.finishedHeading")}
        </StepHeading>
        <p className={HINT}>
          {t("identityProofing.onScreen.scan.finishedHint")}
        </p>
        <Countdown seconds={sessionSecondsLeft} />
      </div>
    );
  }
  if (state === "connected") {
    return (
      <div className="flex flex-col items-center gap-2 text-center">
        <span className="bg-tile text-tile-fg rounded-yivi flex h-12 w-12 items-center justify-center">
          <Icon name="phone" size={24} />
        </span>
        <StepHeading>
          {t("identityProofing.onScreen.scan.connectedHeading")}
        </StepHeading>
        <p className={HINT}>
          {t("identityProofing.onScreen.scan.connectedHint")}
        </p>
        <Countdown seconds={sessionSecondsLeft} />
      </div>
    );
  }
  const away = state === "away";
  const heading = t(
    away
      ? "identityProofing.onScreen.scan.awayHeading"
      : "identityProofing.onScreen.scan.idemHeading",
  );
  const hint = t(
    away
      ? "identityProofing.onScreen.scan.awayHint"
      : "identityProofing.onScreen.scan.idemHint",
  );
  if (!shown) {
    return (
      <div className="flex flex-col items-center gap-4">
        <StepHeading>{heading}</StepHeading>
        <QrPlaceholder
          label={t("identityProofing.onScreen.scan.newCodeLoading")}
        />
        {fresh.isError && (
          <p className={`${ERROR} text-center`}>
            {proofingErrorMessage(fresh.error, t)}
          </p>
        )}
      </div>
    );
  }
  return (
    <IdemQr
      heading={heading}
      hint={hint}
      code={shown}
      seconds={sessionSecondsLeft}
    />
  );
}

function IdemQr({
  heading,
  hint,
  code,
  seconds,
}: Readonly<{
  heading: string;
  hint: string;
  code: IdemCode;
  seconds: number;
}>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <div className="flex flex-col items-center gap-4">
      <StepHeading>{heading}</StepHeading>
      <div className={QR_ON_PHONE}>
        <QrCode value={code.deepLink} />
        <p className={`${HINT} text-center`}>{hint}</p>
      </div>
      <a href={code.deepLink} target={APP_LINK_TARGET} className={LINK_BUTTON}>
        {t("identityProofing.onScreen.scan.openIdem")}
      </a>
      <Countdown seconds={seconds} />
    </div>
  );
}

// The Yivi app's part: start the disclosure and show its QR until the subject
// has shared. The disclosure decides the session: no face check follows.
function YiviSession({
  target,
  sessionSecondsLeft,
  onRestart,
  onWaitsForDocumentScan,
}: Readonly<{
  target: VerifyTarget;
  sessionSecondsLeft: number;
  onRestart?: () => void;
  // Told once the person finished in the Yivi app and the ID scan is next.
  onWaitsForDocumentScan?: () => void;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const { mutateAsync } = useStartProofingYiviMutation(target);
  // The start's own outcome, not the mutation's state: StrictMode's remount
  // detaches the mutation from this component, which then never hears back.
  const [start, setStart] = useState<{
    data?: ProofingYiviStart;
    error?: Error;
  }>({});
  // Once per mount: StrictMode runs an effect twice in development, and each
  // run would start a Yivi session of its own.
  const started = useRef(false);
  useEffect(() => {
    if (started.current) return;
    started.current = true;
    mutateAsync().then(
      (data) => setStart({ data }),
      (error: unknown) =>
        setStart({
          error: error instanceof Error ? error : new Error(String(error)),
        }),
    );
  }, [mutateAsync]);
  const yiviSecondsLeft = useSecondsLeft(start.data?.expiresAt);
  const secondsLeft = start.data
    ? Math.min(sessionSecondsLeft, yiviSecondsLeft)
    : sessionSecondsLeft;
  // Polling stops once the session has expired: nothing can finish it then.
  const disclosure = useYiviDisclosureQuery(
    target,
    start.data !== undefined && secondsLeft > 0,
  );
  const waitsForScan = disclosure.data?.waitsForDocumentScan === true;
  useEffect(() => {
    if (waitsForScan) {
      onWaitsForDocumentScan?.();
    }
  }, [waitsForScan, onWaitsForDocumentScan]);

  if (start.error) {
    return (
      <Failed
        message={verifyErrorMessage(target, start.error, t)}
        onRestart={onRestart}
      />
    );
  }
  if (pollFailedForGood(disclosure.error)) {
    return (
      <Failed
        message={verifyErrorMessage(target, disclosure.error, t)}
        onRestart={onRestart}
      />
    );
  }
  if (disclosure.data?.done) {
    if (!disclosure.data.ok) {
      return (
        <Failed
          message={t("identityProofing.onScreen.yiviEnded", {
            reason: yiviEndReason(disclosure.data.code, t),
          })}
          onRestart={onRestart}
        />
      );
    }
    // The disclosure decided the session: the request's own poll shows the
    // outcome once it is recorded.
    return (
      <output className={`${HINT} block text-center`}>
        {t("identityProofing.onScreen.yiviShared")}
      </output>
    );
  }
  if (start.data && secondsLeft === 0) {
    return <Expired onRestart={onRestart} />;
  }

  const link =
    start.data === undefined
      ? undefined
      : yiviUniversalLink(start.data.walletLink);
  return (
    <>
      <StepHeading>
        {t("identityProofing.onScreen.scan.yiviHeading")}
      </StepHeading>
      <div className={QR_ON_PHONE}>
        {link === undefined ? (
          <QrPlaceholder label={t("identityProofing.onScreen.scan.starting")} />
        ) : (
          <QrCode value={link} />
        )}
        <p className={`${HINT} text-center`}>
          {t("identityProofing.onScreen.scan.yiviHint")}
        </p>
      </div>
      {link !== undefined && (
        <a href={link} target={APP_LINK_TARGET} className={LINK_BUTTON}>
          {t("identityProofing.onScreen.scan.openYivi")}
        </a>
      )}
      <p className={`${HINT} text-center`}>
        {t("identityProofing.onScreen.scan.getYivi")}{" "}
        <a
          href={YIVI_APP_STORE_URL}
          target="_blank"
          rel="noreferrer"
          className="text-link font-semibold hover:underline"
        >
          {t("identityProofing.onScreen.scan.appStore")}
        </a>
        {" · "}
        <a
          href={YIVI_PLAY_STORE_URL}
          target="_blank"
          rel="noreferrer"
          className="text-link font-semibold hover:underline"
        >
          {t("identityProofing.onScreen.scan.playStore")}
        </a>
      </p>
      <p className={`${HINT} text-center`}>
        <a
          href={t("identityProofing.onScreen.scan.yiviPrivacyUrl")}
          target="_blank"
          rel="noreferrer"
          className="text-link font-semibold hover:underline"
        >
          {t("identityProofing.onScreen.scan.yiviPrivacy")}
        </a>
      </p>
      {start.data && <Countdown seconds={secondsLeft} />}
    </>
  );
}

function yiviEndReason(code: string | undefined, t: TFunction): string {
  if (code === "document_not_accepted") {
    return t("identityProofing.onScreen.yiviCodes.documentNotAccepted");
  }
  if (code === "age_not_disclosed") {
    return t("identityProofing.onScreen.yiviCodes.ageNotDisclosed");
  }
  if (code === "face_not_verified") {
    return t("identityProofing.onScreen.yiviCodes.faceNotVerified");
  }
  return code ?? t("identityProofing.errors.generic");
}

// A "delete my data" request the org's legal retention declined: the org's
// reason in the language of the page, and the date all the data can go.
function LegalRetentionOutcome({
  legal,
  actions,
}: Readonly<{
  legal: HostedLegalRetention;
  actions?: React.ReactNode;
}>): React.JSX.Element {
  const { t, i18n } = useTranslation();
  const formatDate = useDateFormatter();
  return (
    <Outcome
      tone="error"
      icon="invalid"
      title={t("identityProofing.onScreen.outcome.legalRetention.title")}
      message={legalReasonIn(legal.reason, i18n.language)}
      action={
        <div className="flex flex-col items-center gap-3">
          <p className="text-ink text-[13.5px]">
            {t("identityProofing.onScreen.outcome.legalRetention.until", {
              date: formatDate(legal.until),
            })}
          </p>
          {actions}
        </div>
      }
    />
  );
}

// Each extra step on the person's end screen, as whether the org has it.
function PersonSteps({
  steps,
}: Readonly<{ steps?: ProofingStep[] }>): React.JSX.Element | null {
  const { t } = useTranslation();
  if (!steps?.length) {
    return null;
  }
  return (
    <ul className="mt-4 flex flex-col gap-1 text-[13.5px]">
      {steps.map((step) => {
        const state = personStepState(step);
        return (
          <li key={step.kind}>
            {isPartKind(step.kind)
              ? t(`identityProofing.onScreen.outcome.steps.kinds.${step.kind}`)
              : step.kind}{" "}
            ·{" "}
            <StatusText tone={PERSON_STEP_TONES[state]}>
              {t(`identityProofing.onScreen.outcome.steps.state.${state}`)}
            </StatusText>
          </li>
        );
      })}
    </ul>
  );
}

function SessionOutcome({
  progress,
  actions,
  dataRequest,
}: Readonly<{
  progress: ProofingProgress;
  actions?: React.ReactNode;
  dataRequest: boolean;
}>): React.JSX.Element {
  const { t } = useTranslation();
  // An erasure the legal retention declined says why and until when, before
  // the refusal any other data request gets.
  if (progress.status === "rejected" && progress.legalRetention) {
    return (
      <LegalRetentionOutcome
        legal={progress.legalRetention}
        actions={actions}
      />
    );
  }
  if (
    progress.status === "rejected" &&
    dataRequest &&
    dataRequestRefusal(progress.errorCode) !== undefined
  ) {
    return (
      <Outcome
        tone="info"
        role="status"
        icon="invalid"
        title={t("identityProofing.onScreen.outcome.refused.title")}
        message={t("identityProofing.onScreen.outcome.refused.message")}
        action={actions}
      />
    );
  }
  switch (progress.status) {
    case "approved":
      return (
        <Outcome
          tone="success"
          role="status"
          icon="valid"
          title={t("identityProofing.onScreen.outcome.approved.title")}
          message={t("identityProofing.onScreen.outcome.approved.message")}
          details={<PersonSteps steps={progress.steps} />}
          action={actions}
        />
      );
    case "rejected":
      return (
        <Outcome
          tone="error"
          icon="invalid"
          role="alert"
          title={t("identityProofing.onScreen.outcome.rejected.title")}
          message={
            progress.errorCode
              ? proofingRejectionReason(progress.errorCode, t)
              : t("identityProofing.onScreen.outcome.rejected.message")
          }
          action={actions}
        />
      );
    case "needs_review":
      return (
        <Outcome
          tone="info"
          role="status"
          icon="time"
          title={t("identityProofing.onScreen.outcome.review.title")}
          message={t("identityProofing.onScreen.outcome.review.message")}
          details={<PersonSteps steps={progress.steps} />}
          action={actions}
        />
      );
    case "cancelled":
      return (
        <Outcome
          tone="info"
          role="status"
          icon="invalid"
          title={t("identityProofing.onScreen.outcome.cancelled.title")}
          message={t("identityProofing.onScreen.outcome.cancelled.message")}
          action={actions}
        />
      );
    default:
      return (
        <Outcome
          tone="info"
          role="status"
          icon="time"
          title={t("identityProofing.onScreen.outcome.expired.title")}
          message={t("identityProofing.onScreen.outcome.expired.message")}
          action={actions}
        />
      );
  }
}

function Expired({
  onRestart,
}: Readonly<{ onRestart?: () => void }>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <div
      aria-live="polite"
      aria-atomic="true"
      className="flex flex-col items-center gap-4"
    >
      <QrPlaceholder
        label={t("identityProofing.onScreen.scan.expired")}
        expired
      />
      {onRestart && (
        <Button variant="secondary" icon="scan_qrcode" onClick={onRestart}>
          {t("identityProofing.onScreen.scan.restart")}
        </Button>
      )}
    </div>
  );
}

function Failed({
  message,
  actionLabel,
  onRestart,
}: Readonly<{
  message: string;
  actionLabel?: string;
  onRestart?: () => void;
}>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <div className="flex flex-col items-center gap-3 text-center">
      <p role="alert" className={ERROR}>
        {message}
      </p>
      {onRestart && (
        <Button variant="secondary" onClick={onRestart}>
          {actionLabel ?? t("identityProofing.onScreen.scan.restart")}
        </Button>
      )}
    </div>
  );
}

export function Countdown({
  seconds,
}: Readonly<{ seconds: number }>): React.JSX.Element {
  const { t } = useTranslation();
  return (
    <p className="text-ink-soft flex items-center gap-1.5 text-[13px]">
      <Icon name="time" />
      <span role="timer" aria-live="off">
        {t("identityProofing.onScreen.scan.expiresIn", {
          time: formatDuration(seconds),
        })}
      </span>
    </p>
  );
}

export function QrCode({
  value,
}: Readonly<{ value: string }>): React.JSX.Element {
  const [dataUrl, setDataUrl] = useState("");
  useEffect(() => {
    let cancelled = false;
    QRCode.toDataURL(value, { margin: 1, width: QR_SIZE })
      .then((url) => {
        if (!cancelled) setDataUrl(url);
      })
      .catch(() => {
        // The link button beside it still works without the picture.
        if (!cancelled) setDataUrl("");
      });
    return () => {
      cancelled = true;
    };
  }, [value]);

  if (dataUrl === "") return <QrPlaceholder />;
  return (
    <img
      src={dataUrl}
      alt=""
      width={QR_SIZE}
      height={QR_SIZE}
      className="rounded-yivi border-line-strong h-auto max-w-full border"
    />
  );
}

function QrPlaceholder({
  label,
  expired = false,
}: Readonly<{
  label?: string;
  expired?: boolean;
}>): React.JSX.Element {
  return (
    <div
      className="border-line-strong bg-surface rounded-yivi text-muted flex flex-col items-center justify-center gap-2 border px-4 text-center"
      style={{ width: QR_SIZE, maxWidth: "100%", aspectRatio: "1" }}
    >
      {expired ? (
        <Icon name="time" size={32} />
      ) : (
        <span
          aria-hidden="true"
          className="h-8 w-8 animate-spin rounded-full border-2 border-current border-t-transparent"
        />
      )}
      {label && <span className="text-[13px]">{label}</span>}
    </div>
  );
}
