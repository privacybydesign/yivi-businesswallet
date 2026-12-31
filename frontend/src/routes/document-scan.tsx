import { useCallback, useEffect, useRef, useState } from "react";
import { useParams } from "react-router";
import { useTranslation } from "react-i18next";
import * as React from "react";
import {
  useOwnDocumentScanQuery,
  useUploadOwnDocumentScanMutation,
} from "../api/identity-proofing.queries";
import type { OwnDocumentScan } from "../api/identity-proofing";
import { showLanguage } from "../i18n";
import { errorCode } from "../lib/api-error";
import { embedderOrigin } from "../lib/hosted-completion";
import {
  SCAN_PHOTO_QUALITY,
  SCAN_PHOTO_TYPE,
  dataUrlBase64,
  fitWithin,
  ownScanMessage,
  scanPageLanguage,
} from "../lib/own-document-scan";
import { Button } from "../ui";

const HINT = "text-ink-soft text-[13px] leading-[19px]";
const ERROR = "text-error text-[13px] leading-[19px]";

// The backend's answer for a scan that is unknown or has expired.
const SCAN_NOT_FOUND = "document_scan_not_found";
const SCAN_OVER = "document_scan_over";
const PROBLEM_NO_DOCUMENT = "no_document";

// The rear camera at a resolution the reader reads small print at.
const CAMERA: MediaStreamConstraints = {
  audio: false,
  video: {
    facingMode: { ideal: "environment" },
    width: { ideal: 1920 },
    height: { ideal: 1080 },
  },
};

// source drawn on a canvas within the upload's size, as a JPEG in Base64.
function photoOf(
  source: CanvasImageSource,
  width: number,
  height: number,
): string {
  const size = fitWithin(width, height);
  const canvas = document.createElement("canvas");
  canvas.width = size.width;
  canvas.height = size.height;
  canvas.getContext("2d")?.drawImage(source, 0, 0, size.width, size.height);
  return dataUrlBase64(canvas.toDataURL(SCAN_PHOTO_TYPE, SCAN_PHOTO_QUALITY));
}

// Whether the browser gives pages a camera at all: not on plain http.
function cameraSupported(): boolean {
  return (navigator.mediaDevices as MediaDevices | undefined) !== undefined;
}

// The camera's stream on the video element, stopped when the page leaves or
// on is false; failed when the browser gives none.
function useCamera(
  video: React.RefObject<HTMLVideoElement | null>,
  on: boolean,
): { ready: boolean; failed: boolean } {
  const [ready, setReady] = useState(false);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    if (!on) return;
    let stream: MediaStream | undefined;
    let left = false;
    const element = video.current;
    if (!cameraSupported()) return;
    navigator.mediaDevices
      .getUserMedia(CAMERA)
      .then(async (got) => {
        if (left) {
          got.getTracks().forEach((track) => track.stop());
          return;
        }
        stream = got;
        if (!element) return;
        element.srcObject = got;
        await element.play();
        setReady(true);
      })
      .catch(() => setFailed(true));
    return () => {
      left = true;
      stream?.getTracks().forEach((track) => track.stop());
      if (element) element.srcObject = null;
      setReady(false);
    };
  }, [video, on]);
  return { ready, failed: failed || !cameraSupported() };
}

// What went wrong with the last upload, as its text's key.
function problemKey(error: Error | null, last: OwnDocumentScan | undefined) {
  if (error) {
    const code = errorCode(error);
    return code === SCAN_NOT_FOUND || code === SCAN_OVER
      ? "ownDocumentScan.notFound"
      : "ownDocumentScan.error";
  }
  return last?.problem === PROBLEM_NO_DOCUMENT
    ? "ownDocumentScan.noDocument"
    : undefined;
}

