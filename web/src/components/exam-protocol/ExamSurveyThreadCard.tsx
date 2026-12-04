"use client";

import { ArrowRightIcon, ClipboardPenIcon } from "lucide-react";
import Link from "next/link";
import { ReactNode } from "react";

import { useExamSurveyGet } from "@/api/openapi-client/exam-protocols";
import {
  ExamSubjectStatus,
  ExamSurvey,
  ExamSurveyStatus,
  ThreadReference,
} from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { ThreadMenu } from "@/components/thread/ThreadMenu/ThreadMenu";
import { CheckCircleIcon } from "@/components/ui/icons/CheckCircle";
import { DiscussionIcon } from "@/components/ui/icons/Discussion";
import { LinkButton } from "@/components/ui/link-button";
import { ProgressHorizontal } from "@/components/ui/progress";
import { fill } from "@/lib/exam-protocol/format";
import { useTranslation } from "@/lib/i18n";
import { css } from "@/styled-system/css";
import { Box, HStack, LStack, styled } from "@/styled-system/jsx";
import { linkOverlay } from "@/styled-system/patterns";

import { SurveyStatusBadge } from "./ExamSurveyProgress";

export const EXAM_SURVEY_META_KEY = "exam_survey_id";

export function threadExamSurveyID(thread: { meta?: Record<string, unknown> }) {
  const id = thread.meta?.[EXAM_SURVEY_META_KEY];
  return typeof id === "string" ? id : undefined;
}

const segmentStyle = {
  open: css({ bg: "border.default" }),
  draft: css({ bg: "fg.warning" }),
  submitted: css({ bg: "fg.success" }),
  exempt: css({ bg: "fg.success" }),
} as const satisfies Record<ExamSubjectStatus, string>;

type Props = {
  thread: ThreadReference;
  surveyID: string;
  fallback: ReactNode;
};

export function ExamSurveyThreadCard({ thread, surveyID, fallback }: Props) {
  const session = useSession();
  const t = useTranslation();
  const e = t.examProtocols;
  const { data: survey, error } = useExamSurveyGet(surveyID, {
    swr: { enabled: Boolean(session), shouldRetryOnError: false },
  });

  if (!session || error) return <>{fallback}</>;

  const href = `/gedankenprotokolle/${surveyID}`;
  const v = survey?.viewer;
  const target = v?.participant
    ? `${href}?tab=mine`
    : v?.can_manage
      ? `${href}?tab=participants`
      : href;
  const title = thread.title || t.thread.untitled;

  return (
    <styled.article
      id={thread.id}
      w="full"
      containerType="inline-size"
      data-testid="exam-survey-thread-card"
    >
      <LStack
        position="relative"
        gap="3"
        p="4"
        borderRadius="lg"
        borderWidth="thin"
        borderColor="border.info"
        bg="bg.info"
        transition="colors"
        _hover={{ borderColor: "fg.info" }}
        _containerSmall={{ p: "3" }}
      >
        <HStack gap="3" alignItems="start" w="full">
          <styled.span
            display="flex"
            alignItems="center"
            justifyContent="center"
            flexShrink="0"
            w="10"
            h="10"
            borderRadius="lg"
            bg="bg.default"
            color="fg.info"
            aria-hidden="true"
          >
            <ClipboardPenIcon size={20} />
          </styled.span>

          <LStack gap="0.5" minW="0" flex="1">
            <HStack gap="2" flexWrap="wrap">
              <styled.span
                fontSize="xs"
                fontWeight="semibold"
                textTransform="uppercase"
                letterSpacing="wide"
                color="fg.info"
              >
                {e.card.kicker}
              </styled.span>
              {survey && <SurveyStatusBadge survey={survey} />}
            </HStack>
            <styled.h2
              fontSize="lg"
              fontWeight="bold"
              lineHeight="tight"
              overflowWrap="anywhere"
            >
              <Link className={linkOverlay()} href={target}>
                {title}
              </Link>
            </styled.h2>
          </LStack>

          <Box position="relative" zIndex="docked" flexShrink="0">
            <ThreadMenu thread={thread} />
          </Box>
        </HStack>

        {thread.description && (
          <styled.p
            color="fg.muted"
            fontSize="sm"
            lineClamp="3"
            _containerSmall={{ lineClamp: "2" }}
          >
            {thread.description}
          </styled.p>
        )}

        {survey ? (
          <SurveyStatus survey={survey} />
        ) : (
          <Box h="1.5" w="full" borderRadius="full" bg="border.info" />
        )}

        <HStack
          w="full"
          gap="3"
          justifyContent="space-between"
          flexWrap="wrap"
          _containerSmall={{
            flexDirection: "column-reverse",
            alignItems: "stretch",
          }}
        >
          <Box position="relative" zIndex="docked">
            <Link href={`/t/${thread.slug}`}>
              <HStack
                gap="1"
                fontSize="sm"
                color="fg.muted"
                _hover={{ color: "fg.default" }}
                _containerSmall={{ justifyContent: "center", py: "1" }}
              >
                <DiscussionIcon w="4" />
                <span>{e.card.discussion}</span>
                <span>({thread.reply_status.replies})</span>
              </HStack>
            </Link>
          </Box>

          {survey && v && (
            <HStack
              gap="2"
              position="relative"
              zIndex="docked"
              _containerSmall={{ w: "full" }}
            >
              {v.can_manage && (
                <LinkButton
                  size="md"
                  variant="outline"
                  href={`${href}?tab=participants`}
                  _containerSmall={v.participant ? undefined : { flex: "1" }}
                >
                  {e.card.manage}
                </LinkButton>
              )}
              {v.participant && (
                <LinkButton
                  size="md"
                  variant={
                    survey.status === ExamSurveyStatus.closed ||
                    v.done >= v.total
                      ? "outline"
                      : "solid"
                  }
                  href={`${href}?tab=mine`}
                  _containerSmall={{ flex: "1" }}
                >
                  {ctaLabel(e.card, survey)}
                  <ArrowRightIcon size={16} />
                </LinkButton>
              )}
            </HStack>
          )}
        </HStack>
      </LStack>
    </styled.article>
  );
}

