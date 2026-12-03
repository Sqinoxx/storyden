"use client";

import { useState } from "react";
import { toast } from "sonner";

import { handle } from "@/api/client";
import {
  useExamProtocolConfigGet,
  useExamProtocolListSelf,
  useExamSurveyGet,
} from "@/api/openapi-client/exam-protocols";
import {
  ExamField,
  ExamProtocol,
  ExamSubject,
  ExamSurvey,
  ExamSurveyStatus,
} from "@/api/openapi-schema";
import { ExamProtocolForm } from "@/components/exam-protocol/ExamProtocolForm";
import { SaveIndicator } from "@/components/exam-protocol/SaveIndicator";
import { SubjectStatusBadge } from "@/components/exam-protocol/SubjectStatusBadge";
import { useProtocolAutosave } from "@/components/exam-protocol/useProtocolAutosave";
import { Unready } from "@/components/site/Unready";
import * as Alert from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Heading } from "@/components/ui/heading";
import { ArrowLeftIcon } from "@/components/ui/icons/Arrow";
import { WarningIcon } from "@/components/ui/icons/Warning";
import { LinkButton } from "@/components/ui/link-button";
import { fieldLabel, missingFields } from "@/lib/exam-protocol/draft";
import { fill } from "@/lib/exam-protocol/format";
import { useTranslation } from "@/lib/i18n";
import { CardBox, HStack, LStack, WStack, styled } from "@/styled-system/jsx";

type Props = {
  surveyID: string;
  subjectID: string;
};

export function ExamProtocolEditorScreen({ surveyID, subjectID }: Props) {
  const t = useTranslation();
  const {
    data: survey,
    error,
    mutate: mutateSurvey,
  } = useExamSurveyGet(surveyID);
  const { data: config, error: configError } = useExamProtocolConfigGet();
  const {
    data: own,
    error: ownError,
    mutate: mutateOwn,
  } = useExamProtocolListSelf(surveyID, {
    swr: { revalidateOnFocus: false },
  });

  if (!survey || !config || !own) {
    return <Unready error={error ?? configError ?? ownError} />;
  }

  const subject = survey.subjects.find((s) => s.id === subjectID);
  if (!subject) {
    return <Unready error={new Error(t.examProtocols.pickSubject)} />;
  }

  const protocol = own.protocols.find((p) => p.subject_id === subjectID);

  function onSaved(p: ExamProtocol) {
    void mutateOwn(
      (current) =>
        current && {
          ...current,
          protocols: [
            ...current.protocols.filter((x) => x.subject_id !== p.subject_id),
            p,
          ],
        },
      { revalidate: false },
    );
  }

  return (
    <Editor
      key={subjectID}
      survey={survey}
      subject={subject}
      fields={config.fields}
      initial={protocol}
      onSaved={onSaved}
      onSubmitted={() => void mutateSurvey()}
    />
  );
}

function Editor({
  survey,
  subject,
  fields,
  initial,
  onSaved,
  onSubmitted,
}: {
  survey: ExamSurvey;
  subject: ExamSubject;
  fields: ExamField[];
  initial?: ExamProtocol;
  onSaved: (p: ExamProtocol) => void;
  onSubmitted: () => void;
}) {
  const t = useTranslation();
  const e = t.examProtocols;
  const closed = survey.status === ExamSurveyStatus.closed;
  const readOnly = closed || !survey.viewer.participant;
  const [showMissing, setShowMissing] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  const { draft, setDraft, protocol, state, submit } = useProtocolAutosave({
    surveyID: survey.id,
    subjectID: subject.id,
    initial,
    readOnly,
    onSaved,
  });

  const missing = missingFields(draft, fields);
  const status = protocol?.status ?? "open";
  const submitted = status === "submitted";

  async function onSubmit() {
    setShowMissing(true);
    if (missing.length > 0) {
      toast.error(
        fill(e.missing, { fields: missing.map(fieldLabel).join(", ") }),
      );
      document
        .querySelector(`[data-field="${missing[0]?.id}"]`)
        ?.scrollIntoView({ behavior: "smooth", block: "center" });
      return;
    }

    setSubmitting(true);
    await handle(
      async () => {
        await submit();
        toast.success(e.submitted);
        onSubmitted();
      },
      { cleanup: async () => setSubmitting(false) },
    );
  }

  return (
    <LStack gap="4" w="full" maxW="breakpoint-md" mx="auto">
      <LinkButton
        href={`/gedankenprotokolle/${survey.id}`}
        size="xs"
        variant="ghost"
      >
        <ArrowLeftIcon /> {e.back}
      </LinkButton>

      <WStack alignItems="start" flexWrap="wrap" gap="2">
        <LStack gap="1">
          <styled.p color="fg.muted" fontSize="sm">
            {survey.title}
          </styled.p>
          <HStack gap="2">
            <Heading size="lg">{subject.name}</Heading>
            <SubjectStatusBadge status={status} />
          </HStack>
        </LStack>
        <SaveIndicator state={state} />
      </WStack>

      {closed && (
        <Alert.Root>
          <Alert.Content>
            <Alert.Description>{e.surveyClosed}</Alert.Description>
          </Alert.Content>
        </Alert.Root>
      )}

      {state === "conflict" && (
        <Alert.Root colorPalette="red">
          <Alert.Icon asChild>
            <WarningIcon />
          </Alert.Icon>
          <Alert.Content>
            <Alert.Description>{e.conflict}</Alert.Description>
          </Alert.Content>
          <Button size="xs" variant="outline" onClick={() => location.reload()}>
            {e.reload}
          </Button>
        </Alert.Root>
      )}

      <CardBox w="full">
        <ExamProtocolForm
          surveyID={survey.id}
          subjectID={subject.id}
          fields={fields}
          draft={draft}
          setDraft={setDraft}
          readOnly={readOnly}
          showMissing={showMissing}
        />
      </CardBox>

      {!readOnly && (
        <WStack
          position="sticky"
          bottom="0"
          py="3"
          bg="bg.default"
          borderTopWidth="thin"
          borderColor="border.subtle"
          flexWrap="wrap"
          gap="2"
        >
          <styled.p
            fontSize="sm"
            color={showMissing && missing.length > 0 ? "fg.error" : "fg.muted"}
          >
            {missing.length > 0
              ? fill(e.missing, { fields: missing.map(fieldLabel).join(", ") })
              : submitted
                ? e.submittedHint
                : ""}
          </styled.p>
          <HStack gap="2">
            <SaveIndicator state={state} />
            <Button
              onClick={onSubmit}
              loading={submitting}
              disabled={state === "conflict"}
            >
              {submitted ? e.resubmit : e.submit}
            </Button>
          </HStack>
        </WStack>
      )}
    </LStack>
  );
}
