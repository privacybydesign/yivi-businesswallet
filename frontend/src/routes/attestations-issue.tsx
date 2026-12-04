import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router";
import { useTranslation } from "react-i18next";
import type { TFunction } from "i18next";
import QRCode from "qrcode";
import * as React from "react";
import type {
  AttestationTemplate,
  IssueAttestationInput,
  IssueResult,
  SubjectSourceValue,
} from "../api/attestations";
import { resolveSubjectSource } from "../api/attestations";
import {
  useAttestationRulebooksQuery,
  useIssueAttestationMutation,
  useIssuedAttestationQuery,
  useRulebookRecipientQuery,
} from "../api/attestations.queries";
import { useQerdsContactsQuery } from "../api/qerds.queries";
import { useOrganizationMembersQuery } from "../api/organization.queries";
import { fullName } from "../lib/name";
import { Button, Icon, Modal, Outcome, Select } from "../ui";
import { apiErrorCode, control } from "../lib/attestation-form";
import { claimSummary } from "../lib/rulebook-claims";
import type { FormGroup } from "../lib/rulebook-form";
import {
  applyClaims,
  buildClaims,
  withLockedClaims,
  emptyGroup,
  formErrors,
} from "../lib/rulebook-form";
import { Field } from "./attestations-fields";
import { RulebookForm } from "./attestations-rulebook-form";

const QR_SIZE = 220;
const MEMBER_PAGE_SIZE = 200;
const EMAIL_ATTRIBUTE_KEY = "email";
const CLAIMED_STATUS = "claimed";
const RECIPIENT_MEMBER = "member";
const RECIPIENT_EXTERNAL = "external";
const RECIPIENT_ORGANIZATION = "organization";
const SUBJECT_ORGANIZATION = "organization";
// Natural-person delivery methods: e-mail a claim link, or show the QR directly.
const DELIVERY_EMAIL = "email";
const DELIVERY_QR = "qr";
// Backend delivery channel recorded on the ledger row (Issued.delivery).
const DELIVERY_CHANNEL_EMAIL = "email";
// Plausible address check only; the backend is the authority.
const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

type RecipientKind = typeof RECIPIENT_MEMBER | typeof RECIPIENT_EXTERNAL;
type DeliveryMethod = typeof DELIVERY_EMAIL | typeof DELIVERY_QR;

// The wizard phases, in order. "review" is a summary before submitting; "offer"
// is the post-submit QR + claim-polling screen.
type Phase = "template" | "recipient" | "attributes" | "review" | "offer";

const STEP_ORDER = ["template", "recipient", "attributes"] as const;
type Step = (typeof STEP_ORDER)[number];

const STEP_LABEL_KEYS = {
  template: "attestations.wizard.steps.template",
  recipient: "attestations.wizard.steps.recipient",
  attributes: "attestations.wizard.steps.attributes",
} as const;

function isStep(phase: Phase): phase is Step {
  return (
    phase === "template" || phase === "recipient" || phase === "attributes"
  );
}

function defaultsFor(template: AttestationTemplate): Record<string, string> {
  const values: Record<string, string> = {};
  for (const attribute of template.attributes) {
    values[attribute.key] = template.defaultAttributes?.[attribute.key] ?? "";
  }
  return values;
}

// applySubjectSources pre-fills the template's source-bound attributes from the
// selected recipient. It fills only empty fields, so it never overwrites a value
// the issuer already typed (editable pre-fill).
function applySubjectSources(
  current: Record<string, string>,
  template: AttestationTemplate,
  subject: SubjectSourceValue,
): Record<string, string> {
  const sources = template.attributeSources;
  if (!sources) {
    return current;
  }
  const next = { ...current };
  for (const attribute of template.attributes) {
    const token = sources[attribute.key];
    if (!token || (next[attribute.key] ?? "") !== "") {
      continue;
    }
    const value = resolveSubjectSource(token, subject);
    if (value !== "") {
      next[attribute.key] = value;
    }
  }
  return next;
}

