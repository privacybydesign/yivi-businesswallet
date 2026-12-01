import { requestBlob } from "./http";

// Building the bundle reads every section, the identity results among them, so
// it can take far longer than an ordinary request.
const EXPORT_TIMEOUT_MS = 10 * 60_000;

// downloadOrgExport fetches the organisation's data-portability bundle and
// triggers a browser save, using the server-suggested filename.
export async function downloadOrgExport(slug: string): Promise<void> {
  const { blob, filename } = await requestBlob(
    `/api/v1/orgs/${encodeURIComponent(slug)}/export`,
    { timeoutMs: EXPORT_TIMEOUT_MS },
  );
  const objectUrl = URL.createObjectURL(blob);
  try {
    const link = document.createElement("a");
    link.href = objectUrl;
    link.download = filename ?? `${slug}-export.zip`;
    document.body.appendChild(link);
    link.click();
    link.remove();
  } finally {
    URL.revokeObjectURL(objectUrl);
  }
}
