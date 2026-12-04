import { useTranslation } from "react-i18next";
import type { RulebookField } from "../api/attestations";
import { control } from "../lib/attestation-form";
import type {
  FieldError,
  FormGroup,
  FormValue,
  LockedClaims,
} from "../lib/rulebook-form";
import {
  activeFields,
  emptyValue,
  samplePlaceholder,
} from "../lib/rulebook-form";
import { Button, Select } from "../ui";
import { Field } from "./attestations-fields";

interface Context {
  sample: Record<string, unknown>;
  errors: Record<string, FieldError>;
  attempted: boolean;
  labelOf: (field: RulebookField) => string;
}

// A required or row-count error waits for "Next"; a wrong value shows while typing.
const DEFERRED_ERRORS: FieldError[] = ["required", "minItems"];

function lockedAt(locked: unknown, key: string): unknown {
  return typeof locked === "object" && locked !== null
    ? (locked as Record<string, unknown>)[key]
    : undefined;
}

function fieldId(path: string[]): string {
  return `rulebook-${path.join("-")}`;
}

export function RulebookForm({
  fields,
  group,
  onChange,
  locked,
  sample,
  errors,
  attempted,
}: Readonly<{
  fields: RulebookField[];
  group: FormGroup;
  onChange: (group: FormGroup) => void;
  locked: LockedClaims;
  sample: Record<string, unknown>;
  errors: Record<string, FieldError>;
  attempted: boolean;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const labels: Record<string, string> = t("attestations.rulebookForm.claims", {
    returnObjects: true,
  });
  const ctx: Context = {
    sample,
    errors,
    attempted,
    labelOf: (field) => labels[field.key] ?? field.label,
  };
  return (
    <div className="flex flex-col gap-3">
      <p className="text-ink-soft text-[13.5px]">
        {t("attestations.rulebookForm.intro")}
      </p>
      <GroupFields
        fields={fields}
        group={group}
        onChange={onChange}
        locked={locked}
        path={[]}
        ctx={ctx}
      />
    </div>
  );
}

function GroupFields({
  fields,
  group,
  onChange,
  locked,
  path,
  ctx,
}: Readonly<{
  fields: RulebookField[];
  group: FormGroup;
  onChange: (group: FormGroup) => void;
  locked: unknown;
  path: string[];
  ctx: Context;
}>): React.JSX.Element {
  return (
    <>
      {fields.map((field) => (
        <ClaimField
          key={field.key}
          field={field}
          label={ctx.labelOf(field)}
          value={group.values[field.key]}
          onChange={(value) =>
            onChange({
              ...group,
              values: { ...group.values, [field.key]: value },
            })
          }
          locked={lockedAt(locked, field.key)}
          path={[...path, field.key]}
          ctx={ctx}
        />
      ))}
    </>
  );
}

function ClaimField({
  field,
  label,
  value,
  onChange,
  locked,
  path,
  ctx,
}: Readonly<{
  field: RulebookField;
  label: string;
  value: FormValue | undefined;
  onChange: (value: FormValue) => void;
  locked: unknown;
  path: string[];
  ctx: Context;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const id = fieldId(path);
  const error = ctx.errors[path.join(".")];
  const shown =
    error && (ctx.attempted || !DEFERRED_ERRORS.includes(error))
      ? t(`attestations.rulebookForm.errors.${error}`)
      : undefined;

  if (typeof locked === "string") {
    return (
      <Field id={id} label={label} required={field.required}>
        <div className="flex flex-col gap-0.5">
          <input
            id={id}
            readOnly
            className={`${control(false)} bg-surface-3 h-9`}
            value={locked}
          />
          <span className="text-ink-soft text-[12px]">
            {t("attestations.rulebookForm.issuerHint")}
          </span>
        </div>
      </Field>
    );
  }

  if (field.type === "object") {
    const group =
      typeof value === "object" && !Array.isArray(value)
        ? value
        : { values: {}, variant: "" };
    return (
      <fieldset className="border-line flex flex-col gap-3 border-l-2 pl-3">
        <legend className="text-ink mb-1 text-[13.5px] font-semibold">
          {label}
          {field.required && (
            <span aria-hidden className="text-error ml-0.5">
              *
            </span>
          )}
        </legend>
        {field.variants && field.variants.length > 0 && (
          <Field
            id={`${id}-variant`}
            label={t("attestations.rulebookForm.variant")}
          >
            <Select
              id={`${id}-variant`}
              value={group.variant}
              onChange={(event) =>
                onChange({ ...group, variant: event.target.value })
              }
            >
              {field.variants.map((variant) => (
                <option key={variant.key} value={variant.key}>
                  {ctx.labelOf({
                    key: variant.key,
                    label: variant.key,
                    type: "",
                  })}
                </option>
              ))}
            </Select>
          </Field>
        )}
        <GroupFields
          fields={activeFields(field.fields ?? [], field.variants, group)}
          group={group}
          onChange={onChange}
          locked={locked}
          path={path}
          ctx={ctx}
        />
      </fieldset>
    );
  }

  if (field.type === "array" && field.item) {
    const item = field.item;
    const rows = Array.isArray(value) ? value : [];
    const setRow = (index: number, next: FormValue): void =>
      onChange(rows.map((row, i) => (i === index ? next : row)));
    return (
      <fieldset className="flex flex-col gap-2">
        <legend className="text-ink mb-1 text-[13.5px] font-semibold">
          {label}
          {field.required && (
            <span aria-hidden className="text-error ml-0.5">
              *
            </span>
          )}
        </legend>
        {rows.map((row, index) => {
          const rowLabel = t("attestations.rulebookForm.row", {
            label,
            index: index + 1,
          });
          return (
            <div
              key={index}
              className="flex flex-col items-start gap-1 sm:flex-row sm:gap-2"
            >
              <div className="w-full min-w-0 flex-1">
                <ClaimField
                  field={item}
                  label={rowLabel}
                  value={row}
                  onChange={(next) => setRow(index, next)}
                  locked={undefined}
                  path={[...path, String(index)]}
                  ctx={ctx}
                />
              </div>
              <Button
                variant="ghost"
                size="sm"
                aria-label={`${t("attestations.rulebookForm.removeRow")} ${rowLabel}`}
                onClick={() => onChange(rows.filter((_, i) => i !== index))}
              >
                {t("attestations.rulebookForm.removeRow")}
              </Button>
            </div>
          );
        })}
        <div>
          <Button
            variant="secondary"
            size="sm"
            icon="add"
            onClick={() => onChange([...rows, emptyValue(item)])}
          >
            {t("attestations.rulebookForm.addRow", { label })}
          </Button>
        </div>
        {shown && (
          <span role="alert" className="text-error text-[12px]">
            {shown}
          </span>
        )}
      </fieldset>
    );
  }

  if (field.type === "boolean") {
    return (
      <label className="text-ink flex items-center gap-2 text-[13.5px]">
        <input
          id={id}
          type="checkbox"
          checked={value === true}
          onChange={(event) => onChange(event.target.checked)}
        />
        {label}
      </label>
    );
  }

  const text = typeof value === "string" ? value : "";
  const placeholder = samplePlaceholder(
    ctx.sample,
    path.filter((segment) => !/^\d+$/.test(segment)),
  );
  return (
    <Field id={id} label={label} required={field.required} error={shown}>
      {field.enum ? (
        <Select
          id={id}
          state={shown ? "error" : "ok"}
          value={text}
          onChange={(event) => onChange(event.target.value)}
        >
          <option value="">{t("attestations.rulebookForm.choose")}</option>
          {field.enum.map((option) => (
            <option key={option} value={option}>
              {option}
            </option>
          ))}
        </Select>
      ) : (
        <input
          id={id}
          type={
            field.type === "date" || field.type === "datetime" ? "date" : "text"
          }
          inputMode={
            field.type === "number" || field.type === "integer"
              ? "decimal"
              : undefined
          }
          className={`${control(Boolean(shown))} h-9`}
          value={text}
          placeholder={placeholder}
          onChange={(event) => onChange(event.target.value)}
        />
      )}
    </Field>
  );
}
