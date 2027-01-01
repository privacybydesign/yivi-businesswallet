import { useTranslation } from "react-i18next";
import type { TFunction } from "i18next";
import type { ProofingSettings } from "../api/identity-proofing";
import {
  DOCUMENT_KINDS,
  FOLLOW_ORG,
  draftDocumentProvider,
  faceMatchRecommended,
  faceMatchValue,
  formatFaceMatch,
  ttlMinutes,
  wholeDays,
} from "../lib/identity-proofing";
import type { ProofingFlowDraft } from "../lib/identity-proofing";
import {
  NEEDS,
  matchesTemplate,
  faceReason,
  flowAddons,
  flowChecks,
  flowJourney,
  resolveFlow,
  wizardDraft,
} from "../lib/flow-wizard";
import { issuingCountryName } from "../lib/issuing-countries";
import type { StepProps } from "./flow-wizard-steps";
import type {
  Addon,
  JourneyStep,
  ResolvedFlow,
  WizardState,
} from "../lib/flow-wizard";

// How long the flow keeps personal data, in words.
export function keepFor(
  draft: ProofingFlowDraft,
  settings: ProofingSettings | undefined,
  t: TFunction,
): string {
  if (draft.retentionSeconds === FOLLOW_ORG) {
    const days = settings?.dataRetentionDays;
    return days === undefined
      ? t("identityProofingFlows.wizard.orgDefaultTime")
      : t("identityProofing.settings.days", { count: days });
  }
  const days = wholeDays(draft.retentionSeconds);
  return days === undefined
    ? t("identityProofingFlows.editor.privacy.retentionSeconds", {
        count: draft.retentionSeconds,
      })
    : t("identityProofing.settings.days", { count: days });
}

export interface JourneyView {
  n: number;
  actor: string;
  action: string;
  short: string;
  why: string;
  service?: {
    name: string;
    // What the service is, behind its ⓘ.
    info?: string;
    gets: string;
    returns: string;
    keeps?: string;
    // Set when the flow runs in both apps and only one passes this service.
    only?: string;
  };
  // What the business wallet does, when it differs per app.
  serverApps?: { idem: string; yivi: string };
  server: string;
}

function sentences(...parts: (string | false)[]): string {
  return parts.filter(Boolean).join(" ");
}

// Who reads or shares the document, and how.
function documentActor(
  step: Extract<JourneyStep, { kind: "document" }>,
  { t, resolved }: JourneyContext,
): { actor: string; action: string } {
  const key = "identityProofingFlows.wizard.journey" as const;
  const brp = resolved.personalData;
  if (!step.viaIdem) {
    return {
      actor: t(`${key}.actors.yivi`),
      action: t(brp ? `${key}.document.shareBrp` : `${key}.document.share`),
    };
  }
  if (!step.yivi) {
    return {
      actor: t(`${key}.actors.idem`),
      action: t(`${key}.document.read`),
    };
  }
  return {
    actor: t(`${key}.actors.idemOrYivi`),
    action: t(
      brp ? `${key}.document.readOrShareBrp` : `${key}.document.readOrShare`,
    ),
  };
}

function documentView(
  step: Extract<JourneyStep, { kind: "document" }>,
  ctx: JourneyContext,
): Omit<JourneyView, "n"> {
  const { t, resolved, draft, sealed } = ctx;
  const key = "identityProofingFlows.wizard.journey" as const;
  const brp = resolved.personalData;
  const { actor, action } = documentActor(step, ctx);
  const both = step.viaIdem && step.yivi;
  const idemChecks =
    resolved.chip &&
    t(
      draft.chipAuthentication
        ? `${key}.document.checksChipCopy`
        : `${key}.document.checksChip`,
    );
  const yiviChecks = sentences(
    t(
      ctx.level === "substantial"
        ? `${key}.document.yiviChecksSubstantial`
        : `${key}.document.yiviChecks`,
    ),
    brp && ctx.level === "substantial" && t(`${key}.document.yiviChecksBrp`),
  );
  let checks: string | false = false;
  if (!both) checks = step.viaIdem ? idemChecks : yiviChecks;
  return {
    actor,
    action,
    short: t(
      step.viaIdem ? `${key}.document.shortRead` : `${key}.document.shortShare`,
    ),
    why: resolved.chip
      ? t(
          `identityProofingFlows.wizard.how.docFork.reasons.${resolved.methodOrigin}`,
        )
      : t(`${key}.document.yiviInstead`),
    service: step.yivi
      ? {
          name: t(`${key}.document.service`),
          info: t(`${key}.document.serviceInfo`),
          gets: t(`${key}.document.gets`),
          returns: t(`${key}.document.returns`),
          only: both ? t(`${key}.onlyYivi`) : undefined,
        }
      : undefined,
    serverApps: both ? { idem: idemChecks || "", yivi: yiviChecks } : undefined,
    server: sentences(
      checks,
      resolved.needs.has("age") && t(`${key}.document.dropsBirthDate`),
      sealed,
    ),
  };
}

