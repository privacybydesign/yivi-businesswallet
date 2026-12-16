import { useState } from "react";
import { useTranslation } from "react-i18next";
import type { TFunction } from "i18next";
import type { Mandate } from "../api/mandates";
import type { EuPoaPrefill } from "../api/eu-poa";
import {
  useEuPoaPrefillQuery,
  useIssueEuPoaMutation,
} from "../api/eu-poa.queries";
import { useDateFormatter } from "../lib/format-when";
import type { EuPoaFormValues, EuPoaPersonValues } from "../lib/eu-poa";
import {
  EU_POA_DELIVERY,
  EU_POA_DOCUMENT_KINDS,
  EU_POA_POWERS,
  EU_POA_SUBSTITUTIONS,
  emptyEuPoaForm,
  euPoaFormErrors,
  euPoaPowerLabel,
  utcDay,
} from "../lib/eu-poa";
import { toast } from "../lib/toast";
import { Button, Card, Icon, Modal, Select } from "../ui";
import { FIELD_LABEL, Field } from "./mandate-form";
import { control, errorCode } from "../lib/mandate-form";
import * as React from "react";

const FORM_ID = "mandate-eu-poa-form";
const SECTION_HEADING = "text-ink text-[14px] font-semibold";

function issueError(error: Error, t: TFunction): string {
  switch (errorCode(error)) {
    case "not_grantor":
      return t("euPoa.errors.notGrantor");
    case "mandate_authority_required":
      return t("euPoa.errors.authorityRequired");
    case "mandate_not_active":
    case "attorney_not_member":
    case "attorney_not_verified":
    case "attorney_identity_blocked":
    case "eu_poa_template_missing":
      return blockerMessage(errorCode(error) ?? "", t);
    default:
      return t("euPoa.errors.other", { message: error.message });
  }
}

function blockerMessage(code: string, t: TFunction): string {
  switch (code) {
    case "mandate_not_active":
      return t("euPoa.blockers.mandate_not_active");
    case "attorney_not_member":
      return t("euPoa.blockers.attorney_not_member");
    case "attorney_not_verified":
      return t("euPoa.blockers.attorney_not_verified");
    case "attorney_identity_blocked":
      return t("euPoa.blockers.attorney_identity_blocked");
    case "eu_poa_template_missing":
      return t("euPoa.blockers.eu_poa_template_missing");
    default:
      return t("euPoa.errors.other", { message: code });
  }
}

// ReadOnly shows a value the wallet already holds, with where it came from.
function ReadOnly({
  label,
  value,
  source,
}: Readonly<{
  label: string;
  value: string;
  source: string;
}>): React.JSX.Element {
  return (
    <div className="flex flex-col gap-1">
      <span className={FIELD_LABEL}>{label}</span>
      <span className="text-ink text-[13.5px]">{value}</span>
      <span className="text-muted text-[12px]">{source}</span>
    </div>
  );
}

