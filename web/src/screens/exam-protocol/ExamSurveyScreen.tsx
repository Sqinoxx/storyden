"use client";

import { useQueryState } from "nuqs";

import { useExamSurveyGet } from "@/api/openapi-client/exam-protocols";
import { ExamExportPanel } from "@/components/exam-protocol/ExamExportPanel";
import { ExamFirstNameGate } from "@/components/exam-protocol/ExamFirstName";
import {
  ExamSurveyProgress,
  SurveyStatusBadge,
} from "@/components/exam-protocol/ExamSurveyProgress";
import { MyProtocols } from "@/components/exam-protocol/MyProtocols";
import { ExamSurveySettings } from "@/components/exam-protocol/manage/ExamSurveySettings";
import { ParticipantList } from "@/components/exam-protocol/manage/ParticipantList";
import { Unready } from "@/components/site/Unready";
import { Heading } from "@/components/ui/heading";
import { ArrowLeftIcon } from "@/components/ui/icons/Arrow";
import { LinkButton } from "@/components/ui/link-button";
import * as Tabs from "@/components/ui/tabs";
import { useTranslation } from "@/lib/i18n";
import { HStack, LStack, styled } from "@/styled-system/jsx";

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

  return (
    <LStack gap="4" w="full">
      <LinkButton href="/gedankenprotokolle" size="xs" variant="ghost">
        <ArrowLeftIcon /> {e.title}
      </LinkButton>

      <LStack gap="1">
        <HStack gap="2" flexWrap="wrap">
          <Heading size="lg">{survey.title}</Heading>
          <SurveyStatusBadge survey={survey} />
        </HStack>
        <HStack gap="3" fontSize="sm" color="fg.subtle" flexWrap="wrap">
          {survey.category_name && (
            <styled.span>{survey.category_name}</styled.span>
          )}
          {survey.thread_slug && (
            <styled.a href={`/t/${survey.thread_slug}`} color="fg.accent">
              {e.settings.thread}
            </styled.a>
          )}
        </HStack>
        <ExamSurveyProgress survey={survey} />
      </LStack>

      {tabs.length === 0 ? (
        <styled.p color="fg.muted">{e.notParticipant}</styled.p>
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

          <Tabs.Content value="mine">
            <ExamFirstNameGate
              survey={survey}
              showCurrent
              onSaved={(s) => void mutate(s, { revalidate: false })}
            >
              <MyProtocols survey={survey} />
            </ExamFirstNameGate>
          </Tabs.Content>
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
