"use client";

import { FormEvent, ReactNode, useEffect, useState } from "react";

import { handle } from "@/api/client";
import { examSurveyViewerUpdate } from "@/api/openapi-client/exam-protocols";
import { ExamSurvey, ExamSurveyStatus } from "@/api/openapi-schema";
import { Button } from "@/components/ui/button";
import { FormControl } from "@/components/ui/FormControl";
import { FormLabel } from "@/components/ui/FormLabel";
import { Heading } from "@/components/ui/heading";
import { Input } from "@/components/ui/input";
import { fill } from "@/lib/exam-protocol/format";
import { useTranslation } from "@/lib/i18n";
import { CardBox, HStack, LStack, styled } from "@/styled-system/jsx";

const MAX_LENGTH = 50;

function skipKey(surveyID: string) {
  return `exam-first-name-skipped:${surveyID}`;
}

function useSkipped(surveyID: string) {
  const [skipped, setSkipped] = useState(true);

  useEffect(() => {
    try {
      setSkipped(localStorage.getItem(skipKey(surveyID)) === "1");
    } catch {
      setSkipped(false);
    }
  }, [surveyID]);

  function skip() {
    setSkipped(true);
    try {
      localStorage.setItem(skipKey(surveyID), "1");
    } catch {}
  }

  return [skipped, skip] as const;
}

type FormProps = {
  survey: ExamSurvey;
  onSaved: (survey: ExamSurvey) => void;
  onCancel: () => void;
  cancelLabel: string;
};

function ExamFirstNameForm({
  survey,
  onSaved,
  onCancel,
  cancelLabel,
}: FormProps) {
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
    <CardBox w="full" data-testid="exam-first-name">
      <styled.form display="flex" flexDir="column" gap="3" onSubmit={onSubmit}>
        <LStack gap="2">
          <Heading size="sm">{f.title}</Heading>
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
            maxLength={MAX_LENGTH}
            placeholder={f.placeholder}
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
        </FormControl>

        <HStack gap="2" justify="end">
          <Button type="button" variant="ghost" onClick={onCancel}>
            {cancelLabel}
          </Button>
          <Button type="submit" loading={saving} disabled={!valid}>
            {f.submit}
          </Button>
        </HStack>
      </styled.form>
    </CardBox>
  );
}

type Props = {
  survey: ExamSurvey;
  onSaved: (survey: ExamSurvey) => void;
  children: ReactNode;
};

export function ExamFirstNamePrompt({ survey, onSaved, children }: Props) {
  const t = useTranslation();
  const f = t.examProtocols.firstName;
  const [editing, setEditing] = useState(false);
  const [skipped, skip] = useSkipped(survey.id);

  const current = survey.viewer.first_name;
  const relevant =
    survey.viewer.participant && survey.status === ExamSurveyStatus.open;
  const asking = relevant && !current && !skipped;

  return (
    <LStack gap="3" w="full">
      {relevant && (asking || editing) ? (
        <ExamFirstNameForm
          survey={survey}
          onSaved={(s) => {
            setEditing(false);
            onSaved(s);
          }}
          onCancel={() => (editing ? setEditing(false) : skip())}
          cancelLabel={editing ? t.common.cancel : f.skip}
        />
      ) : (
        relevant && (
          <HStack gap="2" fontSize="sm" color="fg.muted" flexWrap="wrap">
            {current && (
              <styled.span>{fill(f.current, { name: current })}</styled.span>
            )}
            <Button size="xs" variant="ghost" onClick={() => setEditing(true)}>
              {current ? f.change : f.add}
            </Button>
          </HStack>
        )
      )}
      {children}
    </LStack>
  );
}
