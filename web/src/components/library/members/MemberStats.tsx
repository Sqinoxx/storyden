"use client";

import { useProfileStats } from "@/api/openapi-client/profiles";
import { ProfileStatsResult } from "@/api/openapi-schema";
import { useTranslation } from "@/lib/i18n";
import { FINISHED_SEMESTER, UNKNOWN_SEMESTER } from "@/lib/profile/academic";
import { Box, CardBox, HStack, VStack, styled } from "@/styled-system/jsx";

import { useSemesterFilter } from "./MemberFilters/useSemesterFilter";

type Props = {
  initialStats?: ProfileStatsResult;
};

export function MemberStats({ initialStats }: Props) {
  const t = useTranslation();
  const { semester: selected, select, label } = useSemesterFilter();
  const { data } = useProfileStats({
    swr: { fallbackData: initialStats },
  });

  if (!data) {
    return null;
  }

  const fmt = new Intl.NumberFormat();
  const max = Math.max(1, ...data.by_semester.map((p) => p.count));

  function shortLabel(semester: number) {
    if (semester === UNKNOWN_SEMESTER) return t.members.stats.unknownSemester;
    if (semester === FINISHED_SEMESTER) return t.members.stats.finishedSemester;
    return `${semester}.`;
  }

  return (
    <CardBox w="full">
      <VStack alignItems="stretch" gap="4">
        <HStack
          gap="6"
          flexWrap="wrap"
          alignItems="baseline"
          justifyContent="space-between"
        >
          <HStack gap="2" alignItems="baseline">
            <styled.span
              fontSize="3xl"
              fontWeight="bold"
              fontVariantNumeric="tabular-nums"
              lineHeight="tight"
            >
              {fmt.format(data.total)}
            </styled.span>
            <styled.span color="fg.muted">{t.members.stats.total}</styled.span>
          </HStack>

          <HStack gap="6" flexWrap="wrap">
            <Figure value={fmt.format(data.joined_30d)}>
              {t.members.stats.joined30d}
            </Figure>
            <Figure value={fmt.format(data.active_30d)}>
              {t.members.stats.active30d}
            </Figure>
          </HStack>
        </HStack>

        <VStack alignItems="stretch" gap="2">
          <styled.span fontSize="sm" color="fg.subtle" fontWeight="medium">
            {t.members.stats.bySemester}
          </styled.span>

          <HStack gap="1" alignItems="end" w="full">
            {data.by_semester.map((p) => {
              const active = selected === p.semester;
              const dimmed = selected !== null && !active;

              return (
                <styled.button
                  key={p.semester}
                  type="button"
                  display="flex"
                  flexDirection="column"
                  alignItems="center"
                  flex="1"
                  minW="0"
                  gap="1"
                  py="1"
                  borderRadius="sm"
                  cursor="pointer"
                  opacity={dimmed ? "4" : "full"}
                  transitionProperty="[opacity, background-color]"
                  transitionDuration="slow"
                  _hover={{ bg: "bg.muted", opacity: dimmed ? "8" : "full" }}
                  _focusVisible={{
                    outlineWidth: "medium",
                    outlineStyle: "solid",
                    outlineColor: "border.accent",
                  }}
                  _disabled={{ cursor: "default", bg: "transparent" }}
                  title={`${label(p.semester)}: ${p.count}`}
                  aria-label={`${label(p.semester)}: ${p.count}`}
                  aria-pressed={active}
                  disabled={p.count === 0 && !active}
                  onClick={() => select(active ? null : p.semester)}
                >
                  <styled.span
                    fontSize="xs"
                    color={p.count === 0 ? "fg.subtle" : "fg.muted"}
                    fontVariantNumeric="tabular-nums"
                  >
                    {p.count}
                  </styled.span>
                  <Box w="full" h="16" display="flex" alignItems="end">
                    <Box
                      w="full"
                      minH="0.5"
                      borderTopRadius="sm"
                      bg={p.count === 0 ? "bg.muted" : "accent.default"}
                      style={{ height: `${(p.count / max) * 100}%` }}
                    />
                  </Box>
                  <styled.span
                    fontSize="xs"
                    color={active ? "fg.default" : "fg.subtle"}
                    fontWeight={active ? "semibold" : "normal"}
                    whiteSpace="nowrap"
                    overflow="hidden"
                    textOverflow="ellipsis"
                    maxW="full"
                  >
                    {shortLabel(p.semester)}
                  </styled.span>
                </styled.button>
              );
            })}
          </HStack>
        </VStack>
      </VStack>
    </CardBox>
  );
}

function Figure(props: React.PropsWithChildren<{ value: string }>) {
  return (
    <HStack gap="1.5" alignItems="baseline">
      <styled.span
        fontSize="lg"
        fontWeight="semibold"
        fontVariantNumeric="tabular-nums"
      >
        {props.value}
      </styled.span>
      <styled.span fontSize="sm" color="fg.muted">
        {props.children}
      </styled.span>
    </HStack>
  );
}
