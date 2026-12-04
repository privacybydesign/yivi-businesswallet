import { useState } from "react";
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
  hasValue,
  samplePlaceholder,
} from "../lib/rulebook-form";
import { Button, Select } from "../ui";
import { Field } from "./attestations-fields";

interface Context {
  sample: Record<string, unknown>;
  errors: Record<string, FieldError>;
  attempted: boolean;
  labelOf: (field: RulebookField) => string;
  optionLabel: (option: string) => string;
  // Paths whose value comes from the KVK register: shown read-only.
  registerPaths: Set<string>;
  showOptional: boolean;
}

// A required or row-count error waits for "Next"; a wrong value shows while typing.
const DEFERRED_ERRORS = new Set<FieldError>(["required", "minItems"]);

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
  registerPaths,
}: Readonly<{
  fields: RulebookField[];
  group: FormGroup;
  onChange: (group: FormGroup) => void;
  locked: LockedClaims;
  sample: Record<string, unknown>;
  errors: Record<string, FieldError>;
  attempted: boolean;
  registerPaths: Set<string>;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const [showOptional, setShowOptional] = useState(false);
  const labels: Record<string, string> = t("attestations.rulebookForm.claims", {
    returnObjects: true,
  });
  const options: Record<string, string> = t(
    "attestations.rulebookForm.options",
    { returnObjects: true },
  );
  const ctx: Context = {
    sample,
    errors,
    attempted,
    labelOf: (field) => labels[field.key] ?? field.label,
    optionLabel: (option) => options[option] ?? option,
    registerPaths,
    showOptional,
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
      <div>
        <Button
          variant="ghost"
          size="sm"
          aria-pressed={showOptional}
          onClick={() => setShowOptional(!showOptional)}
        >
          {showOptional
            ? t("attestations.rulebookForm.hideOptional")
            : t("attestations.rulebookForm.showOptional")}
        </Button>
      </div>
    </div>
  );
}

