import { ExamSurvey, ExamSurveyStatus } from "@/api/openapi-schema";
import { LinkButton } from "@/components/ui/link-button";
import { useTranslation } from "@/lib/i18n";
import { CardBox, LStack, WStack, styled } from "@/styled-system/jsx";

import { SubjectStatusBadge } from "./SubjectStatusBadge";

export function MyProtocols({ survey }: { survey: ExamSurvey }) {
  const t = useTranslation();
  const e = t.examProtocols;
  const closed = survey.status === ExamSurveyStatus.closed;
  const statuses = new Map(
    survey.viewer.statuses.map((s) => [s.subject_id, s.status]),
  );

  return (
    <LStack gap="2" w="full" pt="2">
      {survey.subjects.map((subject) => {
        const status = statuses.get(subject.id) ?? "open";
        const action =
          closed || status === "exempt"
            ? e.view
            : status === "open"
              ? e.write
              : e.edit;

        return (
          <CardBox key={subject.id} w="full" data-subject={subject.id}>
            <WStack gap="3" alignItems="center">
              <LStack gap="1" minW="0">
                <styled.span fontWeight="semibold">{subject.name}</styled.span>
                <SubjectStatusBadge status={status} />
              </LStack>
              <LinkButton
                size="sm"
                flexShrink="0"
                variant={status === "open" && !closed ? "solid" : "outline"}
                href={`/gedankenprotokolle/${survey.id}/${subject.id}`}
              >
                {action}
              </LinkButton>
            </WStack>
          </CardBox>
        );
      })}
    </LStack>
  );
}