interface JourneyContext {
  t: TFunction;
  resolved: ResolvedFlow;
  draft: ProofingFlowDraft;
  level: string;
  keep: string;
  sealed: string;
}

function photoWhy(resolved: ResolvedFlow, t: TFunction): string {
  const key = "identityProofingFlows.wizard.journey.photo" as const;
  if (resolved.photoForced || resolved.methodOrigin === "photos") {
    return t(`${key}.asked`);
  }
  if (resolved.methodOrigin === "example") {
    return t("identityProofingFlows.wizard.how.docFork.reasons.example");
  }
  return t(`${key}.chosen`);
}

function photoView(ctx: JourneyContext): Omit<JourneyView, "n"> {
  const { t, resolved, draft, sealed } = ctx;
  const key = "identityProofingFlows.wizard.journey" as const;
  return {
    actor: t(`${key}.actors.browser`),
    action: t(`${key}.photo.action`),
    short: t(`${key}.photo.short`),
    why: photoWhy(resolved, t),
    service: {
      name: t(
        `${key}.photo.services.${draftDocumentProvider(draft, resolved.documentProviders)}`,
      ),
      info: t(`${key}.photo.serviceInfo`),
      gets: t(`${key}.photo.gets`),
      returns: sentences(t(`${key}.photo.returns`), photoShowsText(draft, t)),
    },
    server: sentences(
      t(`${key}.photo.checks`),
      resolved.needs.has("docImages") && t(`${key}.photo.keepsPhotos`),
      sealed,
    ),
  };
}

function faceView(
  step: Extract<JourneyStep, { kind: "face" }>,
  ctx: JourneyContext,
): Omit<JourneyView, "n"> {
  const { t, resolved, draft, sealed } = ctx;
  const key = "identityProofingFlows.wizard.journey" as const;
  const browser = t(`${key}.actors.browser`);
  // At Substantial the Yivi app skips this step: its issuer checked the face.
  const skippedInYivi = step.inApp && resolved.yivi;
  let gets = `${key}.face.getsBrowser` as const;
  if (step.inApp) {
    gets = resolved.reference
      ? (`${key}.face.getsReference` as typeof gets)
      : (`${key}.face.getsChip` as typeof gets);
  }
  return {
    actor: step.inApp ? t(`${key}.actors.idem`) : browser,
    action: t(`${key}.face.action`),
    short: t(`${key}.face.short`),
    why: sentences(
      t(`${key}.face.reasons.${faceReason(resolved, ctx.level)}`),
      skippedInYivi && t(`${key}.face.skippedInYivi`),
    ),
    service: {
      name: t(
        step.inApp ? `${key}.face.serviceApp` : `${key}.face.serviceBrowser`,
      ),
      info: t(
        step.inApp
          ? `${key}.face.serviceAppInfo`
          : `${key}.face.serviceBrowserInfo`,
      ),
      gets: t(gets),
      returns: t(`${key}.face.returns`),
      keeps: step.inApp ? t(`${key}.face.keepsApp`) : undefined,
      only: skippedInYivi ? t(`${key}.onlyIdem`) : undefined,
    },
    server: sentences(
      t(`${key}.face.keepsScores`),
      t(
        draft.keepFacePhotos
          ? `${key}.face.keepsPhotos`
          : `${key}.face.dropsPhotos`,
      ),
      sealed,
    ),
  };
}

