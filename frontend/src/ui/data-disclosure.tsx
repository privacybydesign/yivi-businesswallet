import { useId, useState } from "react";
import * as React from "react";
import { Icon } from "./icon";
import type { IconName } from "./icon";

export interface DataDisclosureItem {
  icon: IconName;
  // The attribute being shared (already translated).
  label: string;
  // Why it is shared / what it is used for (already translated).
  detail: string;
  // The reason the party asking gives for it, shown under the detail once the
  // item's info button is pressed: a lead-in such as "Why:", the text, and
  // the button's name for a screen reader (all already translated).
  reason?: { label: string; text: string; toggleLabel: string };
}

interface DataDisclosureProps {
  items: DataDisclosureItem[];
}

// DataDisclosure lists the data attributes a wallet discloses during a flow, each
// with a short explanation. Presentational only — the route supplies translated
// strings. Used to make identity read-out transparent before the user scans.
export function DataDisclosure({
  items,
}: Readonly<DataDisclosureProps>): React.JSX.Element {
  return (
    <ul className="flex flex-col gap-3">
      {items.map((item) => (
        <DataDisclosureRow key={item.label} item={item} />
      ))}
    </ul>
  );
}

// One item. Its reason folds out on a press of the info button, a real
// button: it works by touch and by keyboard, not on hover.
function DataDisclosureRow({
  item,
}: Readonly<{ item: DataDisclosureItem }>): React.JSX.Element {
  const [open, setOpen] = useState(false);
  const reasonId = useId();
  return (
    <li className="flex items-start gap-3">
      <span className="bg-highlight text-link rounded-yivi-sm flex h-8 w-8 shrink-0 items-center justify-center">
        <Icon name={item.icon} size={16} />
      </span>
      <div className="min-w-0 flex-1">
        <div className="text-ink text-[13.5px] font-semibold">{item.label}</div>
        <div className="text-ink-soft text-[12.5px] leading-snug">
          {item.detail}
        </div>
        {item.reason && (
          <div
            id={reasonId}
            hidden={!open}
            className="text-ink mt-2 text-[12.5px] leading-snug italic"
          >
            <span className="font-semibold">{item.reason.label}</span>{" "}
            {item.reason.text}
          </div>
        )}
      </div>
      {item.reason && (
        <button
          type="button"
          aria-label={item.reason.toggleLabel}
          aria-expanded={open}
          aria-controls={reasonId}
          onClick={() => setOpen((shown) => !shown)}
          className="text-link hover:bg-highlight rounded-yivi-sm flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center"
        >
          <Icon name="info" size={18} />
        </button>
      )}
    </li>
  );
}
