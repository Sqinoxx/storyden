"use client";

import { useDeferredValue } from "react";

import { useExamSurveyExaminerList } from "@/api/openapi-client/exam-protocols";
import { ExamAnswer, ExamField, ExamFieldKind } from "@/api/openapi-schema";
import { NativeSelect } from "@/components/marketplace/NativeSelect";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import {
  Draft,
  FIELD_EXAMINER,
  FIELD_GRADE,
  isFieldFilled,
} from "@/lib/exam-protocol/draft";
import { fill } from "@/lib/exam-protocol/format";
import { useTranslation } from "@/lib/i18n";
import { Flex, HStack, LStack, styled } from "@/styled-system/jsx";

import { AutoTextarea } from "./AutoTextarea";

type Props = {
  surveyID: string;
  subjectID: string;
  fields: ExamField[];
  draft: Draft;
  setDraft: (update: (d: Draft) => Draft) => void;
  readOnly: boolean;
  showMissing: boolean;
};

const readOnlyStyle = {
  bg: "bg.muted",
  color: "fg.muted",
  borderStyle: "dashed",
  cursor: "default",
} as const;

const textareaStyle = {
  width: "full",
  minHeight: "24",
  borderWidth: "thin",
  borderRadius: "l2",
  borderColor: "border.default",
  bg: "bg.default",
  padding: "3",
  fontSize: { base: "md", md: "sm" },
  _readOnly: readOnlyStyle,
} as const;

export function ExamProtocolForm({
  surveyID,
  subjectID,
  fields,
  draft,
  setDraft,
  readOnly,
  showMissing,
}: Props) {
  const t = useTranslation();

  function setAnswer(id: string, update: (a: ExamAnswer) => ExamAnswer) {
    setDraft((d) => ({
      ...d,
      answers: { ...d.answers, [id]: update(d.answers[id] ?? {}) },
    }));
  }

  return (
    <LStack gap="5" w="full">
      {fields.map((f) => {
        const invalid = showMissing && f.required && !isFieldFilled(draft, f);
        const inputID = `exam-field-${f.id}`;

        return (
          <LStack
            key={f.id}
            gap="1.5"
            w="full"
            data-field={f.id}
            data-invalid={invalid || undefined}
          >
            <styled.label
              htmlFor={inputID}
              fontWeight="semibold"
              fontSize="sm"
              color={invalid ? "fg.error" : "fg.default"}
            >
              {f.label}{" "}
              {f.hint && (
                <styled.span fontWeight="normal" color="fg.muted">
                  {f.hint}{" "}
                </styled.span>
              )}
              <styled.span fontWeight="normal" color="fg.subtle" fontSize="xs">
                {f.required
                  ? `(${t.examProtocols.required})`
                  : `(${t.examProtocols.optional})`}
              </styled.span>
            </styled.label>

            {f.id === FIELD_EXAMINER ? (
              <ExaminerInput
                id={inputID}
                surveyID={surveyID}
                subjectID={subjectID}
                value={draft.examiner}
                readOnly={readOnly}
                onChange={(examiner) => setDraft((d) => ({ ...d, examiner }))}
              />
            ) : f.id === FIELD_GRADE || f.kind === ExamFieldKind.grade ? (
              <NativeSelect
                id={inputID}
                maxW="48"
                h={{ base: "10", md: "9" }}
                fontSize={{ base: "md", md: "sm" }}
                disabled={readOnly}
                _disabled={readOnlyStyle}
                value={draft.grade?.toString() ?? ""}
                onChange={(e) => {
                  const v = e.target.value;
                  setDraft((d) => ({
                    ...d,
                    grade: v === "" ? undefined : Number(v),
                  }));
                }}
                options={[
                  { value: "", label: t.examProtocols.gradePlaceholder },
                  ...[1, 2, 3, 4, 5].map((n) => ({
                    value: String(n),
                    label: String(n),
                  })),
                ]}
              />
            ) : f.kind === ExamFieldKind.multi ? (
              <MultiField
                id={inputID}
                field={f}
                answer={draft.answers[f.id]}
                readOnly={readOnly}
                onChange={(update) => setAnswer(f.id, update)}
              />
            ) : (
              <>
                <AutoTextarea
                  id={inputID}
                  css={textareaStyle}
                  minHeight={f.id === "questions" ? "64" : "24"}
                  readOnly={readOnly}
                  maxLength={f.max_length}
                  value={draft.answers[f.id]?.text ?? ""}
                  onChange={(e) => {
                    const text = e.target.value;
                    setAnswer(f.id, (a) => ({ ...a, text }));
                  }}
                />
                {!readOnly && (
                  <CharacterCount
                    count={draft.answers[f.id]?.text?.length ?? 0}
                    max={f.max_length}
                  />
                )}
              </>
            )}
          </LStack>
        );
      })}
    </LStack>
  );
}