function stepView(
  step: JourneyStep,
  ctx: JourneyContext,
): Omit<JourneyView, "n"> {
  const { t, keep } = ctx;
  const key = "identityProofingFlows.wizard.journey" as const;
  const browser = t(`${key}.actors.browser`);
  switch (step.kind) {
    case "document":
      return documentView(step, ctx);
    case "photo":
      return photoView(ctx);
    case "face":
      return faceView(step, ctx);
    case "address":
      if (step.yiviOnly) {
        return {
          actor: t(`${key}.actors.yivi`),
          action: t(`${key}.address.actionYivi`),
          short: t(`${key}.address.shortYivi`),
          why: t(`${key}.address.why`),
          server: t(`${key}.address.server`, { keep }),
        };
      }
      return {
        actor: browser,
        action: t(`${key}.address.${step.yivi ? "actionBoth" : "action"}`),
        short: t(`${key}.address.${step.yivi ? "shortBoth" : "short"}`),
        why: t(`${key}.address.why`),
        service: {
          name: t(`${key}.address.service`),
          info: t(`${key}.address.serviceInfo`),
          gets: t(`${key}.address.gets`),
          returns: t(`${key}.address.returns`),
        },
        server: t(`${key}.address.server`, { keep }),
      };
    case "upload": {
      // A VOG has no seal: validatie.nl, not the issuer's certificate
      // service, says whether it is genuine.
      const checker =
        step.document === "vog"
          ? (`${key}.upload.vog` as const)
          : (`${key}.upload` as const);
      return {
        actor: browser,
        action: t(`${key}.upload.${step.document}.action`),
        short: t(`${key}.upload.${step.document}.short`),
        why: t(`${key}.upload.${step.document}.why`),
        service: {
          name: t(`${checker}.service`),
          gets: t(`${checker}.gets`),
          returns: t(`${checker}.returns`),
        },
        server: t(`${checker}.server`, { keep }),
      };
    }
  }
}

export function journeyViews(
  state: WizardState,
  resolved: ResolvedFlow,
  draft: ProofingFlowDraft,
  keep: string,
  t: TFunction,
): JourneyView[] {
  const ctx: JourneyContext = {
    t,
    resolved,
    draft,
    level: state.choices.level,
    keep,
    sealed: t("identityProofingFlows.wizard.journey.sealed", { keep }),
  };
  return flowJourney(resolved).map((step, index) => ({
    n: index + 1,
    ...stepView(step, ctx),
  }));
}

export function useJourney(
  state: WizardState,
  resolved: ResolvedFlow,
  draft: ProofingFlowDraft,
  keep: string,
): JourneyView[] {
  const { t } = useTranslation();
  return journeyViews(state, resolved, draft, keep, t);
}

// The QR code's and link's lifetime, in a sentence.
export function lifetimeText(
  draft: ProofingFlowDraft,
  settings: ProofingSettings | undefined,
  t: TFunction,
): string {
  const key = "identityProofingFlows.wizard.review.sending" as const;
  const minutes = (seconds: number): string =>
    t("identityProofingFlows.editor.steps.minutes", {
      count: ttlMinutes(seconds),
    });
  if (draft.sessionTtlSeconds !== FOLLOW_ORG) {
    return t(`${key}.qr`, { time: minutes(draft.sessionTtlSeconds) });
  }
  const org = settings?.sessionTtlSeconds;
  return org === undefined
    ? t(`${key}.qr`, { time: t("identityProofingFlows.wizard.orgDefaultTime") })
    : t(`${key}.qrDefault`, { time: minutes(org) });
}

// Whether the face and the BSN can be seen on the flow's document photos.
export function photoShowsText(draft: ProofingFlowDraft, t: TFunction): string {
  const key = "identityProofingFlows.wizard.photoShows" as const;
  if (draft.blackOutPortrait) {
    return t(draft.blackOutBsn ? `${key}.nothing` : `${key}.bsn`);
  }
  return t(draft.blackOutBsn ? `${key}.face` : `${key}.both`);
}