function inlineError(error: Error, t: TFunction): string {
  const code = apiErrorCode(error);
  if (code === "unknown_attribute") {
    return t("attestations.wizard.unknownAttribute");
  }
  if (code === "missing_attribute") {
    return t("attestations.wizard.missingAttribute");
  }
  if (code === "invalid_claims") {
    return t("attestations.wizard.invalidClaims", { message: error.message });
  }
  if (code === "status_list_required") {
    return t("attestations.wizard.statusListRequired");
  }
  if (code === "rulebook_status_list_required") {
    return t("attestations.wizard.rulebookStatusListRequired");
  }
  if (code === "mandate_required") {
    return t("attestations.wizard.mandateRequired");
  }
  return error.message;
}

// The WE BUILD shared identifier object (rb-ownership's EntityIdentifier): an
// organization credential needs at least one of these.
const IDENTIFIER_CLAIM = "identifier";
const IDENTIFIER_FIELDS = ["euid", "lei", "tax", "other"] as const;
type IdentifierField = (typeof IDENTIFIER_FIELDS)[number];
const EMPTY_IDENTIFIER: Record<IdentifierField, string> = {
  euid: "",
  lei: "",
  tax: "",
  other: "",
};

// The dotted paths of the plain values in nested claims; arrays are left out.
function scalarPaths(
  claims: Record<string, unknown>,
  prefix = "",
): Set<string> {
  const out = new Set<string>();
  for (const [key, value] of Object.entries(claims)) {
    const path = prefix === "" ? key : `${prefix}.${key}`;
    if (typeof value === "string") {
      out.add(path);
    } else if (
      typeof value === "object" &&
      value !== null &&
      !Array.isArray(value)
    ) {
      scalarPaths(value as Record<string, unknown>, path).forEach((p) =>
        out.add(p),
      );
    }
  }
  return out;
}

interface Props {
  slug: string;
  templates: AttestationTemplate[];
  // Template to preselect (e.g. from a template card's "Issue" action).
  initialTemplate?: AttestationTemplate;
  onClose: () => void;
}

