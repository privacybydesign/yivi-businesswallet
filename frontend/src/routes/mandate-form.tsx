import { cloneElement } from "react";
import * as React from "react";

// Form pieces shared by the mandate register's dialogs.
export const FIELD_LABEL = "text-ink-soft text-[12px] font-semibold";
// Field labels one control and links its hint and error to it, the way
// attestations-fields.tsx does: role="alert" only fires on first render, so the
// association is what makes the message reachable again on a later focus.
export function Field({
  id,
  label,
  hint,
  error,
  children,
}: Readonly<{
  id: string;
  label: string;
  hint?: string;
  error?: string;
  children: React.ReactElement<{
    "aria-describedby"?: string;
    "aria-invalid"?: boolean;
  }>;
}>): React.JSX.Element {
  const hintId = `${id}-hint`;
  const errorId = `${id}-error`;
  const describedBy = [hint ? hintId : "", error ? errorId : ""]
    .filter((part) => part !== "")
    .join(" ");
  return (
    <div className="flex flex-col gap-1">
      <label htmlFor={id} className={FIELD_LABEL}>
        {label}
      </label>
      {cloneElement(children, {
        "aria-describedby": describedBy === "" ? undefined : describedBy,
        "aria-invalid": error ? true : undefined,
      })}
      {hint && (
        <span id={hintId} className="text-muted text-[12px]">
          {hint}
        </span>
      )}
      {error && (
        <span id={errorId} role="alert" className="text-error text-[12px]">
          {error}
        </span>
      )}
    </div>
  );
}