// What the flow keeps and hides, a line each.
export function privacyLines(
  resolved: ResolvedFlow,
  draft: ProofingFlowDraft,
  keep: string,
  t: TFunction,
): string[] {
  const key = "identityProofingFlows.wizard.review.privacy" as const;
  const lines: (string | false)[] = [
    t(`${key}.retention`, { keep }),
    resolved.needs.has("bsn") && t(`${key}.bsn.${draft.bsnPolicy}`),
    resolved.photo && photoShowsText(draft, t),
    resolved.face &&
      t(draft.keepFacePhotos ? `${key}.keepFace` : `${key}.dropFace`),
  ];
  return lines.filter((line): line is string => line !== false);
}

// The apps the flow runs in, in words.
export function appsText(resolved: ResolvedFlow, t: TFunction): string {
  const key = "identityProofingFlows.wizard.apps" as const;
  if (resolved.browserOnly) return t(`${key}.browser`);
  const apps: (string | false)[] = [
    resolved.yivi && t(`${key}.yivi`),
    resolved.idem && t(`${key}.idem`),
  ];
  return apps
    .filter((app): app is string => app !== false)
    .join(t(`${key}.or`));
}

// Why only the Idem app runs the flow.
function idemOnlyText(
  state: WizardState,
  resolved: ResolvedFlow,
  t: TFunction,
): string {
  const key = "identityProofingFlows.wizard.how.worksIn" as const;
  if (resolved.yiviBlock === "reference") return t(`${key}.idemReference`);
  if (resolved.yiviBlock === "age") return t(`${key}.idemAge`);
  return t(
    matchesTemplate(state, "yivi") ? `${key}.idemOffExample` : `${key}.idemOff`,
  );
}

// Which apps the person needs, said as the effect, with how to widen it.
export function worksInText(
  state: WizardState,
  resolved: ResolvedFlow,
  t: TFunction,
): string {
  const key = "identityProofingFlows.wizard.how.worksIn" as const;
  if (resolved.methodOpen) return t(`${key}.methodOpen`);
  if (resolved.faceWhereOpen) return t(`${key}.faceWhereOpen`);
  if (resolved.browserOnly) return t(`${key}.browser`);
  if (resolved.appsOpen) return t(`${key}.appsOpen`);
  if (resolved.yivi && resolved.idem) return t(`${key}.both`);
  if (resolved.idem) return idemOnlyText(state, resolved, t);
  if (resolved.idemBlock === null) {
    return t(
      matchesTemplate(state, "idem")
        ? `${key}.yiviOffExample`
        : `${key}.yiviOff`,
    );
  }
  return t(
    resolved.idemBlock === "personalData"
      ? `${key}.yiviPersonalData`
      : `${key}.yiviOnly`,
  );
}

// The face match threshold in words: looser, standard or stricter than the
// recommended value.
export function thresholdWords(
  draft: ProofingFlowDraft,
  language: string,
  t: TFunction,
): string {
  const key = "identityProofingFlows.wizard.review.threshold" as const;
  const value = faceMatchValue(draft);
  const recommended = faceMatchRecommended(draft);
  let word: "looser" | "standard" | "stricter" = "standard";
  if (value < recommended) word = "looser";
  else if (value > recommended) word = "stricter";
  return t(`${key}.${word}`, { value: formatFaceMatch(value, language) });
}

// A title as it reads inside a sentence: its first letter lowered, unless it
// opens with an abbreviation ("BSN"), which keeps its capitals.
export function lowerFirst(text: string): string {
  const second = text.charAt(1);
  const abbreviation =
    second !== "" &&
    second === second.toUpperCase() &&
    second !== second.toLowerCase();
  return abbreviation ? text : text.charAt(0).toLowerCase() + text.slice(1);
}

function joined(items: readonly string[], t: TFunction): string {
  const key = "identityProofingFlows.wizard.review.story" as const;
  if (items.length < 2) return items.join("");
  const and = t(`${key}.and`);
  return items.slice(0, -1).join(", ") + and + (items.at(-1) ?? "");
}

