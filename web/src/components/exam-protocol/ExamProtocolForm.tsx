"use client";

import { useDeferredValue } from "react";

import { useExamSurveyExaminerList } from "@/api/openapi-client/exam-protocols";
import { ExamAnswer, ExamField, ExamFieldKind } from "@/api/openapi-schema";
import { CheckIcon } from "@/components/ui/icons/Check";
import { Input } from "@/components/ui/input";
import * as ToggleGroup from "@/components/ui/toggle-group";
import {
  Draft,
  FIELD_EXAMINER,
  FIELD_GRADE,
  fieldLabel,
  isFieldFilled,
} from "@/lib/exam-protocol/draft";
import { fill } from "@/lib/exam-protocol/format";
import {
  FIELD_QUESTIONS,
  SectionID,
  groupFields,
} from "@/lib/exam-protocol/sections";
import { useTranslation } from "@/lib/i18n";
import { css } from "@/styled-system/css";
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

const GRADES = [1, 2, 3, 4, 5] as const;

const readOnlyStyle = {
  bg: "bg.muted",
  color: "fg.muted",
  borderStyle: "dashed",
  cursor: "default",
} as const;

const inputStyle = {
  h: { base: "11", md: "10" },
  fontSize: { base: "md", md: "sm" },
  bg: "bg.site",
  borderColor: "border.subtle",
  borderRadius: "xl",
  _readOnly: readOnlyStyle,
} as const;

const textareaStyle = {
  width: "full",
  minHeight: "24",
  borderWidth: "thin",
  borderRadius: "xl",
  borderColor: "border.subtle",
  bg: "bg.site",
  px: "4",
  py: "3",
  fontSize: { base: "md", md: "sm" },
  lineHeight: "relaxed",
  _placeholder: { color: "fg.muted", opacity: "full" },
  _focusVisible: {
    outlineWidth: "medium",
    outlineStyle: "solid",
    outlineColor: "border.outline",
    outlineOffset: "0",
  },
  _readOnly: readOnlyStyle,
} as const;

const fieldCard = css({
  w: "full",
  display: "flex",
  flexDirection: "column",
  gap: "3",
  p: { base: "4", md: "5" },
  bg: "bg.default",
  borderWidth: "thin",
  borderStyle: "solid",
  borderColor: "border.subtle",
  borderRadius: "2xl",
  scrollMarginTop: "24",
  "&[data-invalid]": { borderColor: "border.error" },
});

const otherInput = css({
  w: "full",
  h: { base: "11", md: "9" },
  mt: "1",
  pt: "3",
  borderTopWidth: "thin",
  borderTopStyle: "solid",
  borderColor: "border.subtle",
  bg: "transparent",
  color: "fg.default",
  fontSize: { base: "md", md: "sm" },
  _placeholder: { color: "fg.muted", opacity: "full" },
  _focusVisible: {
    outline: "none",
    borderColor: "border.outline",
  },
  _readOnly: { color: "fg.muted", cursor: "default" },
});

const chipActive = {
  borderColor: "fg.default",
  bg: "fg.default",
  color: "bg.default",
} as const;

const chip = css({
  display: "inline-flex",
  alignItems: "center",
  px: "3.5",
  borderRadius: "full",
  borderWidth: "thin",
  borderStyle: "solid",
  borderColor: "transparent",
  bg: "bg.muted",
  color: "fg.default",
  cursor: "pointer",
  userSelect: "none",
  transitionProperty: "common",
  transitionDuration: "fast",
  _hover: { borderColor: "border.default" },
  gap: "1.5",
  minH: { base: "11", md: "8" },
  maxW: "full",
  fontSize: { base: "md", md: "sm" },
  whiteSpace: "normal",
  textAlign: "left",
  _peerChecked: { ...chipActive, _hover: { borderColor: "fg.default" } },
  _peerFocusVisible: {
    outlineWidth: "medium",
    outlineStyle: "solid",
    outlineColor: "border.accent",
    outlineOffset: "0.5",
  },
  _peerDisabled: {
    cursor: "default",
    color: "fg.muted",
    borderStyle: "dashed",
    borderColor: "border.default",
    bg: "transparent",
    _hover: { borderColor: "border.default" },
  },
  "&:is(:checked + *):is(:disabled + *)": {
    bg: "fg.muted",
    borderColor: "fg.muted",
    borderStyle: "solid",
    color: "bg.default",
  },
});