function MultiField({
  id,
  field,
  answer,
  readOnly,
  onChange,
}: {
  id: string;
  field: ExamField;
  answer?: ExamAnswer;
  readOnly: boolean;
  onChange: (update: (a: ExamAnswer) => ExamAnswer) => void;
}) {
  const t = useTranslation();
  const values = answer?.values ?? [];

  function toggle(option: string, checked: boolean) {
    onChange((a) => {
      const current = a.values ?? [];
      const next = checked
        ? [...current.filter((v) => v !== option), option]
        : current.filter((v) => v !== option);
      return {
        ...a,
        values: field.options.filter((o) => next.includes(o)),
      };
    });
  }

  return (
    <LStack gap="2" w="full">
      <Flex
        direction={{ base: "column", md: "row" }}
        flexWrap="wrap"
        columnGap="4"
        rowGap={{ base: "0", md: "2" }}
        w="full"
      >
        {field.options.map((option) => (
          <Checkbox
            key={option}
            size={{ base: "md", md: "sm" }}
            py={{ base: "2", md: "0" }}
            disabled={readOnly}
            checked={values.includes(option)}
            onCheckedChange={({ checked }) => toggle(option, checked === true)}
          >
            {option}
          </Checkbox>
        ))}
      </Flex>
      <HStack gap="2" w="full">
        <styled.span fontSize="sm" color="fg.muted" flexShrink="0">
          {t.examProtocols.other}:
        </styled.span>
        <Input
          id={id}
          size="sm"
          h={{ base: "10", md: "8" }}
          fontSize={{ base: "md", md: "sm" }}
          readOnly={readOnly}
          _readOnly={readOnlyStyle}
          maxLength={field.max_length}
          placeholder={t.examProtocols.otherPlaceholder}
          value={answer?.other ?? ""}
          onChange={(e) => {
            const other = e.target.value;
            onChange((a) => ({ ...a, other }));
          }}
        />
      </HStack>
    </LStack>
  );
}

function ExaminerInput({
  id,
  surveyID,
  subjectID,
  value,
  readOnly,
  onChange,
}: {
  id: string;
  surveyID: string;
  subjectID: string;
  value: string;
  readOnly: boolean;
  onChange: (v: string) => void;
}) {
  const t = useTranslation();
  const q = useDeferredValue(value.trim());
  const { data } = useExamSurveyExaminerList(
    surveyID,
    { subject_id: subjectID, ...(q ? { q } : {}) },
    { swr: { keepPreviousData: true, enabled: !readOnly } },
  );
  const listID = `${id}-suggestions`;
  const suggestions = (data?.examiners ?? []).filter((e) => e !== value);

  return (
    <>
      <Input
        id={id}
        size="sm"
        h={{ base: "10", md: "8" }}
        fontSize={{ base: "md", md: "sm" }}
        list={listID}
        autoComplete="off"
        autoCapitalize="words"
        enterKeyHint="next"
        readOnly={readOnly}
        _readOnly={readOnlyStyle}
        maxLength={200}
        placeholder={t.examProtocols.examinerPlaceholder}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
      <datalist id={listID}>
        {suggestions.map((e) => (
          <option key={e} value={e} />
        ))}
      </datalist>
    </>
  );
}

const COUNT_THRESHOLD = 0.8;

function CharacterCount({ count, max }: { count: number; max?: number }) {
  const t = useTranslation();
  if (!max || count < max * COUNT_THRESHOLD) return null;
  return (
    <styled.span
      alignSelf="end"
      fontSize="xs"
      color={count >= max ? "fg.error" : "fg.subtle"}
      aria-live="polite"
    >
      {fill(t.examProtocols.characters, {
        count: count.toLocaleString("de-DE"),
        max: max.toLocaleString("de-DE"),
      })}
    </styled.span>
  );
}