// What the flow does in a few sentences: what the person does, which apps,
// what you receive, who decides, how long it is kept.
export function storyText(
  resolved: ResolvedFlow,
  draft: ProofingFlowDraft,
  journey: readonly JourneyView[],
  keep: string,
  t: TFunction,
): string {
  const key = "identityProofingFlows.wizard.review.story" as const;
  const steps = journey.map((step) => lowerFirst(step.action));
  let apps: "both" | "browser" | "idem" | "yivi" = "both";
  if (resolved.browserOnly) apps = "browser";
  else if (!resolved.yivi) apps = "idem";
  else if (!resolved.idem) apps = "yivi";
  const items = NEEDS.filter((need) => resolved.needs.has(need)).map((need) =>
    lowerFirst(t(`identityProofingFlows.wizard.needs.items.${need}.title`)),
  );
  return [
    steps.length > 0
      ? t(`${key}.person`, { steps: steps.join(t(`${key}.stepJoin`)) })
      : t(`${key}.nothing`),
    t(`${key}.apps.${apps}`),
    items.length > 0
      ? t(`${key}.receive`, { items: joined(items, t) })
      : t(`${key}.receiveOnly`),
    t(draft.alwaysReview ? `${key}.decidesColleague` : `${key}.decidesAuto`),
    t(`${key}.erased`, { keep }),
  ].join(" ");
}

// The flow's heading: what it checks, built from the needs.
export function headingText(
  resolved: ResolvedFlow,
  editing: boolean,
  t: TFunction,
): string {
  const key = "identityProofingFlows.wizard.review" as const;
  const checks = flowChecks(resolved).map((check) =>
    t(`${key}.checks.${check}`),
  );
  return t(editing ? `${key}.headingEdit` : `${key}.headingNew`, {
    checks: checks.length > 0 ? joined(checks, t) : t(`${key}.checks.nothing`),
  });
}

// Where the flow's documents may come from, in words.
export function countriesText(
  draft: ProofingFlowDraft,
  language: string,
  t: TFunction,
): string {
  if (draft.countryScope === "any") {
    return t("identityProofingFlows.editor.documents.any");
  }
  if (draft.issuingCountries.length === 0) {
    return t("identityProofingFlows.wizard.documents.noCountry");
  }
  return draft.issuingCountries
    .map((code) => issuingCountryName(code, language, t))
    .join(", ");
}

// A flow as the facts the edit overview compares, each in words.
export interface FlowFacts {
  name: string;
  receive: string[];
  level: string;
  steps: string[];
  apps: string;
  addons: string[];
  documents: string[];
  countries: string;
  privacy: string[];
  lifetime: string;
  threshold: string | null;
  reasons: string;
}

// stored is the flow as stored, for its own threshold: the wizard drops one
// ID Scan does not offer.
export function flowFacts(
  state: WizardState,
  settings: ProofingSettings | undefined,
  t: TFunction,
  language: string,
  stored?: ProofingFlowDraft,
): FlowFacts {
  const resolved = resolveFlow(state);
  const draft = wizardDraft(state, resolved);
  const keep = keepFor(draft, settings, t);
  const level = state.choices.level === "" ? "none" : state.choices.level;
  return {
    name: draft.name.trim(),
    receive: NEEDS.filter((need) => resolved.needs.has(need)).map((need) =>
      t(`identityProofingFlows.wizard.needs.items.${need}.title`),
    ),
    level: t(`identityProofingFlows.wizard.level.names.${level}`),
    steps: journeyViews(state, resolved, draft, keep, t).map(
      (step) => step.short,
    ),
    apps: appsText(resolved, t),
    addons: flowAddons(state, resolved)
      .filter((addon) => addon.on)
      .map((addon) =>
        t(`identityProofingFlows.wizard.how.addons.${addon.addon}.title`),
      ),
    documents: [
      ...DOCUMENT_KINDS.filter((kind) => draft.documentKinds.has(kind)).map(
        (kind) => t(`identityProofingFlows.editor.documents.${kind}`),
      ),
      ...(resolved.personalData
        ? [t("identityProofingFlows.wizard.documents.personalData")]
        : []),
    ],
    countries: countriesText(draft, language, t),
    privacy: privacyLines(resolved, draft, keep, t),
    lifetime: lifetimeText(draft, settings, t),
    threshold: resolved.face
      ? t("identityProofingFlows.wizard.review.strength.faceMatch", {
          threshold: thresholdWords(
            stored
              ? { ...draft, faceMatchThreshold: stored.faceMatchThreshold }
              : draft,
            language,
            t,
          ),
        })
      : null,
    reasons: JSON.stringify(draft.attributeReasons),
  };
}

