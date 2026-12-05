import { ExamSubjectStatus } from "@/api/openapi-schema";
import { Badge } from "@/components/ui/badge";
import { useTranslation } from "@/lib/i18n";
import { css } from "@/styled-system/css";
import { styled } from "@/styled-system/jsx";

const badgeTone = {
  open: undefined,
  draft: css({
    bg: "bg.warning",
    borderColor: "border.warning",
    color: "fg.warning",
  }),
  submitted: css({
    bg: "bg.success",
    borderColor: "border.success",
    color: "fg.success",
  }),
  exempt: css({
    bg: "bg.info",
    borderColor: "border.info",
    color: "fg.info",
  }),
} as const satisfies Record<ExamSubjectStatus, string | undefined>;

export const subjectSegmentStyle = {
  open: css({ bg: "border.default" }),
  draft: css({ bg: "fg.warning" }),
  submitted: css({ bg: "fg.success" }),
  exempt: css({ bg: "fg.success" }),
} as const satisfies Record<ExamSubjectStatus, string>;

export function SubjectStatusBadge({ status }: { status: ExamSubjectStatus }) {
  const t = useTranslation();
  return (
    <Badge
      size="sm"
      variant="subtle"
      className={badgeTone[status]}
      data-status={status}
    >
      {t.examProtocols.status[status]}
    </Badge>
  );
}

const dot = {
  open: css({ bg: "fg.subtle" }),
  draft: css({ bg: "fg.warning" }),
  submitted: css({ bg: "fg.success" }),
  exempt: css({ bg: "fg.info" }),
} as const satisfies Record<ExamSubjectStatus, string>;

export function SubjectStatusDot({ status }: { status: ExamSubjectStatus }) {
  const t = useTranslation();
  return (
    <styled.span
      className={dot[status]}
      data-subject-status={status}
      w="2"
      h="2"
      borderRadius="full"
      flexShrink="0"
      title={t.examProtocols.status[status]}
      aria-label={t.examProtocols.status[status]}
    />
  );
}
