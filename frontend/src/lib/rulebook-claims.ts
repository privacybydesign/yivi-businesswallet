// A one-line rendering of any claim value, for summaries.
export function claimSummary(value: unknown): string {
  if (value === undefined || value === null || value === "") {
    return "—";
  }
  return typeof value === "string" ? value : JSON.stringify(value);
}

// Keys a claim array's items by their content, numbering repeats, since claim
// values carry no id of their own.
export function keyedItems(items: unknown[]): { key: string; item: unknown }[] {
  const seen = new Map<string, number>();
  return items.map((item) => {
    const content = JSON.stringify(item) ?? "";
    const count = (seen.get(content) ?? 0) + 1;
    seen.set(content, count);
    return { key: `${content}#${count}`, item };
  });
}
