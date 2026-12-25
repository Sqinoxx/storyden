"use client";

import Link, { useLinkStatus } from "next/link";
import { PropsWithChildren } from "react";

import { Spinner } from "@/components/ui/Spinner";
import { cx } from "@/styled-system/css";
import { styled } from "@/styled-system/jsx";

import styles from "./DriveFolderTile.module.css";

type Props = {
  href: string;
  name: string;
  locked?: boolean;
};

export function DriveFolderTile({
  href,
  name,
  locked,
  children,
}: PropsWithChildren<Props>) {
  return (
    <Link
      href={href}
      title={name}
      className={cx(styles["tile"], locked && styles["locked"])}
    >
      <span className={styles["back"]} />
      <span className={styles["sheet"]} />
      <span className={styles["flap"]} />
      <span className={styles["label"]}>
        <styled.span
          fontSize="sm"
          fontWeight="medium"
          lineClamp="2"
          overflowWrap="anywhere"
        >
          {name}
        </styled.span>
        {children}
      </span>
      <Opening />
    </Link>
  );
}

function Opening() {
  const { pending } = useLinkStatus();
  if (!pending) return null;

  return (
    <span className={styles["opening"]}>
      <Spinner size="sm" />
    </span>
  );
}