function listChanges(
  before: readonly string[],
  after: readonly string[],
  added: (item: string) => string,
  removed: (item: string) => string,
): string[] {
  return [
    ...after.filter((item) => !before.includes(item)).map(added),
    ...before.filter((item) => !after.includes(item)).map(removed),
  ];
}

// What saving would change, a sentence each.
export function flowChanges(
  before: FlowFacts,
  after: FlowFacts,
  t: TFunction,
): string[] {
  const key = "identityProofingFlows.wizard.edit.changes" as const;
  const changed = (from: string, to: string): boolean => from !== to;
  return [
    ...(changed(before.name, after.name)
      ? [t(`${key}.name`, { from: before.name, to: after.name })]
      : []),
    ...listChanges(
      before.receive,
      after.receive,
      (item) => t(`${key}.receiveAdded`, { item }),
      (item) => t(`${key}.receiveRemoved`, { item }),
    ),
    ...(changed(before.level, after.level)
      ? [t(`${key}.level`, { from: before.level, to: after.level })]
      : []),
    ...listChanges(
      before.steps,
      after.steps,
      (step) => t(`${key}.stepAdded`, { step }),
      (step) => t(`${key}.stepRemoved`, { step }),
    ),
    ...(changed(before.apps, after.apps)
      ? [t(`${key}.apps`, { from: before.apps, to: after.apps })]
      : []),
    ...listChanges(
      before.addons,
      after.addons,
      (addon) => t(`${key}.addonOn`, { addon }),
      (addon) => t(`${key}.addonOff`, { addon }),
    ),
    ...listChanges(
      before.documents,
      after.documents,
      (document) => t(`${key}.docAdded`, { document }),
      (document) => t(`${key}.docRemoved`, { document }),
    ),
    ...(changed(before.countries, after.countries)
      ? [t(`${key}.countries`, { from: before.countries, to: after.countries })]
      : []),
    ...after.privacy
      .filter((line) => !before.privacy.includes(line))
      .map((text) => t(`${key}.now`, { text })),
    ...(changed(before.lifetime, after.lifetime) ? [after.lifetime] : []),
    ...(after.threshold !== null &&
    changed(before.threshold ?? "", after.threshold)
      ? [after.threshold]
      : []),
    ...(changed(before.reasons, after.reasons) ? [t(`${key}.reasons`)] : []),
  ];
}

export interface ExtraCheck {
  id: Addon;
  on: boolean;
  title: string;
  hint: string;
  cost?: string;
  toggle: () => void;
}

// The extra checks that fit the choices; the colleague reviews sit under
// Who decides.
export function useExtraChecks({
  state,
  resolved,
  setChoices,
}: Readonly<StepProps>): ExtraCheck[] {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.how.addons" as const;
  const { choices } = state;
  const toggles: Partial<Record<Addon, () => void>> = {
    chipAuth: () => setChoices({ chipAuth: !choices.chipAuth }),
  };
  return flowAddons(state, resolved).flatMap(({ addon, on }): ExtraCheck[] => {
    const toggle = toggles[addon];
    if (toggle === undefined) return [];
    const id = addon as "chipAuth";
    return [
      {
        id: addon,
        on,
        title: t(`${key}.${id}.title`),
        hint: t(`${key}.${id}.hint`),
        cost: t(`${key}.${id}.cost`),
        toggle,
      },
    ];
  });
}
