import { DEFAULT_LOGO_PATH } from "@/lib/exam-protocol/format";

const FONT_BASE = "/fonts/exam-export";

export const FONT_FILES = {
  "Carlito-Regular.ttf": `${FONT_BASE}/Carlito-Regular.ttf`,
  "Carlito-Bold.ttf": `${FONT_BASE}/Carlito-Bold.ttf`,
  "LiberationSans-Regular.ttf": `${FONT_BASE}/LiberationSans-Regular.ttf`,
  "LiberationSans-Bold.ttf": `${FONT_BASE}/LiberationSans-Bold.ttf`,
  "LiberationSans-Italic.ttf": `${FONT_BASE}/LiberationSans-Italic.ttf`,
} as const;

export type LogoImage = {
  data: ArrayBuffer;
  type: "png" | "jpg";
  width: number;
  height: number;
};

export async function fetchBytes(url: string, init?: RequestInit) {
  const res = await fetch(url, init);
  if (!res.ok) throw new Error(`${url}: ${res.status}`);
  return res.arrayBuffer();
}

export function toBase64(buf: ArrayBuffer) {
  const bytes = new Uint8Array(buf);
  let out = "";
  for (let i = 0; i < bytes.length; i += 0x8000) {
    out += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
  }
  return btoa(out);
}

function sniffType(buf: ArrayBuffer): "png" | "jpg" | undefined {
  const b = new Uint8Array(buf.slice(0, 4));
  if (b[0] === 0x89 && b[1] === 0x50 && b[2] === 0x4e && b[3] === 0x47) {
    return "png";
  }
  if (b[0] === 0xff && b[1] === 0xd8) return "jpg";
  return undefined;
}

async function imageSize(buf: ArrayBuffer, type: string) {
  const bitmap = await createImageBitmap(
    new Blob([buf], { type: type === "png" ? "image/png" : "image/jpeg" }),
  );
  const size = { width: bitmap.width, height: bitmap.height };
  bitmap.close();
  return size;
}

async function tryLogo(url: string, init?: RequestInit) {
  const data = await fetchBytes(url, init);
  const type = sniffType(data);
  if (!type) throw new Error("unsupported logo format");
  return { data, type, ...(await imageSize(data, type)) } satisfies LogoImage;
}

export async function loadLogo(
  logoURL?: string,
): Promise<LogoImage | undefined> {
  if (logoURL) {
    try {
      return await tryLogo(logoURL, { credentials: "include" });
    } catch {}
  }
  try {
    return await tryLogo(DEFAULT_LOGO_PATH);
  } catch {
    return undefined;
  }
}
