import { API_ADDRESS } from "@/config";
import { trackUsage } from "@/lib/usage/usage";
import { finishDownload, readDownload, startDownload } from "@/utils/downloads";

/**
 * With a downloadName, the API names the file that way in Content-Disposition,
 * so a browser's own PDF viewer saves it under the same name as downloadAsset.
 */
export function getAssetURL(filename?: string, downloadName?: string) {
  if (!filename) return "";
  if (filename.startsWith("http://") || filename.startsWith("https://")) {
    return rebaseAssetURL(filename);
  }
  const prefix = filename.startsWith("/") ? "" : "/";
  const url = `${API_ADDRESS}${prefix}${filename}`;
  if (!downloadName) return url;

  const separator = url.includes("?") ? "&" : "?";
  return `${url}${separator}filename=${encodeURIComponent(downloadName)}`;
}

export function getAssetThumbnailURL(url: string, width: number) {
  if (!url.includes(ASSET_PATH_PREFIX)) return url;
  const separator = url.includes("?") ? "&" : "?";
  return `${url}${separator}width=${width}`;
}

export function getAssetThumbnailSrcSet(url: string) {
  if (!url.includes(ASSET_PATH_PREFIX)) return undefined;
  return [320, 640]
    .map((w) => `${getAssetThumbnailURL(url, w)} ${w}w`)
    .join(", ");
}

export function getAssetPreviewPDFURL(url: string) {
  if (!url) return "";
  const separator = url.includes("?") ? "&" : "?";
  return `${url}${separator}format=pdf`;
}

const ASSET_PATH_PREFIX = "/api/assets/";

/**
 * Post bodies store asset links as absolute URLs on whatever address the API had
 * at upload time, so links from before a domain move point at the old host.
 * Going through its redirect makes the request cross-site, which can drop the
 * session cookie and always breaks credentialed fetches.
 */
