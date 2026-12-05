"use client";

import { ClipboardPenIcon, MessagesSquareIcon } from "lucide-react";
import { useQueryState } from "nuqs";

import { useExamSurveyGet } from "@/api/openapi-client/exam-protocols";
import { ExamSubjectStatus, ExamSurvey } from "@/api/openapi-schema";
import { ExamExportPanel } from "@/components/exam-protocol/ExamExportPanel";
import { ExamFirstNamePrompt } from "@/components/exam-protocol/ExamFirstName";
import { SurveyStatusBadge } from "@/components/exam-protocol/ExamSurveyProgress";
import { MyProtocols } from "@/components/exam-protocol/MyProtocols";
import { subjectSegmentStyle } from "@/components/exam-protocol/SubjectStatusBadge";
import { ExamSurveySettings } from "@/components/exam-protocol/manage/ExamSurveySettings";
import { ParticipantList } from "@/components/exam-protocol/manage/ParticipantList";
import { Unready } from "@/components/site/Unready";
import { Heading } from "@/components/ui/heading";
import { ArrowLeftIcon } from "@/components/ui/icons/Arrow";
import { CheckCircleIcon } from "@/components/ui/icons/CheckCircle";
import { LinkButton } from "@/components/ui/link-button";
import * as Tabs from "@/components/ui/tabs";
import { fill } from "@/lib/exam-protocol/format";
import { useTranslation } from "@/lib/i18n";
import { Box, Center, HStack, LStack, styled } from "@/styled-system/jsx";

export function ExamSurveyScreen({ surveyID }: { surveyID: string }) {
  const t = useTranslation();
  const e = t.examProtocols;
  const { data: survey, error, mutate } = useExamSurveyGet(surveyID);
  const [tab, setTab] = useQueryState("tab");

  if (!survey) return <Unready error={error} />;

  const v = survey.viewer;
  const tabs = [
    v.participant && "mine",
    v.can_manage && "participants",
    v.can_manage && "export",
    v.can_manage && "settings",
  ].filter(Boolean) as ("mine" | "participants" | "export" | "settings")[];
  const current = tab && tabs.includes(tab as never) ? tab : tabs[0];
  const mine = (
    <ExamFirstNamePrompt
      survey={survey}
      onSaved={(s) => void mutate(s, { revalidate: false })}
    >
      <MyProtocols survey={survey} />
    </ExamFirstNamePrompt>
  );

  return (
    <LStack gap="4" w="full">
      <LinkButton href="/gedankenprotokolle" size="xs" variant="ghost">
        <ArrowLeftIcon /> {e.title}
      </LinkButton>

      <SurveyHeader survey={survey} />

      {tabs.length === 0 ? (
        <styled.p color="fg.muted">{e.notParticipant}</styled.p>
      ) : tabs.length === 1 ? (
        <LStack gap="1" w="full">
          <styled.h2 fontSize="md" fontWeight="semibold">
            {e.tabs.mine}
          </styled.h2>
          {mine}
        </LStack>
      ) : (
        <Tabs.Root
          width="full"
          variant="line"
          value={current}
          onValueChange={({ value }) => void setTab(value)}
          lazyMount
        >
          <Tabs.List>
            {tabs.map((id) => (
              <Tabs.Trigger key={id} value={id}>
                {e.tabs[id]}
              </Tabs.Trigger>
            ))}
            <Tabs.Indicator />
          </Tabs.List>

          <Tabs.Content value="mine">{mine}</Tabs.Content>
          <Tabs.Content value="participants">
            <ParticipantList survey={survey} onChange={() => void mutate()} />
          </Tabs.Content>
          <Tabs.Content value="export">
            <ExamExportPanel survey={survey} />
          </Tabs.Content>
          <Tabs.Content value="settings">
            <ExamSurveySettings
              survey={survey}
              onChange={() => void mutate()}
            />
          </Tabs.Content>
        </Tabs.Root>
      )}
    </LStack>
  );
}

function SurveyHeader({ survey }: { survey: ExamSurvey }) {
  const t = useTranslation();
  const e = t.examProtocols;
  const v = survey.viewer;
  const allDone = v.done >= v.total;
  const statusOf = (id: string) =>
    v.statuses.find((s) => s.subject_id === id)?.status ??
    ExamSubjectStatus.open;

  return (
    <LStack
      gap="4"
      w="full"
      p="4"
      borderRadius="xl"
      borderWidth="thin"
      borderColor="border.info"
      bg="bg.info"
    >
      <HStack gap="3" alignItems="start" w="full">
        <Center
          w="10"
          h="10"
          flexShrink="0"
          borderRadius="lg"
          bg="bg.default"
          color="fg.info"
          aria-hidden="true"
        >
          <ClipboardPenIcon size={20} />
        </Center>
        <LStack gap="1" minW="0" flex="1">
          <HStack gap="2" flexWrap="wrap">
            {survey.category_name && (
              <styled.span
                fontSize="xs"
                fontWeight="semibold"
                textTransform="uppercase"
                letterSpacing="wide"
                color="fg.info"
              >
                {survey.category_name}
              </styled.span>
            )}
            <SurveyStatusBadge survey={survey} />
          </HStack>
          <Heading size="lg" lineHeight="tight" overflowWrap="anywhere">
            {survey.title}
          </Heading>
        </LStack>
      </HStack>

      {v.participant && (
        <LStack gap="2" w="full">
          <HStack gap="1" w="full">
            {survey.subjects.map((subject) => {
              const status = statusOf(subject.id);
              return (
                <Box
                  key={subject.id}
                  flex="1"
                  h="2"
                  borderRadius="full"
                  className={subjectSegmentStyle[status]}
                  title={`${subject.name}: ${e.status[status]}`}
                />
              );
            })}
          </HStack>
          {allDone ? (
            <HStack
              gap="1"
              color="fg.success"
              fontSize="sm"
              fontWeight="medium"
            >
              <CheckCircleIcon w="4" h="4" />
              <span>{e.allDone}</span>
            </HStack>
          ) : (
            <styled.span fontSize="sm" fontWeight="medium">
              {fill(e.yourProgress, { done: v.done, total: v.total })}
            </styled.span>
          )}
        </LStack>
      )}

      {(survey.thread_slug || v.can_manage) && (
        <HStack
          gap="3"
          w="full"
          justifyContent="space-between"
          flexWrap="wrap"
          fontSize="sm"
        >
          {v.can_manage && (
            <styled.span color="fg.muted">
              {fill(e.progress, {
                complete: survey.progress.complete,
                participants: survey.progress.participants,
              })}
            </styled.span>
          )}
          {survey.thread_slug && (
            <LinkButton
              href={`/t/${survey.thread_slug}`}
              size="sm"
              variant="outline"
              ml="auto"
            >
              <MessagesSquareIcon />
              {e.settings.thread}
            </LinkButton>
          )}
        </HStack>
      )}
    </LStack>
  );
}