export function AttestationIssueWizard({
  slug,
  templates,
  initialTemplate,
  onClose,
}: Readonly<Props>): React.JSX.Element {
  const { t } = useTranslation();
  const issue = useIssueAttestationMutation(slug);

  const members = useOrganizationMembersQuery(
    slug,
    { status: "active", limit: MEMBER_PAGE_SIZE },
    true,
  );
  const contacts = useQerdsContactsQuery(slug);

  const [phase, setPhase] = useState<Phase>(
    initialTemplate ? "recipient" : "template",
  );
  const [templateId, setTemplateId] = useState(initialTemplate?.id ?? "");
  const [recipientKind, setRecipientKind] =
    useState<RecipientKind>(RECIPIENT_MEMBER);
  // Default to showing the QR for a member (often issued in person) and e-mailing
  // an external recipient (not present); either can be overridden below.
  const [deliveryMethod, setDeliveryMethod] =
    useState<DeliveryMethod>(DELIVERY_QR);
  const [memberUserId, setMemberUserId] = useState("");
  const [externalEmail, setExternalEmail] = useState("");
  const [contactAddress, setContactAddress] = useState("");
  // WE BUILD shared identifier object of an organization-subject credential.
  const [identifier, setIdentifier] =
    useState<Record<IdentifierField, string>>(EMPTY_IDENTIFIER);
  const [values, setValues] = useState<Record<string, string>>(
    initialTemplate ? defaultsFor(initialTemplate) : {},
  );
  const [result, setResult] = useState<IssueResult | null>(null);
  const [qrDataUrl, setQrDataUrl] = useState("");
  const [attempted, setAttempted] = useState(false);
  // Claims of a rulebook template; null until the attributes step starts it.
  const [claimsForm, setClaimsForm] = useState<FormGroup | null>(null);

  const template = useMemo(
    () => templates.find((tpl) => tpl.id === templateId),
    [templates, templateId],
  );
  const rulebookId = template?.rulebook;
  const rulebooks = useAttestationRulebooksQuery(
    slug,
    rulebookId !== undefined,
  );
  const rulebook = rulebooks.data?.find((entry) => entry.id === rulebookId);
  const rulebookFields = rulebook?.form ?? [];
  const issuerClaims = rulebook?.issuerClaims ?? {};
  const recipientData = useRulebookRecipientQuery(
    slug,
    template?.subjectType === SUBJECT_ORGANIZATION ? rulebookId : undefined,
    contactAddress,
  ).data;
  // Until the person issuing edits, the form starts from the recipient's known data.
  const claimsGroup =
    claimsForm ??
    applyClaims(
      rulebookFields,
      emptyGroup(rulebookFields),
      recipientData?.claims ?? {},
    );
  const registerPaths = recipientData?.confirmed
    ? scalarPaths(recipientData.claims)
    : new Set<string>();
  const claimErrors = formErrors(rulebookFields, claimsGroup, issuerClaims);
  const claimsValid =
    rulebook !== undefined && Object.keys(claimErrors).length === 0;
  const claims = buildClaims(rulebookFields, claimsGroup, issuerClaims);

  const claimLabels: Record<string, string> = t(
    "attestations.rulebookForm.claims",
    { returnObjects: true },
  );
  // A rulebook template reviews the claims its form shows, not the hidden ones.
  const reviewRows =
    rulebookId !== undefined
      ? rulebookFields.map((field) => ({
          key: field.key,
          label: claimLabels[field.key] ?? field.label,
        }))
      : (template?.attributes ?? []).map((attribute) => ({
          key: attribute.key,
          label: attribute.label || attribute.key,
        }));

  function reviewValue(key: string): string {
    if (rulebookId === undefined) {
      return values[key] || "—";
    }
    return claimSummary(withLockedClaims(claims, issuerClaims)[key]);
  }

  const memberEntries = (members.data?.entries ?? []).filter(
    (entry) => entry.userId !== null,
  );
  const selectedMember = memberEntries.find(
    (entry) => entry.userId === memberUserId,
  );

  // Organization recipients get a "sent" confirmation instead of a QR (see
  // below): the offer is delivered over QERDS and now waits for an admin at the
  // receiving organization to accept it from their Wallet tab, so there is
  // nothing for the issuer to wait on here.
  const offerToOrganization = result?.recipientKind === RECIPIENT_ORGANIZATION;

  // Poll the issued attestation until the recipient claims it. Only the
  // natural-person paths reach "claimed" here (a QR scan or e-mailed link that
  // auto-redeems); an organization offer is not polled — its acceptance is a
  // deliberate step in the receiving org's wallet, not something to spin on.
  const issued = useIssuedAttestationQuery(
    slug,
    result?.id ?? "",
    result !== null && !offerToOrganization,
  );
  const claimed = issued.data?.status === CLAIMED_STATUS;

  // Render the offer link as a QR once issued (natural-person recipients only;
  // the organization path shows a success outcome instead of a scannable code).
  useEffect(() => {
    if (!result || result.recipientKind === RECIPIENT_ORGANIZATION) {
      return;
    }
    let cancelled = false;
    void QRCode.toDataURL(result.offerUri, { margin: 1, width: QR_SIZE })
      .then((url) => {
        if (!cancelled) {
          setQrDataUrl(url);
        }
      })
      .catch(() => {
        // The open-wallet button still works even if QR rendering fails.
      });
    return () => {
      cancelled = true;
    };
  }, [result]);

  function chooseTemplate(id: string): void {
    setTemplateId(id);
    const picked = templates.find((tpl) => tpl.id === id);
    setValues(picked ? defaultsFor(picked) : {});
    setClaimsForm(null);
  }

  function selectMember(userId: string): void {
    setMemberUserId(userId);
    const entry = memberEntries.find((m) => m.userId === userId);
    if (entry && template) {
      setValues((current) => {
        let next = { ...current };
        // Legacy convenience for templates without an explicit binding: fill an
        // empty "email" attribute from the member.
        if (EMAIL_ATTRIBUTE_KEY in next && next[EMAIL_ATTRIBUTE_KEY] === "") {
          next[EMAIL_ATTRIBUTE_KEY] = entry.email;
        }
        next = applySubjectSources(next, template, {
          kind: "natural_person",
          member: entry,
        });
        return next;
      });
    }
  }

  function selectContact(address: string): void {
    setContactAddress(address);
    // Rebuilt from the new recipient: the prefill only fills empty fields.
    setClaimsForm(null);
    const contact = (contacts.data ?? []).find((c) => c.address === address);
    setIdentifier({ ...EMPTY_IDENTIFIER, euid: contact?.euid ?? "" });
    if (contact && template) {
      setValues((current) =>
        applySubjectSources(current, template, {
          kind: "organization",
          org: {
            name: contact.name,
            legalName: contact.legalName,
            kvkNumber: contact.kvkNumber,
            euid: contact.euid,
            address: contact.address,
          },
        }),
      );
    }
  }

  // Organization-subject templates are delivered over QERDS to a contact in the
  // address book; natural-person templates go to a member or external e-mail.
  const isOrganization = template?.subjectType === SUBJECT_ORGANIZATION;
  // Rulebook claims carry their own identifiers; organization-defined ones get
  // the shared identifier object.
  const needsIdentifier = isOrganization && rulebookId === undefined;
  const identifierMissing = IDENTIFIER_FIELDS.every(
    (field) => identifier[field].trim() === "",
  );

  const recipientRef = isOrganization
    ? contactAddress
    : recipientKind === RECIPIENT_MEMBER
      ? (selectedMember?.email ?? "")
      : externalEmail.trim();

  const recipientValid = isOrganization
    ? contactAddress !== ""
    : recipientKind === RECIPIENT_MEMBER
      ? memberUserId !== ""
      : EMAIL_PATTERN.test(externalEmail.trim());

  function submit(): void {
    if (!template || issue.isPending) {
      return;
    }
    let attributes: Record<string, unknown> = {};
    if (rulebookId !== undefined) {
      if (!claimsValid) {
        return;
      }
      attributes = claims;
    } else {
      for (const attribute of template.attributes) {
        attributes[attribute.key] = values[attribute.key] ?? "";
      }
      if (needsIdentifier) {
        attributes[IDENTIFIER_CLAIM] = Object.fromEntries(
          IDENTIFIER_FIELDS.filter(
            (field) => identifier[field].trim() !== "",
          ).map((field) => [field, identifier[field].trim()]),
        );
      }
    }
    const recipient: IssueAttestationInput["recipient"] = isOrganization
      ? { kind: RECIPIENT_ORGANIZATION, ref: recipientRef }
      : recipientKind === RECIPIENT_MEMBER
        ? { kind: RECIPIENT_MEMBER, userId: memberUserId, ref: recipientRef }
        : { kind: RECIPIENT_EXTERNAL, ref: recipientRef };
    const input: IssueAttestationInput = {
      templateId: template.id,
      recipient,
      attributes,
      // Delivery method applies to natural persons only; organizations go over QERDS.
      ...(isOrganization ? {} : { deliveryMethod }),
    };
    issue.mutate(input, {
      onSuccess: (data) => {
        setResult(data);
        setPhase("offer");
      },
    });
  }

  const stepPhase: Step = isStep(phase) ? phase : "attributes";
  const currentStepIndex = STEP_ORDER.indexOf(stepPhase);

  const title =
    phase === "offer"
      ? t("attestations.wizard.offerTitle")
      : t("attestations.wizard.title");

  return (
    <Modal
      title={title}
      closeLabel={t("common.cancel")}
      onClose={onClose}
      wide
      footer={phase === "offer" ? undefined : renderFooter()}
    >
      {phase !== "offer" && (
        <ol className="mb-5 flex items-center gap-2">
          {STEP_ORDER.map((step, index) => {
            const done = index < currentStepIndex;
            const active = index === currentStepIndex;
            return (
              <li key={step} className="flex flex-1 items-center gap-2">
                <span
                  className={[
                    "flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-[12px] font-semibold",
                    active
                      ? "bg-primary text-primary-fg"
                      : done
                        ? "bg-success-bg text-success"
                        : "bg-surface-3 text-ink-soft",
                  ].join(" ")}
                >
                  {done ? <Icon name="valid" size={13} /> : index + 1}
                </span>
                <span
                  className={[
                    "text-[12.5px] font-semibold",
                    active ? "text-ink" : "text-ink-soft",
                  ].join(" ")}
                >
                  {t(STEP_LABEL_KEYS[step])}
                </span>
              </li>
            );
          })}
        </ol>
      )}

      {phase === "template" && (
        <div className="flex flex-col gap-2">
          {templates.length === 0 ? (
            <p className="text-ink-soft text-[13.5px]">
              {t("attestations.wizard.noTemplates")}
            </p>
          ) : (
            templates.map((tpl) => (
              <button
                key={tpl.id}
                type="button"
                onClick={() => chooseTemplate(tpl.id)}
                className={[
                  "rounded-yivi flex flex-col items-start gap-0.5 border p-3 text-left transition-colors",
                  tpl.id === templateId
                    ? "border-primary bg-highlight"
                    : "border-line hover:bg-surface-3",
                ].join(" ")}
              >
                <span className="text-ink font-semibold">{tpl.name}</span>
                <span className="text-ink-soft font-mono text-[12px]">
                  {tpl.vct}
                </span>
              </button>
            ))
          )}
        </div>
      )}

      {phase === "recipient" && isOrganization && (
        <div className="flex flex-col gap-4">
          {contacts.isPending ? (
            <p className="text-ink-soft text-[13.5px]">{t("common.loading")}</p>
          ) : (contacts.data?.length ?? 0) === 0 ? (
            <p className="text-ink-soft text-[13.5px]">
              {t("attestations.wizard.noContacts")}{" "}
              <Link
                to={`/${slug}/qerds/contacts`}
                className="text-link font-semibold hover:underline"
              >
                {t("attestations.wizard.manageContacts")}
              </Link>
            </p>
          ) : (
            <Field
              id="wizard-contact"
              label={t("attestations.wizard.selectContact")}
              required
              error={
                attempted && !recipientValid
                  ? t("attestations.wizard.recipientRequired")
                  : undefined
              }
            >
              <Select
                id="wizard-contact"
                state={attempted && !recipientValid ? "error" : "ok"}
                value={contactAddress}
                onChange={(event) => selectContact(event.target.value)}
              >
                <option value="">
                  {t("attestations.wizard.selectContact")}
                </option>
                {(contacts.data ?? []).map((contact) => (
                  <option key={contact.id} value={contact.address}>
                    {contact.name} — {contact.address}
                  </option>
                ))}
              </Select>
            </Field>
          )}
        </div>
      )}

      {phase === "recipient" && !isOrganization && (
        <div className="flex flex-col gap-4">
          <div className="bg-surface-3 rounded-yivi inline-flex gap-1 self-start p-[3px]">
            {[RECIPIENT_MEMBER, RECIPIENT_EXTERNAL].map((kind) => (
              <button
                key={kind}
                type="button"
                onClick={() => {
                  setRecipientKind(kind as RecipientKind);
                  setDeliveryMethod(
                    kind === RECIPIENT_MEMBER ? DELIVERY_QR : DELIVERY_EMAIL,
                  );
                }}
                className={[
                  "h-[26px] cursor-pointer rounded-md px-2.5 text-[12.5px] font-semibold transition-colors",
                  recipientKind === kind
                    ? "bg-surface text-ink shadow-sm"
                    : "text-ink-soft hover:text-ink",
                ].join(" ")}
              >
                {kind === RECIPIENT_MEMBER
                  ? t("attestations.wizard.recipientMember")
                  : t("attestations.wizard.recipientExternal")}
              </button>
            ))}
          </div>

          {recipientKind === RECIPIENT_MEMBER ? (
            <Field
              id="wizard-member"
              label={t("attestations.wizard.selectMember")}
              required
              error={
                attempted && !recipientValid
                  ? t("attestations.wizard.recipientRequired")
                  : undefined
              }
            >
              <Select
                id="wizard-member"
                state={attempted && !recipientValid ? "error" : "ok"}
                value={memberUserId}
                onChange={(event) => selectMember(event.target.value)}
              >
                <option value="">
                  {t("attestations.wizard.selectMember")}
                </option>
                {memberEntries.map((entry) => (
                  <option key={entry.userId} value={entry.userId ?? ""}>
                    {fullName(entry)} — {entry.email}
                  </option>
                ))}
              </Select>
            </Field>
          ) : (
            <Field
              id="wizard-external"
              label={t("attestations.wizard.externalEmail")}
              required
              error={
                attempted && !recipientValid
                  ? t("attestations.wizard.recipientRequired")
                  : undefined
              }
            >
              <input
                id="wizard-external"
                type="email"
                className={`${control(attempted && !recipientValid)} h-9`}
                value={externalEmail}
                onChange={(event) => setExternalEmail(event.target.value)}
                placeholder={t("attestations.wizard.externalPlaceholder")}
              />
            </Field>
          )}

          <Field
            id="wizard-delivery"
            label={t("attestations.wizard.deliveryMethod")}
          >
            <div className="bg-surface-3 rounded-yivi inline-flex gap-1 self-start p-[3px]">
              {[DELIVERY_QR, DELIVERY_EMAIL].map((method) => (
                <button
                  key={method}
                  type="button"
                  onClick={() => setDeliveryMethod(method as DeliveryMethod)}
                  className={[
                    "h-[26px] cursor-pointer rounded-md px-2.5 text-[12.5px] font-semibold transition-colors",
                    deliveryMethod === method
                      ? "bg-surface text-ink shadow-sm"
                      : "text-ink-soft hover:text-ink",
                  ].join(" ")}
                >
                  {method === DELIVERY_QR
                    ? t("attestations.wizard.deliveryQr")
                    : t("attestations.wizard.deliveryEmail")}
                </button>
              ))}
            </div>
          </Field>
        </div>
      )}

      {phase === "attributes" && template && rulebookId !== undefined && (
        <div className="flex flex-col gap-3">
          {renderRulebookForm()}
          {attempted && !claimsValid && rulebook && (
            <p role="alert" className="text-error text-[12.5px]">
              {t("attestations.rulebookForm.invalid")}
            </p>
          )}
        </div>
      )}

      {phase === "attributes" && template && rulebookId === undefined && (
        <div className="flex flex-col gap-3">
          {template.attributes.length === 0 ? (
            <p className="text-ink-soft text-[13.5px]">
              {t("attestations.wizard.noAttributes")}
            </p>
          ) : (
            template.attributes.map((attribute) => (
              <Field
                key={attribute.key}
                id={`wizard-attr-${attribute.key}`}
                label={attribute.label || attribute.key}
                required={attribute.required}
                error={
                  attempted &&
                  attribute.required &&
                  (values[attribute.key] ?? "").trim() === ""
                    ? t("attestations.wizard.attributeRequired")
                    : undefined
                }
              >
                <input
                  id={`wizard-attr-${attribute.key}`}
                  className={`${control(
                    attempted &&
                      attribute.required &&
                      (values[attribute.key] ?? "").trim() === "",
                  )} h-9`}
                  value={values[attribute.key] ?? ""}
                  onChange={(event) =>
                    setValues((current) => ({
                      ...current,
                      [attribute.key]: event.target.value,
                    }))
                  }
                />
              </Field>
            ))
          )}
          {needsIdentifier && (
            <fieldset className="border-line flex flex-col gap-3 border-t pt-3">
              <legend className="text-ink text-[13.5px] font-semibold">
                {t("attestations.wizard.identifierTitle")}
              </legend>
              <p className="text-ink-soft text-[12.5px]">
                {t("attestations.wizard.identifierHint")}
              </p>
              {IDENTIFIER_FIELDS.map((field) => (
                <Field
                  key={field}
                  id={`wizard-identifier-${field}`}
                  label={t(`attestations.wizard.identifierFields.${field}`)}
                >
                  <input
                    id={`wizard-identifier-${field}`}
                    className={`${control(attempted && identifierMissing)} h-9`}
                    value={identifier[field]}
                    onChange={(event) =>
                      setIdentifier((current) => ({
                        ...current,
                        [field]: event.target.value,
                      }))
                    }
                  />
                </Field>
              ))}
              {attempted && identifierMissing && (
                <p role="alert" className="text-error text-[12.5px]">
                  {t("attestations.wizard.identifierRequired")}
                </p>
              )}
            </fieldset>
          )}
        </div>
      )}

      {phase === "review" && template && (
        <div className="flex flex-col gap-4">
          <dl className="flex flex-col gap-2 text-[13.5px]">
            <div className="flex justify-between gap-4">
              <dt className="text-ink-soft">
                {t("attestations.wizard.reviewTemplate")}
              </dt>
              <dd className="text-ink font-semibold">{template.name}</dd>
            </div>
            <div className="flex justify-between gap-4">
              <dt className="text-ink-soft">
                {t("attestations.wizard.reviewRecipient")}
              </dt>
              <dd className="text-ink font-semibold">{recipientRef}</dd>
            </div>
          </dl>
          <div className="border-line flex flex-col gap-1.5 border-t pt-3">
            {reviewRows.map((attribute) => (
              <div
                key={attribute.key}
                className="flex justify-between gap-4 text-[13px]"
              >
                <span className="text-ink-soft shrink-0">
                  {attribute.label}
                </span>
                <span className="text-ink min-w-0 truncate font-mono">
                  {reviewValue(attribute.key)}
                </span>
              </div>
            ))}
            {needsIdentifier &&
              IDENTIFIER_FIELDS.filter(
                (field) => identifier[field].trim() !== "",
              ).map((field) => (
                <div
                  key={field}
                  className="flex justify-between gap-4 text-[13px]"
                >
                  <span className="text-ink-soft shrink-0">
                    {t(`attestations.wizard.identifierFields.${field}`)}
                  </span>
                  <span className="text-ink min-w-0 truncate font-mono">
                    {identifier[field].trim()}
                  </span>
                </div>
              ))}
          </div>
          {issue.isError && issue.error && (
            <p
              role="alert"
              className="rounded-yivi bg-error-bg text-error px-3 py-2 text-[13px]"
            >
              {t("attestations.wizard.error", {
                message: inlineError(issue.error, t),
              })}
            </p>
          )}
        </div>
      )}

      {phase === "offer" && result && offerToOrganization && (
        <Outcome
          tone="success"
          icon="valid"
          title={t("attestations.wizard.offerSentTitle")}
          message={t("attestations.wizard.offerOrgHint")}
          action={
            <Button onClick={onClose}>{t("attestations.wizard.done")}</Button>
          }
        />
      )}

      {phase === "offer" && result && !offerToOrganization && (
        <div className="flex flex-col items-center gap-4">
          {claimed ? (
            <Outcome
              tone="success"
              icon="valid"
              title={t("attestations.wizard.claimedTitle")}
              message={t("attestations.wizard.claimedHint")}
              action={
                <Button onClick={onClose}>
                  {t("attestations.wizard.done")}
                </Button>
              }
            />
          ) : (
            <>
              <p className="text-ink-soft text-center text-[13px]">
                {result.delivery === DELIVERY_CHANNEL_EMAIL
                  ? t("attestations.wizard.offerEmailedHint", {
                      recipient: result.recipientRef,
                    })
                  : t("attestations.wizard.offerHint")}
              </p>
              <div
                className="border-line-strong bg-surface rounded-yivi flex items-center justify-center border"
                style={{ width: QR_SIZE, height: QR_SIZE }}
              >
                {qrDataUrl ? (
                  <img
                    src={qrDataUrl}
                    alt=""
                    width={QR_SIZE}
                    height={QR_SIZE}
                    className="rounded-yivi"
                  />
                ) : (
                  <span
                    aria-hidden="true"
                    className="text-muted h-8 w-8 animate-spin rounded-full border-2 border-current border-t-transparent"
                  />
                )}
              </div>
              {result.txCode && (
                <p className="text-ink text-center text-[13px]">
                  {t("attestations.wizard.txCode", { code: result.txCode })}
                </p>
              )}
              <a
                href={result.offerUri}
                className="rounded-yivi font-display bg-primary text-primary-fg hover:bg-primary-hover inline-flex h-11 items-center justify-center px-[18px] text-[15px] font-semibold"
              >
                {t("attestations.wizard.openWallet")}
              </a>
              <p className="text-muted text-center text-[12px]">
                {t("attestations.wizard.waiting")}
              </p>
            </>
          )}
        </div>
      )}
    </Modal>
  );

  function renderRulebookForm(): React.JSX.Element {
    if (rulebook) {
      return (
        <RulebookForm
          fields={rulebookFields}
          group={claimsGroup}
          onChange={setClaimsForm}
          locked={issuerClaims}
          sample={rulebook.sample}
          errors={claimErrors}
          attempted={attempted}
          registerPaths={registerPaths}
        />
      );
    }
    if (rulebooks.error) {
      return (
        <p role="alert" className="text-error text-[13.5px]">
          {t("attestations.loadError", { message: rulebooks.error.message })}
        </p>
      );
    }
    return <p className="text-ink-soft text-[13.5px]">{t("common.loading")}</p>;
  }

  function renderFooter(): React.JSX.Element {
    const backTarget: Partial<Record<Phase, Phase>> = {
      recipient: "template",
      attributes: "recipient",
      review: "attributes",
    };
    const back = backTarget[phase];
    return (
      <>
        {back ? (
          <Button variant="secondary" onClick={() => setPhase(back)}>
            {t("attestations.wizard.back")}
          </Button>
        ) : (
          <Button variant="secondary" onClick={onClose}>
            {t("common.cancel")}
          </Button>
        )}
        {phase === "review" ? (
          <Button onClick={submit} loading={issue.isPending}>
            {t("attestations.wizard.submit")}
          </Button>
        ) : (
          <Button onClick={next} disabled={!canAdvance()}>
            {t("attestations.wizard.next")}
          </Button>
        )}
      </>
    );
  }

  function canAdvance(): boolean {
    if (phase === "template") {
      return template !== undefined;
    }
    return true;
  }

  function advanceIf(valid: boolean, to: Phase): void {
    setAttempted(true);
    if (valid) {
      setAttempted(false);
      setPhase(to);
    }
  }

  function attributesValid(): boolean {
    if (rulebookId !== undefined) {
      return claimsValid;
    }
    const missing = (template?.attributes ?? []).some(
      (attribute) =>
        attribute.required && (values[attribute.key] ?? "").trim() === "",
    );
    return !missing && !(needsIdentifier && identifierMissing);
  }

  function next(): void {
    if (phase === "template") {
      if (template) {
        setPhase("recipient");
      }
      return;
    }
    if (phase === "recipient") {
      advanceIf(recipientValid, "attributes");
      return;
    }
    if (phase === "attributes" && template) {
      advanceIf(attributesValid(), "review");
    }
  }
}
