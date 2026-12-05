"use client";

import { useState } from "react";

import { handle } from "@/api/client";
import {
  examSurveyUpdate,
  useExamProtocolConfigGet,
} from "@/api/openapi-client/exam-protocols";
import {
  ExamSubject,
  ExamSurvey,
  ExamSurveyMutableProps,
  ExamSurveyStatus,
} from "@/api/openapi-schema";
import { FormControl } from "@/components/ui/FormControl";
import { FormHelperText } from "@/components/ui/FormHelperText";
import { FormLabel } from "@/components/ui/FormLabel";
import { Button } from "@/components/ui/button";
import { IconButton } from "@/components/ui/icon-button";
import { AddIcon } from "@/components/ui/icons/Add";
import { ChevronDownIcon, ChevronUpIcon } from "@/components/ui/icons/Chevron";
import { DeleteIcon } from "@/components/ui/icons/Delete";
import { Input } from "@/components/ui/input";
import { allSubjects } from "@/lib/exam-protocol/subjects";
import { useTranslation } from "@/lib/i18n";
import { CardBox, HStack, LStack, WStack, styled } from "@/styled-system/jsx";

import { ExamSurveyDelete } from "./ExamSurveyDelete";

type Props = {
  survey: ExamSurvey;
  onChange: () => void;
};

export function ExamSurveySettings({ survey, onChange }: Props) {
  const t = useTranslation();
  const e = t.examProtocols;
  const s = e.settings;
  const a = e.admin;
  const { data: config } = useExamProtocolConfigGet();
  const closed = survey.status === ExamSurveyStatus.closed;

  const [title, setTitle] = useState(survey.title);
  const [footer, setFooter] = useState(survey.footer);
  const [subjects, setSubjects] = useState<ExamSubject[]>(survey.subjects);
  const [busy, setBusy] = useState(false);

  const available = allSubjects(config?.exams ?? []).filter(
    (c) => !subjects.some((x) => x.id === c.id),
  );

  async function save(patch: ExamSurveyMutableProps) {
    setBusy(true);
    await handle(
      async () => {
        await examSurveyUpdate(survey.id, patch);
      },
      {
        promiseToast: {
          loading: t.toasts.savingSettings,
          success: t.toasts.settingsSaved,
        },
        cleanup: async () => {
          onChange();
          setBusy(false);
        },
      },
    );
  }

  function move(index: number, by: number) {
    setSubjects((prev) => {
      const next = [...prev];
      const [item] = next.splice(index, 1);
      if (item) next.splice(index + by, 0, item);
      return next;
    });
  }

  return (
    <LStack gap="4" w="full" pt="2">
      <CardBox w="full">
        <LStack gap="4">
          <FormControl>
            <FormLabel>{e.surveyTitle}</FormLabel>
            <Input
              value={title}
              maxLength={200}
              onChange={(ev) => setTitle(ev.target.value)}
            />
          </FormControl>

          <FormControl>
            <FormLabel>{e.footer}</FormLabel>
            <Input
              value={footer}
              maxLength={200}
              onChange={(ev) => setFooter(ev.target.value)}
            />
          </FormControl>

          <FormControl>
            <FormLabel>{e.subjects}</FormLabel>
            <FormHelperText>{s.subjectsHelp}</FormHelperText>
            <LStack gap="2" mt="2">
              {subjects.map((subject, index) => (
                <HStack key={subject.id} w="full" gap="2">
                  <Input
                    size="sm"
                    value={subject.name}
                    maxLength={64}
                    onChange={(ev) => {
                      const name = ev.target.value;
                      setSubjects((prev) =>
                        prev.map((x) =>
                          x.id === subject.id ? { ...x, name } : x,
                        ),
                      );
                    }}
                  />
                  <IconButton
                    type="button"
                    size="sm"
                    variant="ghost"
                    disabled={index === 0}
                    aria-label={a.moveUp}
                    onClick={() => move(index, -1)}
                  >
                    <ChevronUpIcon />
                  </IconButton>
                  <IconButton
                    type="button"
                    size="sm"
                    variant="ghost"
                    disabled={index === subjects.length - 1}
                    aria-label={a.moveDown}
                    onClick={() => move(index, 1)}
                  >
                    <ChevronDownIcon />
                  </IconButton>
                  <IconButton
                    type="button"
                    size="sm"
                    variant="ghost"
                    disabled={subjects.length <= 1}
                    aria-label={a.removeSubject}
                    onClick={() =>
                      setSubjects((prev) =>
                        prev.filter((x) => x.id !== subject.id),
                      )
                    }
                  >
                    <DeleteIcon />
                  </IconButton>
                </HStack>
              ))}
              {available.length > 0 && (
                <HStack gap="2" flexWrap="wrap">
                  {available.map((c) => (
                    <Button
                      key={c.id}
                      type="button"
                      size="xs"
                      variant="subtle"
                      onClick={() => setSubjects((prev) => [...prev, c])}
                    >
                      <AddIcon /> {c.name}
                    </Button>
                  ))}
                </HStack>
              )}
            </LStack>
          </FormControl>

          <HStack justify="end">
            <Button
              loading={busy}
              disabled={!title.trim() || subjects.length === 0}
              onClick={() =>
                save({ title: title.trim(), footer: footer.trim(), subjects })
              }
            >
              {t.common.save}
            </Button>
          </HStack>
        </LStack>
      </CardBox>

      <CardBox w="full">
        <WStack gap="3" flexWrap="wrap">
          <styled.p fontSize="sm" color="fg.muted" flex="1" minW="48">
            {s.closeHelp}
          </styled.p>
          <Button
            variant="outline"
            colorPalette={closed ? "gray" : "red"}
            loading={busy}
            onClick={() =>
              save({
                status: closed
                  ? ExamSurveyStatus.open
                  : ExamSurveyStatus.closed,
              })
            }
          >
            {closed ? s.reopen : s.close}
          </Button>
        </WStack>
      </CardBox>

      <ExamSurveyDelete survey={survey} />
    </LStack>
  );
}
