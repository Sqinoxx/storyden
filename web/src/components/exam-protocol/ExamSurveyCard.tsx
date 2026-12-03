"use client";

import { useExamSurveyGet } from "@/api/openapi-client/exam-protocols";
import { LinkButton } from "@/components/ui/link-button";
import { useTranslation } from "@/lib/i18n";
import { CardBox, HStack, LStack, WStack, styled } from "@/styled-system/jsx";

import { ExamSurveyProgress, SurveyStatusBadge } from "./ExamSurveyProgress";

export function ExamSurveyCard({ surveyID }: { surveyID: string }) {
  const t = useTranslation();
  const e = t.examProtocols;
  const { data: survey } = useExamSurveyGet(surveyID, {
    swr: { shouldRetryOnError: false },
  });

  if (!survey) return null;
  const v = survey.viewer;
  if (!v.participant && !v.can_manage) return null;

  const href = `/gedankenprotokolle/${survey.id}`;

  return (
    <CardBox w="full" data-testid="exam-survey-card">
      <WStack gap="3" flexWrap="wrap">
        <LStack gap="1">
          <HStack gap="2">
            <styled.span fontWeight="semibold">{e.card.title}</styled.span>
            <SurveyStatusBadge survey={survey} />
          </HStack>
          <ExamSurveyProgress survey={survey} />
        </LStack>
        <HStack gap="2">
          {v.participant && (
            <LinkButton size="sm" href={`${href}?tab=mine`}>
              {e.card.cta}
            </LinkButton>
          )}
          {v.can_manage && (
            <LinkButton
              size="sm"
              variant="outline"
              href={`${href}?tab=participants`}
            >
              {e.card.manage}
            </LinkButton>
          )}
        </HStack>
      </WStack>
    </CardBox>
  );
}
