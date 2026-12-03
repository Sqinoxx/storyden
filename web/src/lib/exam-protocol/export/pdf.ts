import type { Content, TDocumentDefinitions } from "pdfmake/interfaces";

import { FONT_FILES, LogoImage, fetchBytes, toBase64 } from "./assets";
import { LOGO, PAGE, TYPE } from "./layout";
import { ExportModel } from "./model";

export function buildPdfDefinition(
  model: ExportModel,
  logo?: LogoImage,
): TDocumentDefinitions {
  const logoHeight = logo ? (LOGO.size * logo.height) / logo.width : 0;

  const content: Content[] = model.pages.map((page, index) => ({
    stack: [
      {
        text: [page.heading, "\n", page.subject],
        font: "Carlito",
        bold: true,
        fontSize: TYPE.heading,
        alignment: "center",
        margin: [0, 0, 0, TYPE.blockGap * 2.2],
      },
      ...page.blocks.map(
        (b): Content => ({
          stack: [
            {
              text: [
                { text: b.label, bold: true },
                ...(b.hint ? [{ text: ` ${b.hint}` }] : []),
              ],
            },
            { text: b.value, italics: b.italic },
          ],
          margin: [0, 0, 0, TYPE.blockGap],
        }),
      ),
    ],
    pageBreak: index === 0 ? undefined : "before",
  }));

  return {
    pageSize: "A4",
    pageMargins: [
      PAGE.marginLeft,
      PAGE.marginTop,
      PAGE.marginRight,
      PAGE.marginBottom,
    ],
    info: { title: model.title },
    defaultStyle: {
      font: "LiberationSans",
      fontSize: TYPE.body,
      lineHeight: 1.05,
    },
    images: logo
      ? {
          logo: `data:image/${logo.type === "png" ? "png" : "jpeg"};base64,${toBase64(logo.data)}`,
        }
      : undefined,
    background: logo
      ? () => ({
          image: "logo",
          width: LOGO.size,
          height: logoHeight,
          absolutePosition: {
            x: PAGE.width - LOGO.right - LOGO.size,
            y: LOGO.top,
          },
        })
      : undefined,
    footer: () => ({
      text: model.footer,
      font: "Carlito",
      fontSize: TYPE.footer,
      alignment: "center",
      margin: [0, PAGE.footerOffset, 0, 0],
    }),
    content,
  };
}

let fontsReady: Promise<void> | undefined;

type PdfMake = typeof import("pdfmake/build/pdfmake");

async function loadPdfMake(): Promise<PdfMake> {
  const mod = await import("pdfmake/build/pdfmake");
  return (mod as unknown as { default?: PdfMake }).default ?? mod;
}

async function registerFonts(pdfMake: PdfMake) {
  const entries = await Promise.all(
    Object.entries(FONT_FILES).map(
      async ([name, url]) => [name, toBase64(await fetchBytes(url))] as const,
    ),
  );
  pdfMake.addVirtualFileSystem(Object.fromEntries(entries));
  pdfMake.addFonts({
    Carlito: {
      normal: "Carlito-Regular.ttf",
      bold: "Carlito-Bold.ttf",
      italics: "Carlito-Regular.ttf",
      bolditalics: "Carlito-Bold.ttf",
    },
    LiberationSans: {
      normal: "LiberationSans-Regular.ttf",
      bold: "LiberationSans-Bold.ttf",
      italics: "LiberationSans-Italic.ttf",
      bolditalics: "LiberationSans-Bold.ttf",
    },
  });
}

export async function renderPdf(model: ExportModel, logo?: LogoImage) {
  const pdfMake = await loadPdfMake();
  fontsReady ??= registerFonts(pdfMake).catch((e) => {
    fontsReady = undefined;
    throw e;
  });
  await fontsReady;

  return pdfMake.createPdf(buildPdfDefinition(model, logo)).getBlob();
}
