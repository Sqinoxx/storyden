import { isIOS, isStandalone } from "@/utils/platform";

const REVOKE_AFTER_MS = 60_000;

export function clickDownloadLink(href: string, filename: string) {
  const link = document.createElement("a");
  link.href = href;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
}

export function saveBlob(blob: Blob, filename: string) {
  const saved = isIOS()
    ? new Blob([blob], { type: "application/octet-stream" })
    : blob;
  const url = URL.createObjectURL(saved);
  clickDownloadLink(url, filename);
  setTimeout(() => URL.revokeObjectURL(url), REVOKE_AFTER_MS);
}

export type ActiveDownload = {
  id: string;
  url: string;
  filename: string;
  percent?: number;
  done?: boolean;
  cancelled?: boolean;
  file?: File;
};

const DONE_VISIBLE_MS = 2400;
const CANCEL_VISIBLE_MS = 250;

const NONE: readonly ActiveDownload[] = [];

let downloads = NONE;
let sequence = 0;
const listeners = new Set<() => void>();
const controllers = new Map<string, AbortController>();

function publish(next: readonly ActiveDownload[]) {
  downloads = next;
  listeners.forEach((listener) => listener());
}

function update(id: string, patch: Partial<ActiveDownload>) {
  publish(downloads.map((d) => (d.id === id ? { ...d, ...patch } : d)));
}

function remove(id: string) {
  publish(downloads.filter((d) => d.id !== id));
}

export function subscribeDownloads(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export const getDownloads = () => downloads;

export const getServerDownloads = () => NONE;

export function startDownload(url: string, filename: string) {
  const running = downloads.find(
    (d) => d.url === url && !d.done && !d.cancelled,
  );
  if (running && !running.file) return;
  if (running) finishDownload(running.id, false);

  const id = `download-${++sequence}`;
  const controller = new AbortController();
  controllers.set(id, controller);
  publish([...downloads, { id, url, filename }]);
  return { id, signal: controller.signal };
}

export function cancelDownload(id: string) {
  const controller = controllers.get(id);
  if (!controller) return;

  controllers.delete(id);
  controller.abort();
  update(id, { cancelled: true });
  setTimeout(() => remove(id), CANCEL_VISIBLE_MS);
}

export function finishDownload(id: string, succeeded: boolean) {
  if (!controllers.delete(id)) return;
  if (!succeeded) return remove(id);

  update(id, { done: true });
  setTimeout(() => remove(id), DONE_VISIBLE_MS);
}

export async function deliverDownload(
  id: string,
  blob: Blob,
  filename: string,
) {
  const file = new File([blob], filename, { type: blob.type });

  if (isIOS() && isStandalone() && navigator.canShare?.({ files: [file] })) {
    return shareDownload(id, file);
  }

  saveBlob(blob, filename);
  finishDownload(id, true);
}

export async function shareDownload(id: string, file: File) {
  try {
    await navigator.share({ files: [file] });
    finishDownload(id, true);
  } catch (error) {
    const reason = (error as Error).name;

    if (reason === "NotAllowedError" || reason === "InvalidStateError") {
      update(id, { file });
    } else if (reason === "AbortError") {
      finishDownload(id, false);
    } else {
      saveBlob(file, file.name);
      finishDownload(id, true);
    }
  }
}

export async function readDownload(
  res: Response,
  id: string,
  expectedSize?: number,
): Promise<Blob> {
  const total = Number(res.headers.get("Content-Length")) || expectedSize;
  if (!res.body || !total) return res.blob();

  let loaded = 0;
  let reported: number | undefined;

  const counter = new TransformStream<Uint8Array, Uint8Array>({
    transform(chunk, controller) {
      loaded += chunk.byteLength;
      const percent = Math.min(99, Math.floor((loaded / total) * 100));
      if (percent !== reported && controllers.has(id)) {
        reported = percent;
        update(id, { percent });
      }
      controller.enqueue(chunk);
    },
  });

  return new Response(res.body.pipeThrough(counter), {
    headers: res.headers,
  }).blob();
}
