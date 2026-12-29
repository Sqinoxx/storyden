import {
  parseAsArrayOf,
  parseAsBoolean,
  parseAsInteger,
  parseAsString,
  useQueryStates,
} from "nuqs";

import { useProfileList } from "@/api/openapi-client/profiles";
import {
  ProfileStatsResult,
  PublicProfileListResult,
} from "@/api/openapi-schema";
import { parseAsSemester } from "@/components/library/members/MemberFilters/useSemesterFilter";

export type Props = {
  initialResult: PublicProfileListResult;
  initialStats?: ProfileStatsResult;
  query?: string;
  adminModeAvailable?: boolean;
};

export function useMemberIndexScreen({ initialResult, query }: Props) {
  const [filters, setFilters] = useQueryStates({
    page: parseAsInteger.withDefault(1),
    semester: parseAsSemester,
    roles: parseAsArrayOf(parseAsString),
    invited_by: parseAsArrayOf(parseAsString),
    joined: parseAsString,
    sort: parseAsString,
    hide_deleted: parseAsBoolean.withDefault(true),
  });

  const { data, error } = useProfileList(
    {
      q: query,
      page: filters.page.toString(),
      semester: filters.semester ?? undefined,
      roles: filters.roles || undefined,
      invited_by: filters.invited_by || undefined,
      joined: filters.joined || undefined,
      sort: filters.sort || undefined,
    },
    { swr: { fallbackData: initialResult, keepPreviousData: true } },
  );

  if (!data) {
    return {
      ready: false as const,
      error,
    };
  }

  return {
    ready: true as const,
    data,
    hideDeleted: filters.hide_deleted,
    page: filters.page,
    goToPage: (page: number) =>
      setFilters({ page }, { history: "push", scroll: true }),
  };
}
