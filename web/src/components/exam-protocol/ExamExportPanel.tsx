"use client";

import { useState } from "react";

import { handle } from "@/api/client";
import {
  examSurveyExport,
  useExamProtocolConfigGet,
  useExamSurveyExport,
} from "@/api/openapi-client/exam-protocols";
import { ExamSurvey } from "@/api/openapi-schema";
import { Unready } from "@/components/site/Unready";
import { Button } from "@/components/ui/button";
import { loadLogo } from "@/lib/exam-protocol/export/assets";
import { downloadBlob } from "@/lib/exam-protocol/export/download";
import {
  buildExportModel,
  exportFilename,
} from "@/lib/exam-protocol/export/model";
import { fill } from "@/lib/exam-protocol/format";
import { useTranslation } from "@/lib/i18n";
import { CardBox, HStack, LStack, styled } from "@/styled-system/jsx";
import { getAssetURL } from "@/utils/asset";

type Format = "pdf" | "docx";

export function ExamExportPanel({ survey }: { survey: ExamSurvey }) {
  const t = useTranslation();
  const x = t.examProtocols.export;
  const { data, error } = useExamSurveyExport(survey.id);
  const { data: config } = useExamProtocolConfigGet();
  const [busy, setBusy] = useState<Format | undefined>();

  if (!data || !config) return <Unready error={error} />;

  const count = data.protocols.length;

  async function onExport(format: Format) {
    if (!config) return;
    setBusy(format);
    await handle(
      async () => {
        const fresh = await examSurveyExport(survey.id);
        const model = buildExportModel(fresh, config.fields);
        const logo = await loadLogo(
          fresh.logo_url ? getAssetURL(fresh.logo_url) : undefined,
        );

        const blob =
          format === "pdf"
            ? await (
                await import("@/lib/exam-protocol/export/pdf")
              ).renderPdf(model, logo)
            : await (
                await import("@/lib/exam-protocol/export/docx")
              ).renderDocx(model, logo);

        downloadBlob(blob, exportFilename(fresh.title, format));
      },
      { cleanup: async () => setBusy(undefined) },
    );
  }

  return (
    <CardBox w="full" mt="2">
      <LStack gap="3">
        <styled.p color="fg.muted" fontSize="sm">
          {x.description}
        </styled.p>
        <styled.p fontWeight="semibold" data-testid="exam-export-count">
          {count === 0 ? x.empty : fill(x.count, { count })}
        </styled.p>
        <HStack gap="2" flexWrap="wrap">
          <Button
            onClick={() => onExport("pdf")}
            loading={busy === "pdf"}
            disabled={count === 0 || !!busy}
          >
            {x.pdf}
          </Button>
          <Button
            variant="outline"
            onClick={() => onExport("docx")}
            loading={busy === "docx"}
            disabled={count === 0 || !!busy}
          >
            {x.docx}
          </Button>
        </HStack>
      </LStack>
    </CardBox>
  );
}