function PersonFields({
  role,
  values,
  held,
  heldDobSource,
  errors,
  onChange,
}: Readonly<{
  role: "principal" | "attorney";
  values: EuPoaPersonValues;
  held: EuPoaPrefill["principal"];
  heldDobSource: string;
  errors: Record<string, string>;
  onChange: (next: EuPoaPersonValues) => void;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const id = (field: string): string => `eu-poa-${role}-${field}`;
  const err = (field: string): string | undefined => {
    const key = errors[`${role}.${field}`];
    return key ? t(key as "euPoa.errors.required") : undefined;
  };
  const text = (
    field: keyof EuPoaPersonValues,
    label: string,
  ): React.JSX.Element => (
    <Field id={id(field)} label={label} error={err(field)}>
      <input
        id={id(field)}
        className={control(err(field) !== undefined)}
        value={values[field]}
        onChange={(event) =>
          onChange({ ...values, [field]: event.target.value })
        }
      />
    </Field>
  );
  return (
    <fieldset className="flex flex-col gap-3">
      <legend className={SECTION_HEADING}>{t(`euPoa.${role}.heading`)}</legend>
      <p className="text-ink-soft -mt-1 text-[12.5px]">
        {t(`euPoa.${role}.explain`)}
      </p>
      <div className="grid gap-4 sm:grid-cols-2">
        <ReadOnly
          label={t("euPoa.person.name")}
          value={held.fullName}
          source={t("euPoa.source.account")}
        />
        {held.dateOfBirth === "" ? (
          <Field
            id={id("dateOfBirth")}
            label={t("euPoa.person.dateOfBirth")}
            error={err("dateOfBirth")}
          >
            <input
              id={id("dateOfBirth")}
              type="date"
              className={control(err("dateOfBirth") !== undefined)}
              value={values.dateOfBirth}
              onChange={(event) =>
                onChange({ ...values, dateOfBirth: event.target.value })
              }
            />
          </Field>
        ) : (
          <ReadOnly
            label={t("euPoa.person.dateOfBirth")}
            value={held.dateOfBirth}
            source={heldDobSource}
          />
        )}
        {text("placeOfBirth", t("euPoa.person.placeOfBirth"))}
        <Field id={id("documentKind")} label={t("euPoa.person.documentKind")}>
          <Select
            id={id("documentKind")}
            value={values.documentKind}
            onChange={(event) =>
              onChange({ ...values, documentKind: event.target.value })
            }
          >
            {EU_POA_DOCUMENT_KINDS.map((kind) => (
              <option key={kind} value={kind}>
                {t(`euPoa.documentKinds.${kind}`)}
              </option>
            ))}
          </Select>
        </Field>
        {text("documentNumber", t("euPoa.person.documentNumber"))}
        {text("fullAddress", t("euPoa.person.fullAddress"))}
      </div>
    </fieldset>
  );
}

// EuPoaDialog issues one granted mandate as EU-PoAs, one per chosen power. The
// backend builds the claims and re-checks who may issue; this form asks only for
// what the wallet does not hold.
export function EuPoaDialog({
  slug,
  mandate,
  onClose,
}: Readonly<{
  slug: string;
  mandate: Mandate;
  onClose: () => void;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const formatDate = useDateFormatter();
  const prefill = useEuPoaPrefillQuery(slug, mandate.id);
  const issue = useIssueEuPoaMutation(slug, mandate.id);
  const [values, setValues] = useState<EuPoaFormValues>(emptyEuPoaForm);
  const [attempted, setAttempted] = useState(false);

  const today = utcDay(new Date().toISOString());
  const known = {
    principalDob: (prefill.data?.principal.dateOfBirth ?? "") !== "",
    attorneyDob: (prefill.data?.attorney.dateOfBirth ?? "") !== "",
  };
  const allErrors = euPoaFormErrors(values, mandate, today, known);
  const errors: Record<string, string> = attempted ? allErrors : {};
  const fieldError = (path: string): string | undefined => {
    const key = errors[path];
    return key ? t(key as "euPoa.errors.required") : undefined;
  };
  const blocker = prefill.data?.blocker;
  const set = <K extends keyof EuPoaFormValues>(
    key: K,
    value: EuPoaFormValues[K],
  ): void => setValues((prev) => ({ ...prev, [key]: value }));

  function togglePower(value: string, on: boolean): void {
    set(
      "powers",
      on ? [...values.powers, value] : values.powers.filter((p) => p !== value),
    );
  }

  function handleSubmit(event: React.FormEvent<HTMLFormElement>): void {
    event.preventDefault();
    setAttempted(true);
    if (
      issue.isPending ||
      blocker !== undefined ||
      Object.keys(allErrors).length > 0
    ) {
      return;
    }
    // Powers in rulebook order, so the credentials come out in a stable order.
    const powers = EU_POA_POWERS.map((p) => p.value).filter((v) =>
      values.powers.includes(v),
    );
    issue.mutate(
      { ...values, powers, deliveryMethod: EU_POA_DELIVERY },
      {
        onSuccess: (outcome) => {
          if (outcome.failed && outcome.failed.length > 0) {
            toast.error(
              t("toasts.euPoaPartlyIssued", {
                powers: outcome.failed
                  .map((f) => euPoaPowerLabel(f.power, t))
                  .join(", "),
              }),
            );
          }
          onClose();
        },
      },
    );
  }

  const companyText = (
    field: keyof EuPoaFormValues["company"],
    label: string,
    hint?: string,
  ): React.JSX.Element => {
    const id = `eu-poa-company-${field}`;
    const error = fieldError(`company.${field}`);
    return (
      <Field id={id} label={label} hint={hint} error={error}>
        <input
          id={id}
          className={control(error !== undefined)}
          value={values.company[field]}
          onChange={(event) =>
            set("company", { ...values.company, [field]: event.target.value })
          }
        />
      </Field>
    );
  };

  const count = values.powers.length;
  return (
    <Modal
      title={t("euPoa.title")}
      closeLabel={t("common.cancel")}
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button
            type="submit"
            form={FORM_ID}
            size="sm"
            loading={issue.isPending}
            disabled={!prefill.data || blocker !== undefined}
          >
            {count === 0 ? t("euPoa.submitNone") : t("euPoa.submit", { count })}
          </Button>
        </>
      }
    >
      {prefill.isPending && (
        <p className="text-ink-soft text-[13px]">{t("euPoa.loading")}</p>
      )}
      {prefill.isError && (
        <p role="alert" className="text-error text-[13px]">
          {t("euPoa.loadError", { message: prefill.error.message })}
        </p>
      )}
      {prefill.isSuccess && (
        <form
          id={FORM_ID}
          onSubmit={handleSubmit}
          noValidate
          className="flex flex-col gap-6"
        >
          <p className="text-ink-soft text-[13px]">
            {t("euPoa.intro", { attorney: prefill.data.attorney.fullName })}
          </p>

          {blocker !== undefined && (
            <Card variant="highlight" className="flex items-start gap-2.5 p-4">
              <Icon
                name="info"
                size={16}
                className="text-link mt-0.5 shrink-0"
              />
              <p role="alert" className="text-ink text-[13px]">
                {blockerMessage(blocker, t)}
              </p>
            </Card>
          )}

          <fieldset
            className="flex flex-col gap-2"
            aria-describedby="eu-poa-powers-hint"
          >
            <legend className={SECTION_HEADING}>
              {t("euPoa.powers.legend")}
            </legend>
            <p
              id="eu-poa-powers-hint"
              className="text-ink-soft -mt-1 text-[12.5px]"
            >
              {t("euPoa.powers.hint")}
            </p>
            {EU_POA_POWERS.map((power) => (
              <label
                key={power.key}
                className="text-ink flex cursor-pointer items-start gap-2 text-[13.5px]"
              >
                <input
                  type="checkbox"
                  className="mt-1"
                  checked={values.powers.includes(power.value)}
                  onChange={(event) =>
                    togglePower(power.value, event.target.checked)
                  }
                />
                {t(`euPoa.powers.${power.key}`)}
              </label>
            ))}
            {fieldError("powers") && (
              <span role="alert" className="text-error text-[12px]">
                {fieldError("powers")}
              </span>
            )}
          </fieldset>

          <PersonFields
            role="principal"
            values={values.principal}
            held={prefill.data.principal}
            heldDobSource={t("euPoa.source.register")}
            errors={errors}
            onChange={(next) => set("principal", next)}
          />
          <PersonFields
            role="attorney"
            values={values.attorney}
            held={prefill.data.attorney}
            heldDobSource={t("euPoa.source.identity")}
            errors={errors}
            onChange={(next) => set("attorney", next)}
          />

          <fieldset className="flex flex-col gap-3">
            <legend className={SECTION_HEADING}>
              {t("euPoa.company.heading")}
            </legend>
            <div className="grid gap-4 sm:grid-cols-2">
              <ReadOnly
                label={t("euPoa.company.legalName")}
                value={prefill.data.company.statutoryName}
                source={t("euPoa.source.org")}
              />
              <ReadOnly
                label={t("euPoa.company.euid")}
                value={prefill.data.company.euid}
                source={t("euPoa.source.org")}
              />
              {companyText(
                "legalForm",
                t("euPoa.company.legalForm"),
                t("euPoa.company.legalFormHint"),
              )}
              {companyText(
                "registeredOffice",
                t("euPoa.company.registeredOffice"),
              )}
              {companyText("registerName", t("euPoa.company.registerName"))}
              {companyText(
                "registerLocation",
                t("euPoa.company.registerLocation"),
              )}
              {companyText(
                "jurisdiction",
                t("euPoa.company.jurisdiction"),
                t("euPoa.company.countryHint"),
              )}
            </div>
          </fieldset>

          <fieldset className="flex flex-col gap-3">
            <legend className={SECTION_HEADING}>
              {t("euPoa.terms.heading")}
            </legend>
            <div className="grid gap-4 sm:grid-cols-2">
              <Field
                id="eu-poa-substitution"
                label={t("euPoa.terms.substitution")}
              >
                <Select
                  id="eu-poa-substitution"
                  value={values.substitution}
                  onChange={(event) => set("substitution", event.target.value)}
                >
                  {EU_POA_SUBSTITUTIONS.map((option) => (
                    <option key={option} value={option}>
                      {t(`euPoa.terms.substitutions.${option}`)}
                    </option>
                  ))}
                </Select>
              </Field>
              <Field
                id="eu-poa-valid-until"
                label={t("euPoa.terms.validUntil")}
                hint={
                  mandate.validUntil === null
                    ? t("euPoa.terms.validUntilHint")
                    : t("euPoa.terms.validUntilMandate", {
                        date: formatDate(mandate.validUntil),
                      })
                }
                error={fieldError("validUntil")}
              >
                <input
                  id="eu-poa-valid-until"
                  type="date"
                  min={today}
                  max={
                    mandate.validUntil === null
                      ? undefined
                      : utcDay(mandate.validUntil)
                  }
                  className={control(fieldError("validUntil") !== undefined)}
                  value={values.validUntil}
                  onChange={(event) => set("validUntil", event.target.value)}
                />
              </Field>
              <Field
                id="eu-poa-signing-place"
                label={t("euPoa.terms.signingPlace")}
                error={fieldError("signingPlace")}
              >
                <input
                  id="eu-poa-signing-place"
                  className={control(fieldError("signingPlace") !== undefined)}
                  value={values.signingPlace}
                  onChange={(event) => set("signingPlace", event.target.value)}
                />
              </Field>
              <Field
                id="eu-poa-applicable-law"
                label={t("euPoa.terms.applicableLaw")}
                hint={t("euPoa.company.countryHint")}
                error={fieldError("applicableLaw")}
              >
                <input
                  id="eu-poa-applicable-law"
                  className={control(fieldError("applicableLaw") !== undefined)}
                  value={values.applicableLaw}
                  onChange={(event) => set("applicableLaw", event.target.value)}
                />
              </Field>
            </div>
          </fieldset>

          <p className="text-muted text-[12.5px]">{t("euPoa.delivery")}</p>

          {issue.isError && (
            <p
              role="alert"
              className="rounded-yivi bg-error-bg text-error px-3 py-2 text-[13px]"
            >
              {issueError(issue.error, t)}
            </p>
          )}
        </form>
      )}
    </Modal>
  );
}
