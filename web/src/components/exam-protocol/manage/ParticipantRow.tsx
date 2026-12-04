"use client";

import { useState } from "react";

import { handle } from "@/api/client";
import {
  examSurveyParticipantRemove,
  examSurveyParticipantUpdate,
  useExamProtocolConfigGet,
  useExamSurveyParticipantGet,
} from "@/api/openapi-client/exam-protocols";
import {
  ExamField,
  ExamParticipant,
  ExamProtocol,
  ExamSubject,
  ExamSubjectStatus,
  ExamSurvey,
  ExamSurveyStatus,
} from "@/api/openapi-schema";
import { MemberIdent } from "@/components/member/MemberBadge/MemberIdent";
import { Unready } from "@/components/site/Unready";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { CheckCircleIcon } from "@/components/ui/icons/CheckCircle";
import { ChevronDownIcon, ChevronUpIcon } from "@/components/ui/icons/Chevron";
import { MemberRemoveIcon } from "@/components/ui/icons/Members";
import { Switch } from "@/components/ui/switch";
import { formatAnswer } from "@/lib/exam-protocol/draft";
import { fill, formatDateTime } from "@/lib/exam-protocol/format";
import { useTranslation } from "@/lib/i18n";
import {
  Box,
  CardBox,
  HStack,
  LStack,
  WStack,
  styled,
} from "@/styled-system/jsx";

import { SubjectStatusBadge } from "../SubjectStatusBadge";

type Props = {
  survey: ExamSurvey;
  participant: ExamParticipant;
  onChange: () => Promise<void>;
};

