import type { ParagraphChild } from "docx";

import { LogoImage } from "./assets";
import { LOGO, PAGE, TYPE } from "./layout";
import { ExportModel } from "./model";

const TWIP = 20;
const EMU = 12700;
const PX = 96 / 72;
const BODY_FONT = "Arial";
const HEADING_FONT = "Calibri";

export async function renderDocx(model: ExportModel, logo?: LogoImage) {
  const {
    AlignmentType,
    Document,
    Footer,
    Header,
    HorizontalPositionRelativeFrom,
    ImageRun,
    Packer,
    Paragraph,
    TextRun,
    TextWrappingType,
    VerticalPositionRelativeFrom,
  } = await import("docx");

  function lines(text: string, opts: { italics?: boolean }): ParagraphChild[] {
    return text.split("\n").map(
      (line, i) =>
        new TextRun({
          text: line,
          break: i === 0 ? undefined : 1,
          italics: opts.italics,
        }),
    );
  }

  const children = model.pages.flatMap((page, index) => [
    new Paragraph({
      alignment: AlignmentType.CENTER,
      pageBreakBefore: index > 0,
      spacing: { after: TYPE.blockGap * 2.2 * TWIP },
      children: [
        new TextRun({
          text: page.heading,
          bold: true,
          font: HEADING_FONT,
          size: TYPE.heading * 2,
        }),
        new TextRun({
          text: page.subject,
          bold: true,
          font: HEADING_FONT,
          size: TYPE.heading * 2,
          break: 1,
        }),
      ],
    }),
    ...page.blocks.map(
      (b) =>
        new Paragraph({
          spacing: { after: TYPE.blockGap * TWIP },
          keepLines: b.value.length < 400,
          children: [
            new TextRun({ text: b.label, bold: true }),
            ...(b.hint ? [new TextRun({ text: ` ${b.hint}` })] : []),
            new TextRun({ text: "", break: 1 }),
            ...lines(b.value, { italics: b.italic }),
          ],
        }),
    ),
  ]);

  const logoHeight = logo ? (LOGO.size * logo.height) / logo.width : 0;
  const header = logo
    ? new Header({
        children: [
          new Paragraph({
            children: [
              new ImageRun({
                type: logo.type,
                data: logo.data,
                transformation: {
                  width: LOGO.size * PX,
                  height: logoHeight * PX,
                },
                floating: {
                  horizontalPosition: {
                    relative: HorizontalPositionRelativeFrom.PAGE,
                    offset: Math.round(
                      (PAGE.width - LOGO.right - LOGO.size) * EMU,
                    ),
                  },
                  verticalPosition: {
                    relative: VerticalPositionRelativeFrom.PAGE,
                    offset: Math.round(LOGO.top * EMU),
                  },
                  wrap: { type: TextWrappingType.NONE },
                  allowOverlap: true,
                  behindDocument: true,
                },
              }),
            ],
          }),
        ],
      })
    : undefined;

  const doc = new Document({
    title: model.title,
    styles: {
      default: {
        document: {
          run: { font: BODY_FONT, size: TYPE.body * 2 },
        },
      },
    },
    sections: [
      {
        properties: {
          page: {
            size: {
              width: Math.round(PAGE.width * TWIP),
              height: Math.round(PAGE.height * TWIP),
            },
            margin: {
              top: PAGE.marginTop * TWIP,
              bottom: PAGE.marginBottom * TWIP,
              left: PAGE.marginLeft * TWIP,
              right: PAGE.marginRight * TWIP,
              header: (LOGO.top / 2) * TWIP,
              footer:
                (PAGE.marginBottom - PAGE.footerOffset - TYPE.footer) * TWIP,
            },
          },
        },
        headers: header ? { default: header } : undefined,
        footers: {
          default: new Footer({
            children: [
              new Paragraph({
                alignment: AlignmentType.CENTER,
                children: [
                  new TextRun({
                    text: model.footer,
                    font: HEADING_FONT,
                    size: TYPE.footer * 2,
                  }),
                ],
              }),
            ],
          }),
        },
        children,
      },
    ],
  });

  return Packer.toBlob(doc);
}
