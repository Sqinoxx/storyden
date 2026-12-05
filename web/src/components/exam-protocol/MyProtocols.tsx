import {
  CircleCheckBigIcon,
  CircleDashedIcon,
  CircleMinusIcon,
  FilePenLineIcon,
  LucideIcon,
  PencilLineIcon,
} from "lucide-react";

import {
  ExamSubjectStatus,
  ExamSurvey,
  ExamSurveyStatus,
} from "@/api/openapi-schema";
import { LinkButton } from "@/components/ui/link-button";
import { useTranslation } from "@/lib/i18n";
import { css } from "@/styled-system/css";
import { Center, HStack, LStack, styled } from "@/styled-system/jsx";

import { SubjectStatusBadge } from "./SubjectStatusBadge";

type Tone = { card: string; icon: string; Icon: LucideIcon };

const tones = {
  open: {
    card: css({ borderColor: "border.default", bg: "bg.default" }),
    icon: css({ bg: "bg.info", color: "fg.info" }),
    Icon: FilePenLineIcon,
  },
  draft: {
    card: css({ borderColor: "border.warning", bg: "bg.default" }),
    icon: css({ bg: "bg.warning", color: "fg.warning" }),
    Icon: PencilLineIcon,
  },
  submitted: {
    card: css({ borderColor: "border.success", bg: "bg.success" }),
    icon: css({ bg: "bg.default", color: "fg.success" }),
    Icon: CircleCheckBigIcon,
  },
  exempt: {
    card: css({ borderColor: "border.info", bg: "bg.default" }),
    icon: css({ bg: "bg.info", color: "fg.info" }),
    Icon: CircleMinusIcon,
  },
} as const satisfies Record<ExamSubjectStatus, Tone>;

const missed: Tone = {
  card: css({ borderColor: "border.subtle", bg: "bg.default" }),
  icon: css({ bg: "bg.muted", color: "fg.subtle" }),
  Icon: CircleDashedIcon,
};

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
        const status = statuses.get(subject.id) ?? ExamSubjectStatus.open;
        const pending =
          status === ExamSubjectStatus.open ||
          status === ExamSubjectStatus.draft;
        const tone = closed && pending ? missed : tones[status];
        const action =
          closed || status === ExamSubjectStatus.exempt
            ? e.view
            : status === ExamSubjectStatus.open
              ? e.write
              : e.edit;

        return (
          <HStack
            key={subject.id}
            w="full"
            gap="3"
            p="3"
            borderRadius="lg"
            borderWidth="thin"
            boxShadow="sm"
            className={tone.card}
            data-subject={subject.id}
          >
            <Center
              w="10"
              h="10"
              flexShrink="0"
              borderRadius="lg"
              className={tone.icon}
              aria-hidden="true"
            >
              <tone.Icon size={20} />
            </Center>
            <LStack gap="1" minW="0" flex="1">
              <styled.span fontWeight="semibold" overflowWrap="anywhere">
                {subject.name}
              </styled.span>
              <SubjectStatusBadge status={status} />
            </LStack>
            <LinkButton
              size="sm"
              flexShrink="0"
              variant={pending && !closed ? "solid" : "outline"}
              href={`/gedankenprotokolle/${survey.id}/${subject.id}`}
            >
              {action}
            </LinkButton>
          </HStack>
        );
      })}
    </LStack>
  );
}
