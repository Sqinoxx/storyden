"use client";

import { useRouter } from "next/navigation";
import { useMemo, useState } from "react";

import { handle } from "@/api/client";
import { useAccessPassList } from "@/api/openapi-client/access";
import { useCategoryList } from "@/api/openapi-client/categories";
import {
  examSurveyCreate,
  useExamProtocolConfigGet,
} from "@/api/openapi-client/exam-protocols";
import { NativeSelect } from "@/components/marketplace/NativeSelect";
import { ModalDrawer } from "@/components/site/Modaldrawer/Modaldrawer";
import { FormControl } from "@/components/ui/FormControl";
import { FormHelperText } from "@/components/ui/FormHelperText";
import { FormLabel } from "@/components/ui/FormLabel";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { lockedCategoryOptions } from "@/lib/exam-protocol/categories";
import { fill } from "@/lib/exam-protocol/format";
import { useTranslation } from "@/lib/i18n";
import { HStack, LStack, styled } from "@/styled-system/jsx";

type Props = {
  isOpen: boolean;
  onClose: () => void;
  categoryID?: string;
};

export function ExamSurveyStartDialog(props: Props) {
  const t = useTranslation();
  return (
    <ModalDrawer
      isOpen={props.isOpen}
      onClose={props.onClose}
      title={t.examProtocols.startTitle}
    >
      {props.isOpen && <StartForm {...props} />}
    </ModalDrawer>
  );
}

type Season = "spring" | "autumn";

const SEMESTER: Record<Season, string> = {
  spring: "Frühjahr",
  autumn: "Herbst",
};

function StartForm({ onClose, categoryID }: Props) {
  const t = useTranslation();
  const e = t.examProtocols;
  const router = useRouter();
  const { data: categoryData } = useCategoryList();
  const { data: passData } = useAccessPassList();
  const { data: config } = useExamProtocolConfigGet();

  const now = new Date();
  const [season, setSeason] = useState<Season>(
    now.getMonth() < 6 ? "spring" : "autumn",
  );
  const [year, setYear] = useState(now.getFullYear());
  const [examID, setExamID] = useState<string | undefined>();
  const [title, setTitle] = useState<string | undefined>();
  const [footer, setFooter] = useState<string | undefined>();
  const [category, setCategory] = useState(categoryID ?? "");
  const [excluded, setExcluded] = useState<Set<string>>(new Set());
  const [busy, setBusy] = useState(false);

  const options = useMemo(
    () =>
      lockedCategoryOptions(
        categoryData?.categories ?? [],
        passData?.passes ?? [],
      ),
    [categoryData, passData],
  );

  const exams = config?.exams ?? [];
  const exam =
    exams.find((x) => x.id === examID) ??
    exams.find((x) => categoryID && x.category_id === categoryID) ??
    exams[0];
  const resolvedTitle =
    title ??
    fill(exam?.title_template ?? "", {
      semester: SEMESTER[season],
      jahr: year,
    }).trim();
  const resolvedFooter = footer ?? fill(e.footerTemplate, { year });
  const subjects = (exam?.subjects ?? []).filter((s) => !excluded.has(s.id));
  const examCategory = options.some((o) => o.id === exam?.category_id)
    ? exam?.category_id
    : undefined;
  const selectedCategory = category || examCategory || options[0]?.id || "";

  function pickExam(id: string) {
    setExamID(id);
    setTitle(undefined);
    setExcluded(new Set());
    setCategory(categoryID ?? "");
  }

  async function onStart() {
    setBusy(true);
    await handle(
      async () => {
        const s = await examSurveyCreate({
          category_id: selectedCategory,
          title: resolvedTitle.trim(),
          footer: resolvedFooter.trim(),
          subjects,
        });
        onClose();
        router.push(`/gedankenprotokolle/${s.id}`);
      },
      { cleanup: async () => setBusy(false) },
    );
  }

  return (
    <LStack gap="4" w="full">
      <styled.p color="fg.muted" fontSize="sm">
        {e.startHelp}
      </styled.p>

      {exams.length > 1 && (
        <FormControl>
          <FormLabel>{e.exam}</FormLabel>
          <NativeSelect
            name="exam"
            aria-label={e.exam}
            value={exam?.id ?? ""}
            onChange={(ev) => pickExam(ev.target.value)}
            options={exams.map((x) => ({ value: x.id, label: x.name }))}
          />
        </FormControl>
      )}

      <FormControl>
        <FormLabel>{e.category}</FormLabel>
        {options.length > 0 ? (
          <NativeSelect
            name="category"
            aria-label={e.category}
            value={selectedCategory}
            onChange={(ev) => setCategory(ev.target.value)}
            options={options.map((o) => ({
              value: o.id,
              label: `${"— ".repeat(o.depth)}${o.name}`,
            }))}
          />
        ) : (
          <styled.p color="fg.warning" fontSize="sm">
            {e.noLockedCategories}
          </styled.p>
        )}
        <FormHelperText>{e.categoryHelp}</FormHelperText>
      </FormControl>

      <HStack gap="3" w="full">
        <FormControl>
          <FormLabel>{e.season}</FormLabel>
          <NativeSelect
            name="season"
            aria-label={e.season}
            value={season}
            onChange={(ev) => setSeason(ev.target.value as Season)}
            options={[
              { value: "spring", label: e.spring },
              { value: "autumn", label: e.autumn },
            ]}
          />
        </FormControl>
        <FormControl>
          <FormLabel>{e.year}</FormLabel>
          <Input
            type="number"
            name="year"
            aria-label={e.year}
            value={year}
            min={2000}
            max={2100}
            onChange={(ev) => setYear(Number(ev.target.value) || year)}
          />
        </FormControl>
      </HStack>

      <FormControl>
        <FormLabel>{e.surveyTitle}</FormLabel>
        <Input
          name="title"
          aria-label={e.surveyTitle}
          value={resolvedTitle}
          maxLength={200}
          onChange={(ev) => setTitle(ev.target.value)}
        />
      </FormControl>

      <FormControl>
        <FormLabel>{e.footer}</FormLabel>
        <Input
          name="footer"
          aria-label={e.footer}
          value={resolvedFooter}
          maxLength={200}
          onChange={(ev) => setFooter(ev.target.value)}
        />
      </FormControl>

      <FormControl>
        <FormLabel>{e.subjects}</FormLabel>
        <LStack gap="1">
          {exam?.subjects.map((s) => (
            <Checkbox
              key={s.id}
              size="sm"
              checked={!excluded.has(s.id)}
              onCheckedChange={({ checked }) =>
                setExcluded((prev) => {
                  const next = new Set(prev);
                  if (checked === true) next.delete(s.id);
                  else next.add(s.id);
                  return next;
                })
              }
            >
              {s.name}
            </Checkbox>
          ))}
        </LStack>
      </FormControl>

      <HStack justify="end" w="full" gap="2">
        <Button variant="ghost" onClick={onClose}>
          {t.common.cancel}
        </Button>
        <Button
          onClick={onStart}
          loading={busy}
          disabled={
            !selectedCategory || subjects.length === 0 || !resolvedTitle.trim()
          }
        >
          {e.start}
        </Button>
      </HStack>
    </LStack>
  );
}
