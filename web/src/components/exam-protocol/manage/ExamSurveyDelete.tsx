"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { mutate } from "swr";

import { handle } from "@/api/client";
import {
  examSurveyDelete,
  getExamSurveyListKey,
} from "@/api/openapi-client/exam-protocols";
import { ExamSurvey, Permission } from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { ModalDrawer } from "@/components/site/Modaldrawer/Modaldrawer";
import { Button } from "@/components/ui/button";
import { DeleteIcon } from "@/components/ui/icons/Delete";
import { fill } from "@/lib/exam-protocol/format";
import { useTranslation } from "@/lib/i18n";
import { CardBox, HStack, LStack, WStack, styled } from "@/styled-system/jsx";
import { hasPermission } from "@/utils/permissions";
import { useDisclosure } from "@/utils/useDisclosure";

export function ExamSurveyDelete({ survey }: { survey: ExamSurvey }) {
  const t = useTranslation();
  const s = t.examProtocols.settings;
  const session = useSession();
  const router = useRouter();
  const { isOpen, onOpen, onClose } = useDisclosure();
  const [busy, setBusy] = useState(false);

  if (!hasPermission(session, Permission.ADMINISTRATOR)) {
    return null;
  }

  async function onDelete() {
    setBusy(true);
    await handle(
      async () => {
        await examSurveyDelete(survey.id);
        await mutate(getExamSurveyListKey());
        onClose();
        router.push("/gedankenprotokolle");
      },
      {
        promiseToast: { loading: s.deleting, success: s.deleted },
        cleanup: async () => setBusy(false),
      },
    );
  }

  return (
    <CardBox w="full" borderColor="border.error">
      <WStack gap="3" flexWrap="wrap">
        <styled.p fontSize="sm" color="fg.muted" flex="1" minW="48">
          {s.deleteHelp}
        </styled.p>
        <Button variant="outline" colorPalette="red" onClick={onOpen}>
          <DeleteIcon /> {s.delete}
        </Button>
      </WStack>

      <ModalDrawer isOpen={isOpen} onClose={onClose} title={s.deleteTitle}>
        <LStack gap="4" w="full">
          <styled.p fontSize="sm">
            {fill(s.deleteConfirm, { title: survey.title })}
          </styled.p>
          <styled.p fontSize="sm" color="fg.muted">
            {s.deleteExportHint}
          </styled.p>
          <HStack w="full" justify="end" gap="2" flexWrap="wrap">
            <Button variant="outline" disabled={busy} onClick={onClose}>
              {t.common.cancel}
            </Button>
            <Button colorPalette="red" loading={busy} onClick={onDelete}>
              <DeleteIcon /> {s.deleteFinal}
            </Button>
          </HStack>
        </LStack>
      </ModalDrawer>
    </CardBox>
  );
}