const gradeItem = css({
  flex: "1",
  fontSize: "md",
  fontWeight: "semibold",
  fontVariantNumeric: "tabular-nums",
  _on: { ...chipActive, _hover: { bg: "fg.default" } },
  _disabled: {
    cursor: "default",
    _on: { bg: "fg.muted", color: "bg.default", _hover: { bg: "fg.muted" } },
  },
});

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
  const e = t.examProtocols;

  function setAnswer(id: string, update: (a: ExamAnswer) => ExamAnswer) {
    setDraft((d) => ({
      ...d,
      answers: { ...d.answers, [id]: update(d.answers[id] ?? {}) },
    }));
  }

  function renderInput(f: ExamField, inputID: string, labelID: string) {
    if (f.id === FIELD_EXAMINER) {
      return (
        <ExaminerInput
          id={inputID}
          surveyID={surveyID}
          subjectID={subjectID}
          value={draft.examiner}
          readOnly={readOnly}
          onChange={(examiner) => setDraft((d) => ({ ...d, examiner }))}
        />
      );
    }

    if (f.id === FIELD_GRADE || f.kind === ExamFieldKind.grade) {
      return (
        <GradeInput
          id={inputID}
          labelID={labelID}
          value={draft.grade}
          readOnly={readOnly}
          onChange={(grade) => setDraft((d) => ({ ...d, grade }))}
        />
      );
    }

    if (f.kind === ExamFieldKind.multi) {
      return (
        <MultiField
          id={inputID}
          labelID={labelID}
          field={f}
          answer={draft.answers[f.id]}
          readOnly={readOnly}
          onChange={(update) => setAnswer(f.id, update)}
        />
      );
    }

    const text = draft.answers[f.id]?.text ?? "";
    const questions = f.id === FIELD_QUESTIONS;
    return (
      <>
        <AutoTextarea
          id={inputID}
          css={textareaStyle}
          minHeight={questions ? { base: "48", md: "64" } : "24"}
          autoCapitalize="sentences"
          placeholder={
            questions && !readOnly ? e.questionsPlaceholder : undefined
          }
          readOnly={readOnly}
          maxLength={f.max_length}
          value={text}
          onChange={(ev) => {
            const value = ev.target.value;
            setAnswer(f.id, (a) => ({ ...a, text: value }));
          }}
        />
        {!readOnly && <CharacterCount count={text.length} max={f.max_length} />}
      </>
    );
  }

  return (
    <LStack gap={{ base: "10", md: "14" }} w="full" data-exam-form>
      {groupFields(fields).map((section) => (
        <styled.section
          key={section.id}
          w="full"
          aria-labelledby={`exam-section-${section.id}`}
        >
          <LStack gap="5" w="full">
            <SectionHeading id={section.id} />
            <styled.div
              w="full"
              display="grid"
              gap="3"
              gridTemplateColumns={
                section.id === "basics"
                  ? {
                      base: "minmax(0, 1fr)",
                      md: "minmax(0, 1.618fr) minmax(0, 1fr)",
                    }
                  : "minmax(0, 1fr)"
              }
            >
              {section.fields.map((f) => {
                const filled = isFieldFilled(draft, f);
                const invalid = showMissing && f.required && !filled;
                const inputID = `exam-field-${f.id}`;
                const labelID = `${inputID}-label`;
                const isGrade =
                  f.id === FIELD_GRADE || f.kind === ExamFieldKind.grade;

                return (
                  <div
                    key={f.id}
                    className={fieldCard}
                    data-field={f.id}
                    data-invalid={invalid || undefined}
                  >
                    <HStack
                      gap="3"
                      w="full"
                      alignItems="start"
                      justifyContent="space-between"
                    >
                      <LStack gap="0.5" minW="0">
                        <HStack gap="2" alignItems="baseline" flexWrap="wrap">
                          <styled.label
                            id={labelID}
                            htmlFor={isGrade ? undefined : inputID}
                            fontWeight="semibold"
                            fontSize="md"
                            lineHeight="tight"
                            color={invalid ? "fg.error" : "fg.default"}
                          >
                            {fieldLabel(f)}
                          </styled.label>
                          {!f.required && (
                            <styled.span fontSize="xs" color="fg.subtle">
                              {e.optional}
                            </styled.span>
                          )}
                        </HStack>
                        {f.hint && (
                          <styled.span fontSize="sm" color="fg.muted">
                            {f.hint.replace(/^\((.*)\)$/, "$1")}
                          </styled.span>
                        )}
                      </LStack>
                      {f.required && filled && (
                        <CheckIcon
                          w="5"
                          h="5"
                          flexShrink="0"
                          color="fg.success"
                          aria-hidden="true"
                        />
                      )}
                    </HStack>

                    {renderInput(f, inputID, labelID)}

                    {invalid && (
                      <styled.span fontSize="sm" color="fg.error">
                        {e.fillIn}
                      </styled.span>
                    )}
                  </div>
                );
              })}
            </styled.div>
          </LStack>
        </styled.section>
      ))}
    </LStack>
  );
}