// An optional field shows once asked for, or when it holds or needs something.
function isShown(
  field: RulebookField,
  value: FormValue | undefined,
  locked: unknown,
  path: string[],
  ctx: Context,
): boolean {
  if (field.required || ctx.showOptional || typeof locked === "string") {
    return true;
  }
  const prefix = path.join(".");
  return (
    hasValue(field, value) ||
    Object.keys(ctx.errors).some(
      (p) => p === prefix || p.startsWith(`${prefix}.`),
    )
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
      {fields
        .filter((field) =>
          isShown(
            field,
            group.values[field.key],
            lockedAt(locked, field.key),
            [...path, field.key],
            ctx,
          ),
        )
        .map((field) => (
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

interface ClaimProps {
  field: RulebookField;
  label: string;
  value: FormValue | undefined;
  onChange: (value: FormValue) => void;
  locked: unknown;
  path: string[];
  ctx: Context;
}

function ClaimField(props: Readonly<ClaimProps>): React.JSX.Element {
  const { field, label, value, onChange, locked, path, ctx } = props;
  const { t } = useTranslation();
  if (typeof locked === "string") {
    return (
      <LockedField
        id={fieldId(path)}
        label={label}
        required={field.required}
        value={field.enum ? ctx.optionLabel(locked) : locked}
        hint={t("attestations.rulebookForm.issuerHint")}
      />
    );
  }
  if (typeof value === "string" && ctx.registerPaths.has(path.join("."))) {
    return (
      <LockedField
        id={fieldId(path)}
        label={label}
        required={field.required}
        value={field.enum ? ctx.optionLabel(value) : value}
        hint={t("attestations.rulebookForm.registerHint")}
      />
    );
  }
  if (field.type === "object") {
    return <ObjectField {...props} />;
  }
  if (field.type === "array" && field.item) {
    return <ArrayField {...props} item={field.item} />;
  }
  if (field.type === "boolean") {
    return (
      <label className="text-ink flex items-center gap-2 text-[13.5px]">
        <input
          id={fieldId(path)}
          type="checkbox"
          checked={value === true}
          onChange={(event) => onChange(event.target.checked)}
        />
        {label}
      </label>
    );
  }
  return <LeafField {...props} />;
}

function useShownError(ctx: Context, path: string[]): string | undefined {
  const { t } = useTranslation();
  const error = ctx.errors[path.join(".")];
  return error && (ctx.attempted || !DEFERRED_ERRORS.has(error))
    ? t(`attestations.rulebookForm.errors.${error}`)
    : undefined;
}

function Legend({
  label,
  required,
}: Readonly<{ label: string; required?: boolean }>): React.JSX.Element {
  return (
    <legend className="text-ink mb-1 text-[13.5px] font-semibold">
      {label}
      {required && (
        <span aria-hidden className="text-error ml-0.5">
          *
        </span>
      )}
    </legend>
  );
}

function LockedField({
  id,
  label,
  required,
  value,
  hint,
}: Readonly<{
  id: string;
  label: string;
  required?: boolean;
  value: string;
  hint: string;
}>): React.JSX.Element {
  return (
    <Field id={id} label={label} required={required}>
      <div className="flex flex-col gap-0.5">
        <input
          id={id}
          readOnly
          className={`${control(false)} bg-surface-3 h-9`}
          value={value}
        />
        <span className="text-ink-soft text-[12px]">{hint}</span>
      </div>
    </Field>
  );
}

function ObjectField({
  field,
  label,
  value,
  onChange,
  locked,
  path,
  ctx,
}: Readonly<ClaimProps>): React.JSX.Element {
  const { t } = useTranslation();
  const id = fieldId(path);
  const group =
    typeof value === "object" && !Array.isArray(value)
      ? value
      : { values: {}, variant: "" };
  const variants = field.variants ?? [];
  return (
    <fieldset className="border-line flex flex-col gap-3 border-l-2 pl-3">
      <Legend label={label} required={field.required} />
      {variants.length > 0 && (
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
            {variants.map((variant) => (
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

function ArrayField({
  field,
  item,
  label,
  value,
  onChange,
  path,
  ctx,
}: Readonly<ClaimProps & { item: RulebookField }>): React.JSX.Element {
  const { t } = useTranslation();
  const shown = useShownError(ctx, path);
  const rows = Array.isArray(value) ? value : [];
  // Rows carry no identity of their own, so each gets a key when it is added.
  const [keys, setKeys] = useState<string[]>(() =>
    rows.map(() => crypto.randomUUID()),
  );
  const add = (): void => {
    setKeys([...keys, crypto.randomUUID()]);
    onChange([...rows, emptyValue(item)]);
  };
  const remove = (index: number): void => {
    setKeys(keys.filter((_, i) => i !== index));
    onChange(rows.filter((_, i) => i !== index));
  };
  return (
    <fieldset className="flex flex-col gap-2">
      <Legend label={label} required={field.required} />
      {rows.map((row, index) => {
        const rowLabel = t("attestations.rulebookForm.row", {
          label,
          index: index + 1,
        });
        return (
          <div
            key={keys[index]}
            className="flex flex-col items-start gap-1 sm:flex-row sm:gap-2"
          >
            <div className="w-full min-w-0 flex-1">
              <ClaimField
                field={item}
                label={rowLabel}
                value={row}
                onChange={(next) =>
                  onChange(rows.map((r, i) => (i === index ? next : r)))
                }
                locked={undefined}
                path={[...path, String(index)]}
                ctx={ctx}
              />
            </div>
            <Button
              variant="ghost"
              size="sm"
              aria-label={`${t("attestations.rulebookForm.removeRow")} ${rowLabel}`}
              onClick={() => remove(index)}
            >
              {t("attestations.rulebookForm.removeRow")}
            </Button>
          </div>
        );
      })}
      <div>
        <Button variant="secondary" size="sm" icon="add" onClick={add}>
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

function LeafField({
  field,
  label,
  value,
  onChange,
  path,
  ctx,
}: Readonly<ClaimProps>): React.JSX.Element {
  const { t } = useTranslation();
  const id = fieldId(path);
  const shown = useShownError(ctx, path);
  const text = typeof value === "string" ? value : "";
  const placeholder = samplePlaceholder(
    ctx.sample,
    path.filter((segment) => !/^\d+$/.test(segment)),
  );
  const isDate = field.type === "date" || field.type === "datetime";
  const isNumber = field.type === "number" || field.type === "integer";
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
              {ctx.optionLabel(option)}
            </option>
          ))}
        </Select>
      ) : (
        <input
          id={id}
          type={isDate ? "date" : "text"}
          inputMode={isNumber ? "decimal" : undefined}
          className={`${control(Boolean(shown))} h-9`}
          value={text}
          placeholder={placeholder}
          onChange={(event) => onChange(event.target.value)}
        />
      )}
    </Field>
  );
}
