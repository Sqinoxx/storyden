"use client";

import { Button } from "@/components/ui/button";
import { CheckIcon } from "@/components/ui/icons/Check";
import { FilterIcon } from "@/components/ui/icons/Filter";
import * as Menu from "@/components/ui/menu";
import { useTranslation } from "@/lib/i18n";
import { SEMESTER_FILTER_OPTIONS } from "@/lib/profile/academic";
import { HStack } from "@/styled-system/jsx";

import { useSemesterFilter } from "./useSemesterFilter";

export function SemesterFilter() {
  const t = useTranslation();
  const { semester, select, label } = useSemesterFilter();

  const options = [
    { value: null, label: t.members.allSemesters },
    ...SEMESTER_FILTER_OPTIONS.map((value) => ({ value, label: label(value) })),
  ];

  return (
    <Menu.Root positioning={{ placement: "bottom-start" }} lazyMount>
      <Menu.Trigger asChild>
        <Button
          variant={semester === null ? "subtle" : "solid"}
          size="sm"
          flexShrink="0"
          aria-label={t.members.filterSemester}
        >
          <HStack gap="1">
            <FilterIcon />
            {semester === null ? t.members.semester : label(semester)}
          </HStack>
        </Button>
      </Menu.Trigger>

      <Menu.Positioner>
        <Menu.Content minW="48" maxH="80" overflowY="auto">
          <Menu.ItemGroup id="semester-options">
            {options.map((option) => (
              <Menu.Item
                key={option.value ?? "all"}
                value={String(option.value ?? "all")}
                onClick={() => select(option.value)}
              >
                <HStack gap="2" justify="space-between" w="full">
                  <span>{option.label}</span>
                  {semester === option.value && <CheckIcon />}
                </HStack>
              </Menu.Item>
            ))}
          </Menu.ItemGroup>
        </Menu.Content>
      </Menu.Positioner>
    </Menu.Root>
  );
}