function ctaLabel(
  card: { start: string; continue: string; review: string },
  survey: ExamSurvey,
) {
  const v = survey.viewer;
  if (survey.status === ExamSurveyStatus.closed || v.done >= v.total) {
    return card.review;
  }
  const started = v.statuses.some((s) => s.status !== ExamSubjectStatus.open);
  return started ? card.continue : card.start;
}

function SurveyStatus({ survey }: { survey: ExamSurvey }) {
  const t = useTranslation();
  const e = t.examProtocols;
  const v = survey.viewer;
  const statusOf = (id: string) =>
    v.statuses.find((s) => s.subject_id === id)?.status ??
    ExamSubjectStatus.open;
  const managerLine = fill(e.progress, {
    complete: survey.progress.complete,
    participants: survey.progress.participants,
  });

  if (!v.participant) {
    return (
      <LStack gap="1.5" w="full">
        <ProgressHorizontal
          size="sm"
          w="full"
          value={survey.progress.complete}
          max={Math.max(survey.progress.participants, 1)}
          showValue={false}
        />
        <styled.span fontSize="sm" fontWeight="medium">
          {managerLine}
        </styled.span>
      </LStack>
    );
  }

  const allDone = v.done >= v.total;

  return (
    <LStack gap="2" w="full">
      <HStack gap="1" w="full" alignItems="start">
        {survey.subjects.map((subject) => {
          const status = statusOf(subject.id);
          const done =
            status === ExamSubjectStatus.submitted ||
            status === ExamSubjectStatus.exempt;
          return (
            <LStack
              key={subject.id}
              gap="1"
              flex="1"
              minW="0"
              title={`${subject.name}: ${e.status[status]}`}
              data-subject-status={status}
            >
              <Box
                h="1.5"
                w="full"
                borderRadius="full"
                className={segmentStyle[status]}
              />
              <HStack
                gap="1"
                w="full"
                minW="0"
                fontSize="xs"
                color={done ? "fg.default" : "fg.muted"}
                fontWeight={done ? "medium" : "normal"}
                _containerSmall={{ display: "none" }}
              >
                {done && (
                  <CheckCircleIcon
                    w="3"
                    h="3"
                    flexShrink="0"
                    color="fg.success"
                  />
                )}
                <styled.span truncate>{subject.name}</styled.span>
              </HStack>
            </LStack>
          );
        })}
      </HStack>

      <HStack gap="3" flexWrap="wrap" fontSize="sm">
        {allDone ? (
          <HStack gap="1" color="fg.success" fontWeight="medium">
            <CheckCircleIcon w="4" h="4" />
            <span>{e.allDone}</span>
          </HStack>
        ) : (
          <styled.span fontWeight="medium">
            {fill(e.card.subjectsDone, { done: v.done, total: v.total })}
          </styled.span>
        )}
        {v.can_manage && (
          <styled.span color="fg.muted">{managerLine}</styled.span>
        )}
      </HStack>
    </LStack>
  );
}
