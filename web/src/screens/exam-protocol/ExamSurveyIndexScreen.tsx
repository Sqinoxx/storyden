"use client";

import Link from "next/link";

import { useExamSurveyList } from "@/api/openapi-client/exam-protocols";
import { Permission } from "@/api/openapi-schema";
import { useSession } from "@/auth";
import {
  ExamSurveyProgress,
  SurveyStatusBadge,
} from "@/components/exam-protocol/ExamSurveyProgress";
import { ExamSurveyStartDialog } from "@/components/exam-protocol/ExamSurveyStartDialog";
import { Unready } from "@/components/site/Unready";
import { Button } from "@/components/ui/button";
import { Heading } from "@/components/ui/heading";
import { AddIcon } from "@/components/ui/icons/Add";
import { useTranslation } from "@/lib/i18n";
import { CardBox, HStack, LStack, WStack, styled } from "@/styled-system/jsx";
import { hasPermission } from "@/utils/permissions";
import { useDisclosure } from "@/utils/useDisclosure";

export function ExamSurveyIndexScreen() {
  const t = useTranslation();
  const e = t.examProtocols;
  const session = useSession();
  const canStart = hasPermission(session, Permission.MANAGE_EXAM_PROTOCOLS);
  const start = useDisclosure();
  const { data, error } = useExamSurveyList();

  if (!data) return <Unready error={error} />;

  return (
    <LStack gap="4" w="full">
      <WStack flexWrap="wrap" gap="2">
        <Heading size="lg">{e.title}</Heading>
        {canStart && (
          <Button size="sm" onClick={start.onOpen}>
            <AddIcon /> {e.start}
          </Button>
        )}
      </WStack>
      <styled.p color="fg.muted">{e.description}</styled.p>

      {data.surveys.length === 0 ? (
        <styled.p color="fg.subtle">{e.empty}</styled.p>
      ) : (
        <LStack gap="3" w="full">
          {data.surveys.map((s) => (
            <Link
              key={s.id}
              href={`/gedankenprotokolle/${s.id}`}
              style={{ width: "100%" }}
            >
              <CardBox
                w="full"
                _hover={{ borderColor: "border.default" }}
                data-testid="exam-survey-item"
              >
                <LStack gap="1">
                  <HStack gap="2" flexWrap="wrap">
                    <Heading size="sm">{s.title}</Heading>
                    <SurveyStatusBadge survey={s} />
                  </HStack>
                  {s.category_name && (
                    <styled.span fontSize="sm" color="fg.subtle">
                      {s.category_name}
                    </styled.span>
                  )}
                  <ExamSurveyProgress survey={s} />
                </LStack>
              </CardBox>
            </Link>
          ))}
        </LStack>
      )}

      {canStart && (
        <ExamSurveyStartDialog isOpen={start.isOpen} onClose={start.onClose} />
      )}
    </LStack>
  );
}
