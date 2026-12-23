import Link from "next/link";
import { ReactNode } from "react";

import { StatisticsSubjectKind } from "@/api/openapi-schema";

import styles from "./center.module.css";

import { useSubjectLink } from "./useFilters";

export function SubjectName({
  kind,
  subjectKey,
  known,
  path,
  children,
}: {
  kind: string | undefined;
  subjectKey: string | undefined;
  known: boolean;
  path?: string;
  children: ReactNode;
}) {
  const { open } = useSubjectLink();

  if (known && subjectKey && kind && kind in StatisticsSubjectKind) {
    return (
      <button
        type="button"
        className={styles["subjectName"]}
        onClick={() =>
          open({ kind: kind as StatisticsSubjectKind, key: subjectKey })
        }
      >
        {children}
      </button>
    );
  }
  if (path) return <Link href={path}>{children}</Link>;
  return <>{children}</>;
}