// Takes one photo, with the camera or from a file, unless one is being read.
function ScanCapture({
  reading,
  onPhoto,
}: Readonly<{
  reading: boolean;
  onPhoto: (photo: string) => void;
}>): React.JSX.Element {
  const { t } = useTranslation();
  const video = useRef<HTMLVideoElement>(null);
  const file = useRef<HTMLInputElement>(null);
  const camera = useCamera(video, !reading);

  function take(): void {
    const element = video.current;
    if (!element || element.videoWidth === 0) return;
    onPhoto(photoOf(element, element.videoWidth, element.videoHeight));
  }

  async function pick(
    event: React.ChangeEvent<HTMLInputElement>,
  ): Promise<void> {
    const chosen = event.target.files?.[0];
    event.target.value = "";
    if (!chosen) return;
    const bitmap = await createImageBitmap(chosen);
    onPhoto(photoOf(bitmap, bitmap.width, bitmap.height));
    bitmap.close();
  }

  return (
    <>
      {reading ? (
        <output className={`${HINT} flex items-center gap-2`}>
          <span
            aria-hidden="true"
            className="text-ink h-5 w-5 animate-spin rounded-full border-2 border-current border-t-transparent"
          />
          {t("ownDocumentScan.reading")}
        </output>
      ) : (
        <>
          {camera.failed ? (
            <p className={HINT}>{t("ownDocumentScan.noCamera")}</p>
          ) : (
            <div className="rounded-yivi relative w-full max-w-[520px] overflow-hidden bg-black">
              <video
                ref={video}
                muted
                playsInline
                aria-label={t("ownDocumentScan.video")}
                className="aspect-video w-full object-cover"
              />
              <span
                aria-hidden="true"
                className="pointer-events-none absolute inset-[7%] rounded-xl border-2 border-white/80"
              />
            </div>
          )}
          <div className="flex flex-wrap items-center justify-center gap-2.5">
            {!camera.failed && (
              <Button size="lg" disabled={!camera.ready} onClick={take}>
                {t("ownDocumentScan.take")}
              </Button>
            )}
            <Button
              variant={camera.failed ? "primary" : "secondary"}
              size="lg"
              onClick={() => file.current?.click()}
            >
              {t(
                camera.failed
                  ? "ownDocumentScan.uploadOnly"
                  : "ownDocumentScan.upload",
              )}
            </Button>
            <input
              ref={file}
              type="file"
              accept="image/*"
              capture="environment"
              hidden
              data-own-document-scan-file=""
              onChange={(event) => void pick(event)}
            />
          </div>
        </>
      )}
    </>
  );
}

// The wallet's own document scan page, with Regula DocReader: a verify page
// embeds it in a frame, as it embeds CM.com's. It photographs the document's
// front and, when the backend asks, its other side, and posts its parent how
// the scan ended.
export default function DocumentScan(): React.JSX.Element {
  const { id = "" } = useParams();
  const { t } = useTranslation();
  const scan = useOwnDocumentScanQuery(id);
  const upload = useUploadOwnDocumentScanMutation(id);
  const { mutate: send } = upload;
  // The front, kept while the other side is taken: both are read together.
  const [front, setFront] = useState<string>();
  const [last, setLast] = useState<OwnDocumentScan>();
  const current = last ?? scan.data;
  const state = current?.state;

  const locale = scan.data?.locale;
  useEffect(() => {
    if (locale !== undefined) void showLanguage(scanPageLanguage(locale));
  }, [locale]);

  // Told once per outcome: the parent hands a completed scan on, and offers
  // another after a failed one.
  const resultId = current?.resultId;
  useEffect(() => {
    if (state === undefined) return;
    const message = ownScanMessage(id, { state, resultId });
    // The embedding page's own origin: the wallet can be reached under more
    // than one host name.
    const origin = embedderOrigin();
    if (message && origin && window.parent !== window) {
      window.parent.postMessage(message, origin);
    }
  }, [id, state, resultId]);

  const submit = useCallback(
    (photo: string): void => {
      const photos =
        front === undefined ? { front: photo } : { front, back: photo };
      send(photos, {
        onSuccess: (answer) => {
          setLast(answer);
          if (answer.needsOtherSide) setFront(photo);
        },
      });
    },
    [front, send],
  );

  const problem = problemKey(upload.error, last);

  let body: React.JSX.Element;
  if (scan.isPending) {
    body = <output className={HINT}>{t("ownDocumentScan.loading")}</output>;
  } else if (scan.isError || state === undefined) {
    body = (
      <p role="alert" className={ERROR}>
        {t("ownDocumentScan.notFound")}
      </p>
    );
  } else if (state === "completed") {
    body = <output className={HINT}>{t("ownDocumentScan.done")}</output>;
  } else if (state === "failed") {
    body = (
      <p role="alert" className={ERROR}>
        {t("ownDocumentScan.failed")}
      </p>
    );
  } else {
    const back = front !== undefined;
    body = (
      <>
        <p className="text-ink text-[12px] font-bold tracking-wide uppercase">
          {t(back ? "ownDocumentScan.stepBack" : "ownDocumentScan.stepFront")}
        </p>
        <p className={HINT}>
          {t(back ? "ownDocumentScan.back" : "ownDocumentScan.front")}
        </p>
        {problem && (
          <p role="alert" className={ERROR}>
            {t(problem)}
          </p>
        )}
        <ScanCapture reading={upload.isPending} onPhoto={submit} />
      </>
    );
  }

  return (
    <main className="bg-surface flex min-h-screen flex-col items-center justify-center gap-3.5 p-5 text-center">
      <h1 className="font-display text-ink text-[18px] font-bold">
        {t("ownDocumentScan.title")}
      </h1>
      {body}
    </main>
  );
}