export function rebaseAssetURL(url: string): string {
  if (!/^https?:\/\//i.test(url)) return url;

  let parsed: URL;
  try {
    parsed = new URL(url);
  } catch {
    return url;
  }

  if (!parsed.pathname.startsWith(ASSET_PATH_PREFIX)) return url;

  return `${API_ADDRESS}${parsed.pathname}${parsed.search}${parsed.hash}`;
}

/**
 * Removes internal random prefixes (such as 20-character xid prefixes e.g. "d9n2uhh3fmss73bsumm0-" or "d9ihuvuqbbt08i08p1j0_")
 * and formats file extensions for display (e.g. "-pdf" -> ".pdf").
 */
export function getCleanFilename(filename?: string): string {
  if (!filename) return "";

  let clean = filename.trim();

  // Strip query/hash params and any leading path components
  clean = (clean.split("?")[0] ?? "").split("#")[0] ?? clean;
  clean = clean.split("/").pop() ?? clean;

  // If the filename ends with a hyphenated extension like "-pdf", "-docx", etc., convert the last hyphen to a dot
  // (e.g. "belegungen-drucken-5-1-pdf" -> "belegungen-drucken-5-1.pdf")
  clean = clean.replace(/-([a-zA-Z0-9]{1,6})$/, ".$1");

  // Repeatedly remove random ID / xid / hex prefixes (e.g. 20-32 alphanumeric chars or UUIDs followed by -, _, or .)
  let prev = "";
  while (clean !== prev) {
    prev = clean;
    clean = clean.replace(
      /^([a-z0-9]{20,32}|[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})[-_.]/i,
      "",
    );
  }

  // Convert hyphens to spaces for slugified filenames that lack spaces (e.g. "belegungen-drucken-1.pdf" -> "belegungen drucken 1.pdf")
  if (!clean.includes(" ")) {
    const extIndex = clean.lastIndexOf(".");
    const base = extIndex !== -1 ? clean.slice(0, extIndex) : clean;
    const ext = extIndex !== -1 ? clean.slice(extIndex) : "";
    clean = base.replace(/-/g, " ") + ext;
  }

  if (!clean) return filename;
  if (clean.startsWith(".")) return `file${clean}`;

  return clean;
}

/**
 * Normalizes an asset path or URL to its unique filename identifier.
 * E.g. "/api/assets/d9n2uhh3fmss73bsumm0-foo-pdf" -> "d9n2uhh3fmss73bsumm0-foo-pdf"
 * "assets/d9n2uhh3fmss73bsumm0-foo-pdf" -> "d9n2uhh3fmss73bsumm0-foo-pdf"
 */
export function normalizeAssetPath(pathOrUrl?: string | null): string {
  if (!pathOrUrl) return "";
  let clean = pathOrUrl.trim();
  try {
    if (clean.startsWith("http://") || clean.startsWith("https://")) {
      clean = new URL(clean).pathname;
    }
  } catch {}
  clean = (clean.split("?")[0] ?? "").split("#")[0] ?? "";
  clean = clean.replace(/^\/+/, "");
  clean = clean.replace(/^api\/assets\//, "").replace(/^assets\//, "");
  return clean.toLowerCase();
}

/**
 * Normalizes a filename for fuzzy identity matching across raw/slugified and clean display versions.
 * E.g. "wacker-standortunterweisung-pdf" -> "wackerstandortunterweisungpdf"
 * "Wacker Standortunterweisung.pdf" -> "wackerstandortunterweisungpdf"
 */
export function normalizeFilename(name?: string | null): string {
  if (!name) return "";
  const clean = getCleanFilename(name).toLowerCase();
  return clean.replace(/[^a-z0-9]/g, "");
}

function decodeHTMLEntities(value: string): string {
  return value.replace(
    /&(#x[0-9a-f]+|#[0-9]+|amp|lt|gt|quot|apos|nbsp);/gi,
    (entity, code: string) => {
      const lower = code.toLowerCase();
      if (lower.startsWith("#x")) {
        return String.fromCodePoint(parseInt(lower.slice(2), 16));
      }
      if (lower.startsWith("#")) {
        return String.fromCodePoint(parseInt(lower.slice(1), 10));
      }
      const named: Record<string, string> = {
        amp: "&",
        lt: "<",
        gt: ">",
        quot: '"',
        apos: "'",
        nbsp: " ",
      };
      return named[lower] ?? entity;
    },
  );
}

function readAttribute(attrs: string, name: string): string | undefined {
  const match = new RegExp(
    `\\s${name}\\s*=\\s*(?:"([^"]*)"|'([^']*)'|([^\\s"'>]+))`,
    "i",
  ).exec(` ${attrs}`);
  if (!match) return undefined;
  return decodeHTMLEntities(match[1] ?? match[2] ?? match[3] ?? "");
}

export type BodyAttachmentRef = { href: string; filename: string };

/**
 * Must not depend on DOMParser: it runs during server rendering too, and a
 * server/client disagreement leaves orphaned, non-interactive markup behind.
 */
export function extractBodyAttachmentRefs(body?: string): BodyAttachmentRef[] {
  if (!body) return [];

  const refs: BodyAttachmentRef[] = [];
  const tagRegex = /<(a|span|div)\b([^>]*)>([\s\S]*?)<\/\1>/gi;
  let match: RegExpExecArray | null;
  while ((match = tagRegex.exec(body)) !== null) {
    const tag = (match[1] ?? "").toLowerCase();
    const attrs = match[2] ?? "";

    if (
      tag !== "a" &&
      readAttribute(attrs, "data-type") !== "file-attachment"
    ) {
      continue;
    }

    const href = readAttribute(attrs, "href") || readAttribute(attrs, "src");
    if (!href) continue;

    const text = decodeHTMLEntities(
      (match[3] ?? "").replace(/<[^>]+>/g, ""),
    ).trim();
    const filename =
      readAttribute(attrs, "data-filename") ||
      readAttribute(attrs, "download") ||
      text ||
      href.split("/").pop() ||
      "";

    refs.push({ href, filename });
  }
  return refs;
}

export function isAssetEmbeddedInBody(
  asset: { id?: string; path?: string; filename?: string },
  refs: BodyAttachmentRef[],
): boolean {
  const normP = normalizeAssetPath(asset.path ?? asset.id);
  const normN = normalizeFilename(asset.filename);
  const cleanN = getCleanFilename(asset.filename).toLowerCase();
  const id = asset.id?.toLowerCase();

  return refs.some(({ href, filename }) => {
    const elNormP = normalizeAssetPath(href);
    const elNormN = normalizeFilename(filename);
    const elCleanN = getCleanFilename(filename).toLowerCase();

    const pathMatch =
      !!normP &&
      !!elNormP &&
      (normP === elNormP || (!!id && href.toLowerCase().includes(id)));
    const nameMatch =
      (!!normN && !!elNormN && normN === elNormN) ||
      (!!cleanN && !!elCleanN && cleanN === elCleanN);

    return pathMatch || nameMatch;
  });
}

/**
 * Fallback used only while the admin-configurable upload limit (see
 * useMaxUploadSizeBytes in @/lib/settings/uploads) hasn't loaded yet, or if
 * the server omits it. Mirrors the backend's MAX_UPLOAD_SIZE_MB default.
 */
export const MAX_ASSET_UPLOAD_BYTES = 50 * 1024 * 1024;

export function escapeHTML(value: string): string {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

/**
 * Builds the editor markup for an uploaded attachment. Filenames are user
 * controlled and end up inside both attribute values and element text, so every
 * interpolation has to be escaped — an unescaped one lets a crafted filename
 * break out of the attribute and inject markup into the post body.
 */
export function buildAttachmentMarkup(assetPath: string, file: File): string {
  const url = escapeHTML(getAssetURL(assetPath));
  const name = escapeHTML(file.name);

  if (/^image\//i.test(file.type)) {
    return `<img src="${url}" alt="${name}" />`;
  }

  return `<a href="${url}" data-type="file-attachment" data-filename="${name}" download="${name}">${name}</a>`;
}

/**
 * Downloads an asset without opening a blank tab.
 *
 * Credentials are included because getAssetURL points at API_ADDRESS, which is a
 * different origin in any non-fullstack deployment — without them the session
 * cookie is dropped and private assets 401. Revoking the object URL is deferred
 * by a tick because Firefox and Safari abort a download whose blob URL is
 * revoked in the same task as the click.
 */
export async function downloadAsset(
  url: string,
  filename: string,
  expectedSize?: number,
) {
  const download = startDownload(url, filename);
  if (!download) return;
  const { id, signal } = download;

  trackUsage({ t: "file_download", p: window.location.pathname, u: url });

  const click = (href: string) => {
    const link = document.createElement("a");
    link.href = href;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    link.remove();
  };

  let succeeded = false;
  try {
    const res = await fetch(url, { credentials: "include", signal });
    if (!res.ok) throw new Error(`Download failed with status ${res.status}`);

    const blob = await readDownload(res, id, expectedSize);
    if (signal.aborted) return;

    const blobUrl = URL.createObjectURL(blob);
    click(blobUrl);
    succeeded = true;
    setTimeout(() => URL.revokeObjectURL(blobUrl), 0);
  } catch {
    if (!signal.aborted) click(url);
  } finally {
    finishDownload(id, succeeded);
  }
}
