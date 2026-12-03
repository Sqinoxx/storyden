import { ExamSubjectStatus } from "@/api/openapi-schema";
import { Badge } from "@/components/ui/badge";
import { useTranslation } from "@/lib/i18n";

const palette = {
  open: "gray",
  draft: "orange",
  submitted: "green",
  exempt: "blue",
} as const satisfies Record<ExamSubjectStatus, string>;

export function SubjectStatusBadge({ status }: { status: ExamSubjectStatus }) {
  const t = useTranslation();
  return (
    <Badge
      size="sm"
      variant="subtle"
      colorPalette={palette[status]}
      data-status={status}
    >
      {t.examProtocols.status[status]}
    </Badge>
  );
}
