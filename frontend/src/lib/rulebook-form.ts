import type { RulebookField } from "../api/attestations";

// Form state for a WE BUILD rulebook's issue form. The backend builds the fields
// from the rulebook's JSON schema and checks the claims against it again on issue.

export interface FormGroup {
  values: Record<string, FormValue>;
  // The chosen oneOf variant of an object that has variants.
  variant: string;
}

export type FormValue = string | boolean | FormGroup | FormValue[];

export type FieldError =
  | "required"
  | "pattern"
  | "enum"
  | "email"
  | "uri"
  | "number"
  | "integer"
  | "minimum"
  | "maximum"
  | "minLength"
  | "minItems";

// Claims the issuing organization fills, nested as the credential holds them.
export type LockedClaims = Record<string, unknown>;

const DATE_TIME_SUFFIX = "T00:00:00Z";
const DATE_LENGTH = "YYYY-MM-DD".length;
// Plausible address checks only; the backend validates the format.
const URI_PATTERN = /^[a-z][a-z0-9+.-]*:\S+$/i;

export function emptyValue(field: RulebookField): FormValue {
  switch (field.type) {
    case "boolean":
      return false;
    case "object":
      return emptyGroup(objectFields(field), field.variants);
    case "array": {
      const rows = field.required ? Math.max(field.minItems ?? 1, 1) : 0;
      return field.item
        ? Array.from({ length: rows }, () => emptyValue(field.item!))
        : [];
    }
    default:
      return "";
  }
}

export function emptyGroup(
  fields: RulebookField[],
  variants: RulebookField["variants"] = [],
): FormGroup {
  const values: Record<string, FormValue> = {};
  for (const field of [...fields, ...variants.flatMap((v) => v.fields)]) {
    values[field.key] = emptyValue(field);
  }
  return { values, variant: variants[0]?.key ?? "" };
}

function objectFields(field: RulebookField): RulebookField[] {
  return field.fields ?? [];
}

// The fields of a group that apply: its own and those of the chosen variant.
export function activeFields(
  fields: RulebookField[],
  variants: RulebookField["variants"],
  group: FormGroup,
): RulebookField[] {
  const variant = variants?.find((v) => v.key === group.variant);
  return [...fields, ...(variant?.fields ?? [])];
}

function asGroup(value: FormValue | undefined): FormGroup {
  return typeof value === "object" && !Array.isArray(value)
    ? value
    : { values: {}, variant: "" };
}

function asList(value: FormValue | undefined): FormValue[] {
  return Array.isArray(value) ? value : [];
}

function asText(value: FormValue | undefined): string {
  return typeof value === "string" ? value.trim() : "";
}

function lockedChild(locked: unknown, key: string): unknown {
  return typeof locked === "object" && locked !== null
    ? (locked as Record<string, unknown>)[key]
    : undefined;
}

function isLockedValue(locked: unknown): boolean {
  return (
    locked !== undefined && (typeof locked !== "object" || locked === null)
  );
}

function claimValue(
  field: RulebookField,
  value: FormValue | undefined,
  locked: unknown,
): unknown {
  switch (field.type) {
    case "boolean":
      return value === true;
    case "object": {
      const group = asGroup(value);
      const out = groupClaims(
        activeFields(objectFields(field), field.variants, group),
        group,
        locked,
      );
      return Object.keys(out).length > 0 ? out : undefined;
    }
    case "array": {
      const items = asList(value)
        .map((item) =>
          field.item ? claimValue(field.item, item, undefined) : undefined,
        )
        .filter((item) => item !== undefined);
      return items.length > 0 ? items : undefined;
    }
    default: {
      const text = asText(value);
      if (text === "") {
        return undefined;
      }
      if (field.type === "number" || field.type === "integer") {
        return Number(text);
      }
      return field.type === "datetime" ? text + DATE_TIME_SUFFIX : text;
    }
  }
}

