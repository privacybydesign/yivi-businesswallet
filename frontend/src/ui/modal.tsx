import { useEffect, useRef } from "react";
import type { ReactNode } from "react";
import { modalDismissal } from "../lib/modal-dismiss";
import { Icon } from "./icon";

// Selector for the elements a keyboard user can Tab between inside the dialog.
const FOCUSABLE =
  'a[href], button:not([disabled]), textarea:not([disabled]), input:not([disabled]), select:not([disabled]), [tabindex]:not([tabindex="-1"])';

interface ModalProps {
  title: string;
  // Accessible label for the close control (translated by the caller).
  closeLabel: string;
  onClose: () => void;
  children: ReactNode;
  footer?: ReactNode;
  // Widens the dialog for multi-column content such as the issue wizard.
  wide?: boolean;
  // Widens the dialog to show a photo large.
  photo?: boolean;
  // False keeps the dialog open on a click outside it and on Escape: only its
  // own controls close it (a one-time secret must not vanish by a stray click).
  dismissible?: boolean;
}

export function Modal({
  title,
  closeLabel,
  onClose,
  children,
  footer,
  wide = false,
  photo = false,
  dismissible = true,
}: Readonly<ModalProps>): React.JSX.Element {
  const overlayRef = useRef<HTMLDivElement>(null);
  const dialogRef = useRef<HTMLDivElement>(null);
  const dismiss = modalDismissal({ dismissible, onClose });

  // Move focus into the dialog on open and restore it to the trigger on close.
  useEffect(() => {
    const previouslyFocused = document.activeElement as HTMLElement | null;
    const dialog = dialogRef.current;
    const first = dialog?.querySelector<HTMLElement>(FOCUSABLE);
    (first ?? dialog)?.focus();
    return () => previouslyFocused?.focus?.();
  }, []);

  // A click on the overlay itself, not on the dialog inside it, closes.
  useEffect(() => {
    const onClick = (event: MouseEvent): void => {
      if (event.target === overlayRef.current) {
        dismiss?.();
      }
    };
    document.addEventListener("click", onClick);
    return () => document.removeEventListener("click", onClick);
  }, [dismiss]);

  // Escape closes; Tab is trapped inside the dialog.
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent): void => {
      if (event.key === "Escape") {
        dismiss?.();
        return;
      }
      const dialog = dialogRef.current;
      if (event.key !== "Tab" || !dialog) {
        return;
      }
      const items = dialog.querySelectorAll<HTMLElement>(FOCUSABLE);
      if (items.length === 0) {
        event.preventDefault();
        dialog.focus();
        return;
      }
      const first = items[0];
      const last = items[items.length - 1];
      const active = document.activeElement;
      if (event.shiftKey && (active === first || active === dialog)) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && active === last) {
        event.preventDefault();
        first.focus();
      }
    };
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [dismiss]);

  return (
    <div
      ref={overlayRef}
      className="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-black/40 p-6"
    >
      <div
        ref={dialogRef}
        role="dialog"
        aria-modal="true"
        aria-label={title}
        tabIndex={-1}
        className={[
          // text-ink: a modal opened from the top bar would take its light text.
          "rounded-card bg-surface text-ink shadow-card my-8 flex w-full flex-col border",
          "border-line",
          photo && "max-w-5xl",
          !photo && (wide ? "max-w-2xl" : "max-w-lg"),
        ]
          .filter(Boolean)
          .join(" ")}
      >
        <div className="border-line flex items-center justify-between gap-4 border-b px-5 py-3.5">
          <h2 className="text-ink min-w-0 text-[16px] font-bold wrap-anywhere">
            {title}
          </h2>
          <button
            type="button"
            onClick={onClose}
            aria-label={closeLabel}
            className="text-ink-soft hover:text-ink transition-colors"
          >
            <Icon name="close" size={18} />
          </button>
        </div>
        <div className="flex-1 overflow-y-auto px-5 py-4">{children}</div>
        {footer && (
          <div className="border-line flex flex-wrap items-center justify-end gap-2 border-t px-5 py-3.5">
            {footer}
          </div>
        )}
      </div>
    </div>
  );
}