function SectionHeading({ id }: { id: SectionID }) {
  const t = useTranslation();
  const s = t.examProtocols.sections;
  return (
    <LStack gap="1" px={{ base: "1", md: "0" }}>
      <styled.h2
        id={`exam-section-${id}`}
        fontSize={{ base: "xl", md: "2xl" }}
        fontWeight="semibold"
        lineHeight="tight"
        letterSpacing="tight"
      >
        {s[id]}
      </styled.h2>
      {id === "impression" && (
        <styled.p fontSize="sm" color="fg.muted">
          {s.impressionHelp}
        </styled.p>
      )}
    </LStack>
  );
}

function GradeInput({
  id,
  labelID,
  value,
  readOnly,
  onChange,
}: {
  id: string;
  labelID: string;
  value?: number;
  readOnly: boolean;
  onChange: (grade?: number) => void;
}) {
  const t = useTranslation();
  const names = t.examProtocols.gradeNames;
  const name = value && names[value as keyof typeof names];

  return (
    <LStack gap="1.5" w="full">
      <ToggleGroup.Root
        id={id}
        aria-labelledby={labelID}
        size="lg"
        w="full"
        bg="bg.site"
        disabled={readOnly}
        value={value === undefined ? [] : [String(value)]}
        onValueChange={({ value: next }) =>
          onChange(next[0] ? Number(next[0]) : undefined)
        }
      >
        {GRADES.map((g) => (
          <ToggleGroup.Item
            key={g}
            value={String(g)}
            className={gradeItem}
            aria-label={`${g} – ${names[g]}`}
          >
            {g}
          </ToggleGroup.Item>
        ))}
      </ToggleGroup.Root>
      <styled.span fontSize="sm" color="fg.muted" minH="5" aria-live="polite">
        {name ? `${value} – ${name}` : t.examProtocols.gradePlaceholder}
      </styled.span>
    </LStack>
  );
}

function MultiField({
  id,
  labelID,
  field,
  answer,
  readOnly,
  onChange,
}: {
  id: string;
  labelID: string;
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
    <LStack gap="3" w="full">
      <Flex
        role="group"
        aria-labelledby={labelID}
        flexWrap="wrap"
        gap="2"
        w="full"
      >
        {field.options.map((option) => {
          const checked = values.includes(option);
          return (
            <styled.label key={option} display="inline-flex" maxW="full">
              <styled.input
                type="checkbox"
                className="peer"
                srOnly
                disabled={readOnly}
                checked={checked}
                onChange={(ev) => toggle(option, ev.target.checked)}
              />
              <span className={chip}>
                {checked && (
                  <CheckIcon w="4" h="4" flexShrink="0" aria-hidden="true" />
                )}
                {option}
              </span>
            </styled.label>
          );
        })}
      </Flex>
      <input
        id={id}
        className={otherInput}
        aria-label={`${fieldLabel(field)}: ${t.examProtocols.other}`}
        readOnly={readOnly}
        maxLength={field.max_length}
        placeholder={readOnly ? undefined : t.examProtocols.otherPlaceholder}
        value={answer?.other ?? ""}
        onChange={(ev) => {
          const other = ev.target.value;
          onChange((a) => ({ ...a, other }));
        }}
      />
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
        css={inputStyle}
        list={listID}
        autoComplete="off"
        autoCapitalize="words"
        enterKeyHint="next"
        readOnly={readOnly}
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