function groupClaims(
  fields: RulebookField[],
  group: FormGroup,
  locked: unknown,
): Record<string, unknown> {
  const out: Record<string, unknown> = {};
  for (const field of fields) {
    const lock = lockedChild(locked, field.key);
    if (isLockedValue(lock)) {
      continue;
    }
    const value = claimValue(field, group.values[field.key], lock);
    if (value !== undefined) {
      out[field.key] = value;
    }
  }
  return out;
}

// The claims to issue: empty optional values left out, and the claims the
// issuing organization fills left to the server.
export function buildClaims(
  fields: RulebookField[],
  group: FormGroup,
  locked: LockedClaims,
): Record<string, unknown> {
  return groupClaims(fields, group, locked);
}

function isPlainObject(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

// The claims as the server issues them: the locked claims merged in deep,
// winning over the form's, like mergeInto in the backend's rulebook/form.go.
export function withLockedClaims(
  claims: Record<string, unknown>,
  locked: LockedClaims,
): Record<string, unknown> {
  const out = { ...claims };
  for (const [key, value] of Object.entries(locked)) {
    const existing = out[key];
    out[key] =
      isPlainObject(value) && isPlainObject(existing)
        ? withLockedClaims(existing, value)
        : value;
  }
  return out;
}

// One "@" with text on both sides, and a dot inside the domain.
function isEmail(text: string): boolean {
  const parts = text.split("@");
  if (parts.length !== 2 || /\s/.test(text)) {
    return false;
  }
  const [local, domain] = parts;
  const dot = domain.lastIndexOf(".");
  return local !== "" && dot > 0 && dot < domain.length - 1;
}

function numberError(field: RulebookField, text: string): FieldError | null {
  const n = Number(text);
  if (!Number.isFinite(n)) {
    return "number";
  }
  if (field.type === "integer" && !Number.isInteger(n)) {
    return "integer";
  }
  if (field.minimum !== undefined && n < field.minimum) {
    return "minimum";
  }
  if (field.maximum !== undefined && n > field.maximum) {
    return "maximum";
  }
  return null;
}

function textError(field: RulebookField, text: string): FieldError | null {
  if (text === "") {
    return field.required ? "required" : null;
  }
  if (field.type === "number" || field.type === "integer") {
    return numberError(field, text);
  }
  return stringError(field, text);
}

function stringError(field: RulebookField, text: string): FieldError | null {
  if (field.enum && !field.enum.includes(text)) {
    return "enum";
  }
  if (field.minLength !== undefined && text.length < field.minLength) {
    return "minLength";
  }
  if (field.pattern && !new RegExp(field.pattern, "u").test(text)) {
    return "pattern";
  }
  if (field.format === "email" && !isEmail(text)) {
    return "email";
  }
  if (field.format === "uri" && !URI_PATTERN.test(text)) {
    return "uri";
  }
  return null;
}

function collectErrors(
  field: RulebookField,
  value: FormValue | undefined,
  locked: unknown,
  path: string,
  out: Record<string, FieldError>,
): void {
  if (isLockedValue(locked)) {
    return;
  }
  switch (field.type) {
    case "boolean":
      return;
    case "object":
      objectErrors(field, asGroup(value), locked, path, out);
      return;
    case "array":
      arrayErrors(field, asList(value), path, out);
      return;
    default: {
      const error = textError(field, asText(value));
      if (error) {
        out[path] = error;
      }
    }
  }
}

function objectErrors(
  field: RulebookField,
  group: FormGroup,
  locked: unknown,
  path: string,
  out: Record<string, FieldError>,
): void {
  const fields = activeFields(objectFields(field), field.variants, group);
  // An optional group is checked only once something in it is filled.
  if (
    !field.required &&
    Object.keys(groupClaims(fields, group, locked)).length === 0
  ) {
    return;
  }
  for (const child of fields) {
    collectErrors(
      child,
      group.values[child.key],
      lockedChild(locked, child.key),
      `${path}.${child.key}`,
      out,
    );
  }
}

function arrayErrors(
  field: RulebookField,
  items: FormValue[],
  path: string,
  out: Record<string, FieldError>,
): void {
  const min = field.minItems ?? 0;
  if (items.length < Math.max(min, field.required ? 1 : 0)) {
    out[path] = min > 0 ? "minItems" : "required";
  }
  const item = field.item;
  if (item) {
    items.forEach((value, index) => {
      collectErrors(item, value, undefined, `${path}.${index}`, out);
    });
  }
}

// Every failing field, keyed by its path ("legal_representative.0.full_name").
export function formErrors(
  fields: RulebookField[],
  group: FormGroup,
  locked: LockedClaims,
): Record<string, FieldError> {
  const out: Record<string, FieldError> = {};
  for (const field of fields) {
    collectErrors(
      field,
      group.values[field.key],
      lockedChild(locked, field.key),
      field.key,
      out,
    );
  }
  return out;
}

// The rulebook sample's value at a claim path, shown as a placeholder. In an
// array it reads the first element that has the next key.
export function samplePlaceholder(
  sample: unknown,
  path: string[],
): string | undefined {
  let node: unknown = sample;
  for (const key of path) {
    if (Array.isArray(node)) {
      node = node.find(
        (item) => typeof item === "object" && item !== null && key in item,
      );
    }
    node = lockedChild(node, key);
  }
  if (Array.isArray(node)) {
    node = node.find((item) => typeof item !== "object");
  }
  if (typeof node === "number") {
    return String(node);
  }
  if (typeof node !== "string") {
    return undefined;
  }
  return /^\d{4}-\d{2}-\d{2}T/.test(node) ? node.slice(0, DATE_LENGTH) : node;
}

// Whether a field holds anything that would be issued.
export function hasValue(
  field: RulebookField,
  value: FormValue | undefined,
): boolean {
  return (
    field.type !== "boolean" &&
    claimValue(field, value, undefined) !== undefined
  );
}

function isClaimObject(claim: unknown): claim is Record<string, unknown> {
  return typeof claim === "object" && claim !== null && !Array.isArray(claim);
}

// The variant whose fields name the most of the claim's keys.
function variantFor(
  field: RulebookField,
  claim: Record<string, unknown>,
): string {
  let best = field.variants?.[0]?.key ?? "";
  let bestHits = 0;
  for (const variant of field.variants ?? []) {
    const hits = variant.fields.filter((f) => f.key in claim).length;
    if (hits > bestHits) {
      best = variant.key;
      bestHits = hits;
    }
  }
  return best;
}

function valueFromClaim(field: RulebookField, claim: unknown): FormValue {
  if (field.type === "boolean") {
    return claim === true;
  }
  if (field.type === "object") {
    const group = asGroup(emptyValue(field));
    if (!isClaimObject(claim)) {
      return group;
    }
    group.variant = variantFor(field, claim);
    return applyClaims(
      activeFields(objectFields(field), field.variants, group),
      group,
      claim,
    );
  }
  if (field.type === "array") {
    const item = field.item;
    return Array.isArray(claim) && item
      ? claim.map((entry) => valueFromClaim(item, entry))
      : [];
  }
  return typeof claim === "string" || typeof claim === "number"
    ? String(claim)
    : "";
}

// Fills the fields that are still empty from claims already known (the
// recipient's register data), so a value the person issuing typed is never
// overwritten.
export function applyClaims(
  fields: RulebookField[],
  group: FormGroup,
  claims: Record<string, unknown>,
): FormGroup {
  const values = { ...group.values };
  for (const field of fields) {
    const claim = claims[field.key];
    if (claim === undefined) {
      continue;
    }
    const current = values[field.key];
    if (field.type === "object" && isClaimObject(claim)) {
      const sub = asGroup(current);
      const merged = {
        ...sub,
        variant: sub.variant || variantFor(field, claim),
      };
      values[field.key] = applyClaims(
        activeFields(objectFields(field), field.variants, merged),
        merged,
        claim,
      );
    } else if (!hasValue(field, current)) {
      values[field.key] = valueFromClaim(field, claim);
    }
  }
  return { values, variant: group.variant };
}
