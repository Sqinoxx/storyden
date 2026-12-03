import {
  Control,
  Controller,
  FieldErrors,
  UseFormRegister,
  useFieldArray,
} from "react-hook-form";

import { NativeSelect } from "@/components/marketplace/NativeSelect";
import { Button } from "@/components/ui/button";
import { FormControl } from "@/components/ui/form/FormControl";
import { FormErrorText } from "@/components/ui/form/FormErrorText";
import { FormHelperText } from "@/components/ui/form/FormHelperText";
import { FormLabel } from "@/components/ui/form/FormLabel";
import { IconButton } from "@/components/ui/icon-button";
import { AddIcon } from "@/components/ui/icons/Add";
import { ChevronDownIcon, ChevronUpIcon } from "@/components/ui/icons/Chevron";
import { DeleteIcon } from "@/components/ui/icons/Delete";
import { Input } from "@/components/ui/input";
import { CategoryOption } from "@/lib/exam-protocol/categories";
import { useTranslation } from "@/lib/i18n";
import { CardBox, HStack, LStack, WStack, styled } from "@/styled-system/jsx";

import { Form } from "./useExamProtocolSettings";

type Props = {
  index: number;
  examID: string;
  control: Control<Form>;
  register: UseFormRegister<Form>;
  errors: FieldErrors<Form>;
  categories: CategoryOption[];
  canRemove: boolean;
  onRemove: () => void;
};

export function ExamTypeEditor({
  index,
  examID,
  control,
  register,
  errors,
  categories,
  canRemove,
  onRemove,
}: Props) {
  const t = useTranslation();
  const a = t.examProtocols.admin;
  const subjects = useFieldArray({
    control,
    name: `exams.${index}.subjects`,
    keyName: "key",
  });
  const examErrors = errors.exams?.[index];

  return (
    <CardBox w="full" data-testid="exam-type-editor">
      <LStack gap="3">
        <WStack gap="2" alignItems="end">
          <FormControl>
            <FormLabel>{a.examName}</FormLabel>
            <Input
              size="sm"
              aria-label={a.examName}
              placeholder={a.examNamePlaceholder}
              {...register(`exams.${index}.name`)}
            />
          </FormControl>
          {examID && (
            <styled.code
              fontSize="xs"
              color="fg.muted"
              flexShrink="0"
              pb="2"
              title={a.idHelp}
            >
              {examID}
            </styled.code>
          )}
          <IconButton
            type="button"
            size="sm"
            variant="ghost"
            disabled={!canRemove}
            aria-label={a.removeExam}
            title={a.removeExam}
            onClick={onRemove}
          >
            <DeleteIcon />
          </IconButton>
        </WStack>
        <FormErrorText>{examErrors?.name?.message}</FormErrorText>

        <FormControl>
          <FormLabel>{a.titleTemplate}</FormLabel>
          <Input
            size="sm"
            aria-label={a.titleTemplate}
            {...register(`exams.${index}.titleTemplate`)}
          />
          <FormHelperText>{a.titleTemplateHelp}</FormHelperText>
        </FormControl>

        <FormControl>
          <FormLabel>{a.defaultCategory}</FormLabel>
          <Controller
            control={control}
            name={`exams.${index}.categoryID`}
            render={({ field }) => (
              <NativeSelect
                aria-label={a.defaultCategory}
                value={field.value}
                onChange={(e) => field.onChange(e.target.value)}
                options={[
                  { value: "", label: a.noCategory },
                  ...categories.map((c) => ({
                    value: c.id,
                    label: `${"— ".repeat(c.depth)}${c.name}`,
                  })),
                ]}
              />
            )}
          />
        </FormControl>

        <FormControl>
          <FormLabel>{a.subjects}</FormLabel>
          <LStack gap="2">
            {subjects.fields.map((field, i) => (
              <HStack key={field.key} w="full" gap="2">
                <Input
                  size="sm"
                  aria-label={a.subjectPlaceholder}
                  placeholder={a.subjectPlaceholder}
                  {...register(`exams.${index}.subjects.${i}.name`)}
                />
                {field.id && (
                  <styled.code
                    fontSize="xs"
                    color="fg.muted"
                    flexShrink="0"
                    title={a.idHelp}
                  >
                    {field.id}
                  </styled.code>
                )}
                <IconButton
                  type="button"
                  size="sm"
                  variant="ghost"
                  disabled={i === 0}
                  aria-label={a.moveUp}
                  onClick={() => subjects.move(i, i - 1)}
                >
                  <ChevronUpIcon />
                </IconButton>
                <IconButton
                  type="button"
                  size="sm"
                  variant="ghost"
                  disabled={i === subjects.fields.length - 1}
                  aria-label={a.moveDown}
                  onClick={() => subjects.move(i, i + 1)}
                >
                  <ChevronDownIcon />
                </IconButton>
                <IconButton
                  type="button"
                  size="sm"
                  variant="ghost"
                  disabled={subjects.fields.length <= 1}
                  aria-label={a.removeSubject}
                  onClick={() => subjects.remove(i)}
                >
                  <DeleteIcon />
                </IconButton>
              </HStack>
            ))}
            <Button
              type="button"
              size="sm"
              variant="subtle"
              onClick={() => subjects.append({ id: "", name: "" })}
            >
              <AddIcon /> {a.addSubject}
            </Button>
          </LStack>
          <FormErrorText>
            {examErrors?.subjects?.message ??
              examErrors?.subjects?.root?.message}
          </FormErrorText>
        </FormControl>
      </LStack>
    </CardBox>
  );
}
