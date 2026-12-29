import { parseAsInteger, parseAsNumberLiteral, useQueryStates } from "nuqs";

import { useTranslation } from "@/lib/i18n";
import {
  FINISHED_SEMESTER,
  SEMESTER_FILTER_OPTIONS,
  UNKNOWN_SEMESTER,
  formatSemester,
} from "@/lib/profile/academic";

export const parseAsSemester = parseAsNumberLiteral(SEMESTER_FILTER_OPTIONS);

export function useSemesterFilter() {
  const t = useTranslation();
  const [{ semester }, setFilters] = useQueryStates({
    semester: parseAsSemester,
    page: parseAsInteger,
  });

  function select(value: number | null) {
    setFilters({ semester: value, page: null });
  }

  function label(value: number) {
    if (value === UNKNOWN_SEMESTER) return t.profile.semesterUnset;
    if (value === FINISHED_SEMESTER) return t.members.stats.finishedSemester;
    return formatSemester(value);
  }

  return { semester, select, label };
}
