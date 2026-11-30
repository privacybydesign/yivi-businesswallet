import { useEffect, useId, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import * as React from "react";

export const BOX = "border-line rounded-yivi flex flex-col border";
export const SMALL_HINT = "text-ink-soft text-[12.5px]";
export const OVERLINE =
  "text-ink-soft text-[11.5px] font-bold uppercase tracking-[0.04em]";
export const LIST =
  "flex list-disc flex-col gap-1 pl-[18px] text-[13.5px] leading-5";
export const PILL =
  "bg-surface-3 text-ink rounded-full px-2 py-px text-[12px] font-semibold";

// An ⓘ that opens a short explanation on click. A click elsewhere or Escape
// closes it, so one stays open at a time.
export function InfoTip({
  label,
  align = "start",
  wide = false,
  children,
}: Readonly<{
  label: string;
  align?: "start" | "end";
  wide?: boolean;
  children: React.ReactNode;
}>): React.JSX.Element {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLSpanElement>(null);
  const id = useId();

  useEffect(() => {
    if (!open) return;
    const outside = (event: MouseEvent): void => {
      if (!root.current?.contains(event.target as Node)) setOpen(false);
    };
    const escape = (event: KeyboardEvent): void => {
      if (event.key === "Escape") setOpen(false);
    };
    document.addEventListener("mousedown", outside);
    document.addEventListener("keydown", escape);
    return () => {
      document.removeEventListener("mousedown", outside);
      document.removeEventListener("keydown", escape);
    };
  }, [open]);

  return (
    <span ref={root} className="relative inline-flex align-middle">
      <button
        type="button"
        aria-label={label}
        aria-expanded={open}
        aria-controls={open ? id : undefined}
        className={`border-link inline-flex h-5 w-5 flex-none cursor-pointer items-center justify-center rounded-full border-[1.5px] font-serif text-[12px] leading-none font-bold italic ${
          open ? "bg-link text-surface" : "bg-surface text-link"
        }`}
        onClick={(event) => {
          // Inside a label, a click would also pick its radio or checkbox.
          event.preventDefault();
          setOpen((shown) => !shown);
        }}
      >
        i
      </button>
      {open && (
        <span
          id={id}
          role="note"
          className={`bg-surface border-line-strong text-ink absolute top-[26px] z-20 flex flex-col gap-1 rounded-lg border px-3 py-2.5 text-left text-[13px] leading-[19px] font-normal tracking-normal normal-case not-italic shadow-lg ${
            wide ? "w-[min(380px,80vw)]" : "w-[min(300px,80vw)]"
          } ${align === "end" ? "-right-1.5" : "-left-2.5"}`}
        >
          {children}
        </span>
      )}
    </span>
  );
}

export interface NoticeView {
  text: string;
  action?: { label: string; run: () => void };
}

// What a choice switched off, with a way back where there is one.
export function Notices({
  notices,
}: Readonly<{ notices: readonly NoticeView[] }>): React.JSX.Element | null {
  if (notices.length === 0) return null;
  return (
    <div className="flex flex-col gap-2">
      {notices.map((notice) => (
        <div
          key={notice.text}
          role="status"
          className="bg-warning-bg text-warning-fg border-warning/40 rounded-yivi flex flex-wrap items-center justify-between gap-x-3.5 gap-y-2 border px-3.5 py-2.5 text-[13.5px] leading-5"
        >
          <span>{notice.text}</span>
          {notice.action && (
            <button
              type="button"
              className="border-warning/40 bg-surface text-warning-fg h-8 cursor-pointer rounded-lg border px-3 font-semibold"
              onClick={notice.action.run}
            >
              {notice.action.label}
            </button>
          )}
        </div>
      ))}
    </div>
  );
}

// One part of the review: a title, the button that changes it, its summary
// and, when it opens in place, its settings.
export function ReviewSection({
  id,
  title,
  onChange,
  open,
  strong = false,
  hint,
  editor,
  children,
}: Readonly<{
  id?: string;
  title: string;
  onChange?: () => void;
  // Set when the section opens in place: whether it is open.
  open?: boolean;
  strong?: boolean;
  hint?: string;
  editor?: React.ReactNode;
  children: React.ReactNode;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const key = "identityProofingFlows.wizard.review" as const;
  return (
    <section
      id={id}
      aria-label={title}
      className={`rounded-yivi flex scroll-mt-4 flex-col ${
        strong ? "border-ink border-[1.5px]" : "border-line border"
      }`}
    >
      <div className="bg-surface-2 rounded-t-yivi flex flex-wrap items-start justify-between gap-2.5 px-4 py-3.5">
        <span className="flex flex-col gap-0.5">
          <h3 className="text-[16px] font-bold">{title}</h3>
          {hint && <span className="text-ink-soft text-[13px]">{hint}</span>}
        </span>
        {onChange && (
          <button
            type="button"
            aria-label={t(`${key}.changeLabel`, { part: title })}
            aria-expanded={open}
            className="border-line-strong bg-surface text-ink hover:bg-surface-3 h-9 cursor-pointer rounded-lg border px-3.5 font-semibold"
            onClick={onChange}
          >
            {open ? t(`${key}.done`) : t(`${key}.change`)}
          </button>
        )}
      </div>
      {children}
      {open && editor && (
        <div className="border-line bg-surface rounded-b-yivi flex flex-col gap-3.5 border-t p-4">
          {editor}
        </div>
      )}
    </section>
  );
}
