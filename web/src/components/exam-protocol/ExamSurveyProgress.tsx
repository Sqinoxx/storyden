import { LockIcon } from "lucide-react";

import { ExamSurvey, ExamSurveyStatus } from "@/api/openapi-schema";
import { Badge } from "@/components/ui/badge";
import { CheckCircleIcon } from "@/components/ui/icons/CheckCircle";
import { fill } from "@/lib/exam-protocol/format";
import { useTranslation } from "@/lib/i18n";
import { HStack, Wrap, styled } from "@/styled-system/jsx";

export function SurveyStatusBadge({ survey }: { survey: ExamSurvey }) {
  const t = useTranslation();
  const closed = survey.status === ExamSurveyStatus.closed;
  return (
    <Badge
      size="sm"
      variant="subtle"
      bg={closed ? undefined : "bg.success"}
      borderColor={closed ? undefined : "border.success"}
      color={closed ? undefined : "fg.success"}
    >
      {closed ? (
        <LockIcon />
      ) : (
        <styled.span w="1.5" h="1.5" borderRadius="full" bg="fg.success" />
      )}
      {closed ? t.examProtocols.closed : t.examProtocols.open}
    </Badge>
  );
}

export function ExamSurveyProgress({ survey }: { survey: ExamSurvey }) {
  const t = useTranslation();
  const e = t.examProtocols;
  const v = survey.viewer;

  return (
    <Wrap gap="3" fontSize="sm" color="fg.muted">
      {v.participant &&
        (v.done >= v.total ? (
          <HStack gap="1" color="fg.success">
            <CheckCircleIcon w="4" h="4" />
            <styled.span>{e.allDone}</styled.span>
          </HStack>
        ) : (
          <styled.span>
            {fill(e.yourProgress, { done: v.done, total: v.total })}
          </styled.span>
        ))}
      {v.can_manage && (
        <styled.span>
          {fill(e.progress, {
            complete: survey.progress.complete,
            participants: survey.progress.participants,
          })}
        </styled.span>
      )}
    </Wrap>
  );
}