export function ParticipantRow({ survey, participant, onChange }: Props) {
  const t = useTranslation();
  const p = t.examProtocols.participants;
  const [open, setOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const x = participant;

  async function setDeposit(refunded: boolean) {
    setBusy(true);
    await handle(
      async () => {
        await examSurveyParticipantUpdate(survey.id, x.profile.handle, {
          deposit_refunded: refunded,
        });
      },
      {
        cleanup: async () => {
          await onChange();
          setBusy(false);
        },
      },
    );
  }

  return (
    <CardBox
      w="full"
      p="0"
      data-testid="exam-participant"
      data-handle={x.profile.handle}
      data-complete={x.complete}
    >
      <WStack gap="2" p="3" flexWrap="wrap">
        <styled.button
          type="button"
          display="flex"
          alignItems="center"
          gap="2"
          flexGrow="1"
          minW="0"
          cursor="pointer"
          textAlign="left"
          aria-expanded={open}
          onClick={() => setOpen((o) => !o)}
        >
          {open ? (
            <ChevronUpIcon w="4" h="4" />
          ) : (
            <ChevronDownIcon w="4" h="4" />
          )}
          <Box minW="0" flexShrink="1">
            <MemberIdent profile={x.profile} size="sm" name="full-horizontal" />
          </Box>
          {x.first_name && (
            <styled.span
              color="fg.muted"
              fontSize="sm"
              flexShrink="0"
              data-testid="exam-participant-first-name"
            >
              ({x.first_name})
            </styled.span>
          )}
          <Badge
            size="sm"
            variant="subtle"
            colorPalette={x.complete ? "green" : "gray"}
            flexShrink="0"
          >
            {x.done}/{x.total}
          </Badge>
          {x.complete && (
            <CheckCircleIcon w="4" h="4" color="fg.success" flexShrink="0" />
          )}
        </styled.button>

        <Checkbox
          size="sm"
          disabled={busy}
          checked={!!x.deposit_refunded_at}
          onCheckedChange={({ checked }) => setDeposit(checked === true)}
        >
          {p.deposit}
        </Checkbox>
      </WStack>

      {open && (
        <Box borderTopWidth="thin" borderColor="border.subtle" p="3">
          <ParticipantDetail
            survey={survey}
            participant={x}
            onChange={onChange}
          />
        </Box>
      )}
    </CardBox>
  );
}

function ParticipantDetail({ survey, participant, onChange }: Props) {
  const t = useTranslation();
  const p = t.examProtocols.participants;
  const { data: config } = useExamProtocolConfigGet();
  const { data, error, mutate } = useExamSurveyParticipantGet(
    survey.id,
    participant.profile.handle,
  );
  const [busy, setBusy] = useState(false);
  const closed = survey.status === ExamSurveyStatus.closed;

  if (!data || !config) return <Unready error={error} />;

  async function update(fn: () => Promise<unknown>) {
    setBusy(true);
    await handle(fn, {
      cleanup: async () => {
        await Promise.all([mutate(), onChange()]);
        setBusy(false);
      },
    });
  }

  function toggleExempt(subjectID: string, exempt: boolean) {
    const next = exempt
      ? [...data!.exempt_subjects.filter((s) => s !== subjectID), subjectID]
      : data!.exempt_subjects.filter((s) => s !== subjectID);
    return update(() =>
      examSurveyParticipantUpdate(survey.id, participant.profile.handle, {
        exempt_subjects: next,
      }),
    );
  }

  const statuses = new Map(data.statuses.map((s) => [s.subject_id, s.status]));
  const protocols = new Map(data.protocols.map((x) => [x.subject_id, x]));

  return (
    <LStack gap="4" w="full">
      <HStack gap="3" fontSize="xs" color="fg.subtle" flexWrap="wrap">
        <styled.span>{p.source[data.source]}</styled.span>
        {data.deposit_refunded_at && (
          <styled.span>
            {p.deposit}{" "}
            {fill(p.depositBy, {
              name: data.deposit_refunded_by?.name ?? "–",
              date: formatDateTime(data.deposit_refunded_at),
            })}
          </styled.span>
        )}
      </HStack>

      <LStack gap="2" w="full">
        {survey.subjects.map((subject) => (
          <SubjectSection
            key={subject.id}
            subject={subject}
            status={statuses.get(subject.id) ?? "open"}
            protocol={protocols.get(subject.id)}
            fields={config.fields}
            exempt={data.exempt_subjects.includes(subject.id)}
            busy={busy}
            onExempt={(checked) => void toggleExempt(subject.id, checked)}
          />
        ))}
      </LStack>

      {!closed && (
        <HStack
          justify="end"
          w="full"
          pt="3"
          borderTopWidth="thin"
          borderColor="border.subtle"
        >
          <Button
            size="xs"
            variant="subtle"
            colorPalette="red"
            disabled={busy}
            onClick={() =>
              update(() =>
                examSurveyParticipantRemove(
                  survey.id,
                  participant.profile.handle,
                ),
              )
            }
          >
            <MemberRemoveIcon />
            {p.remove}
          </Button>
        </HStack>
      )}
    </LStack>
  );
}

const statusBorder = {
  open: "border.subtle",
  draft: "border.warning",
  submitted: "border.success",
  exempt: "border.info",
} as const satisfies Record<ExamSubjectStatus, string>;

type SubjectSectionProps = {
  subject: ExamSubject;
  status: ExamSubjectStatus;
  protocol: ExamProtocol | undefined;
  fields: ExamField[];
  exempt: boolean;
  busy: boolean;
  onExempt: (exempt: boolean) => void;
};

function SubjectSection({
  subject,
  status,
  protocol,
  fields,
  exempt,
  busy,
  onExempt,
}: SubjectSectionProps) {
  const t = useTranslation();
  const p = t.examProtocols.participants;
  const [open, setOpen] = useState(false);

  return (
    <LStack
      gap="0"
      w="full"
      data-subject={subject.id}
      borderWidth="thin"
      borderLeftWidth="thick"
      borderColor="border.subtle"
      borderLeftColor={statusBorder[status]}
      borderRadius="l2"
      overflow="hidden"
    >
      <WStack gap="2" px="3" py="2" flexWrap="wrap" bg="bg.subtle">
        <styled.button
          type="button"
          display="flex"
          alignItems="center"
          gap="2"
          flexGrow="1"
          minW="0"
          cursor="pointer"
          textAlign="left"
          aria-expanded={open}
          onClick={() => setOpen((o) => !o)}
        >
          {open ? (
            <ChevronUpIcon w="4" h="4" flexShrink="0" />
          ) : (
            <ChevronDownIcon w="4" h="4" flexShrink="0" />
          )}
          <styled.span fontWeight="semibold">{subject.name}</styled.span>
          <SubjectStatusBadge status={status} />
        </styled.button>
        <Switch
          size="sm"
          disabled={busy}
          checked={exempt}
          title={p.exemptHelp}
          onCheckedChange={({ checked }) => onExempt(checked)}
        >
          {p.exempt}
        </Switch>
      </WStack>

      {open && (
        <Box
          w="full"
          px="3"
          py="2"
          borderTopWidth="thin"
          borderColor="border.subtle"
        >
          {protocol ? (
            <styled.dl
              display="grid"
              gridTemplateColumns={{ base: "1fr", md: "auto 1fr" }}
              columnGap="3"
              rowGap="1"
              fontSize="sm"
            >
              {fields.map((f) => {
                const value = formatAnswer(f, protocol);
                if (!value) return null;
                return (
                  <Box key={f.id} display="contents">
                    <styled.dt fontWeight="semibold">{f.label}</styled.dt>
                    <styled.dd whiteSpace="pre-wrap" fontStyle="italic">
                      {value}
                    </styled.dd>
                  </Box>
                );
              })}
            </styled.dl>
          ) : (
            <styled.p fontSize="sm" color="fg.subtle">
              {p.noProtocol}
            </styled.p>
          )}
        </Box>
      )}
    </LStack>
  );
}
