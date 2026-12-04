"use client";

import { FormEvent, ReactNode, useState } from "react";

import { handle } from "@/api/client";
import {
  examSurveyViewerUpdate,
  useExamSurveyGet,
} from "@/api/openapi-client/exam-protocols";
import { ExamSurvey, ExamSurveyStatus } from "@/api/openapi-schema";
import { Unready } from "@/components/site/Unready";
import { Button } from "@/components/ui/button";
import { FormControl } from "@/components/ui/FormControl";
import { FormLabel } from "@/components/ui/FormLabel";
import { Heading } from "@/components/ui/heading";
import { Input } from "@/components/ui/input";
import { fill } from "@/lib/exam-protocol/format";
import { useTranslation } from "@/lib/i18n";
import { CardBox, HStack, LStack, styled } from "@/styled-system/jsx";

const MAX_LENGTH = 50;

export function needsFirstName(survey: ExamSurvey) {
  return (
    survey.viewer.participant &&
    survey.status === ExamSurveyStatus.open &&
    !survey.viewer.first_name
  );
}

type FormProps = {
  survey: ExamSurvey;
  onSaved: (survey: ExamSurvey) => void;
  onCancel?: () => void;
};

export function ExamFirstNameForm({ survey, onSaved, onCancel }: FormProps) {
  const t = useTranslation();
  const f = t.examProtocols.firstName;
  const [name, setName] = useState(survey.viewer.first_name ?? "");
  const [saving, setSaving] = useState(false);
  const valid = name.trim().length > 0;

  async function onSubmit(ev: FormEvent) {
    ev.preventDefault();
    if (!valid) return;
    setSaving(true);
    await handle(
      async () => {
        onSaved(
          await examSurveyViewerUpdate(survey.id, { first_name: name.trim() }),
        );
      },
      { cleanup: async () => setSaving(false) },
    );
  }

  return (
    <CardBox w="full" maxW="breakpoint-sm" data-testid="exam-first-name">
      <styled.form display="flex" flexDir="column" gap="4" onSubmit={onSubmit}>
        <LStack gap="2">
          <Heading size="md">{f.title}</Heading>
          <styled.p fontSize="sm">{f.why}</styled.p>
          <styled.p fontSize="sm" color="fg.muted">
            {f.privacy}
          </styled.p>
        </LStack>

        <FormControl>
          <FormLabel>{f.label}</FormLabel>
          <Input
            name="first_name"
            autoComplete="given-name"
            autoFocus
            maxLength={MAX_LENGTH}
            placeholder={f.placeholder}
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
        </FormControl>

        <HStack gap="2" justify="end">
          {onCancel && (
            <Button type="button" variant="ghost" onClick={onCancel}>
              {t.common.cancel}
            </Button>
          )}
          <Button type="submit" loading={saving} disabled={!valid}>
            {f.submit}
          </Button>
        </HStack>
      </styled.form>
    </CardBox>
  );
}

type GateProps = {
  survey: ExamSurvey;
  onSaved: (survey: ExamSurvey) => void;
  showCurrent?: boolean;
  children: ReactNode;
};

export function ExamFirstNameGate({
  survey,
  onSaved,
  showCurrent,
  children,
}: GateProps) {
  const t = useTranslation();
  const f = t.examProtocols.firstName;
  const [editing, setEditing] = useState(false);

  if (needsFirstName(survey)) {
    return <ExamFirstNameForm survey={survey} onSaved={onSaved} />;
  }

  if (editing) {
    return (
      <ExamFirstNameForm
        survey={survey}
        onSaved={(s) => {
          setEditing(false);
          onSaved(s);
        }}
        onCancel={() => setEditing(false)}
      />
    );
  }

  const current = survey.viewer.first_name;
  const open = survey.status === ExamSurveyStatus.open;

  return (
    <LStack gap="2" w="full">
      {showCurrent && current && open && (
        <HStack gap="2" fontSize="sm" color="fg.muted" flexWrap="wrap">
          <styled.span>{fill(f.current, { name: current })}</styled.span>
          <Button size="xs" variant="ghost" onClick={() => setEditing(true)}>
            {f.change}
          </Button>
        </HStack>
      )}
      {children}
    </LStack>
  );
}

export function ExamFirstNameRouteGate({
  surveyID,
  children,
}: {
  surveyID: string;
  children: ReactNode;
}) {
  const { data: survey, error, mutate } = useExamSurveyGet(surveyID);

  if (!survey) return <Unready error={error} />;

  if (!needsFirstName(survey)) return <>{children}</>;

  return (
    <LStack w="full" alignItems="center">
      <ExamFirstNameForm
        survey={survey}
        onSaved={(s) => void mutate(s, { revalidate: false })}
      />
    </LStack>
  );
}
