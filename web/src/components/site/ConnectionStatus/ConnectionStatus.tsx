"use client";

import { Portal } from "@ark-ui/react";
import { Check } from "lucide-react";
import { useEffect, useState } from "react";

import {
  ConnectionState,
  retryConnection,
  useConnection,
  watchConnection,
} from "@/lib/connection/connection";
import { useTranslation } from "@/lib/i18n";
import { HStack, styled } from "@/styled-system/jsx";

import styles from "./ConnectionStatus.module.css";

function useSecondsLeft(retryAt: number, seconds: number) {
  const [left, setLeft] = useState(seconds);

  useEffect(() => {
    const update = () =>
      setLeft(Math.max(0, Math.ceil((retryAt - Date.now()) / 1_000)));

    update();
    const interval = setInterval(update, 250);
    return () => clearInterval(interval);
  }, [retryAt]);

  return left;
}

function Ring({ fraction, checking }: { fraction: number; checking?: boolean }) {
  return (
    <svg
      className={checking ? `${styles["ring"]} ${styles["checking"]}` : styles["ring"]}
      viewBox="0 0 20 20"
      aria-hidden
    >
      <circle className={styles["track"]} cx="10" cy="10" r="8" />
      <circle
        className={styles["remaining"]}
        cx="10"
        cy="10"
        r="8"
        pathLength={1}
        strokeDasharray={1}
        strokeDashoffset={1 - fraction}
      />
    </svg>
  );
}

function Countdown({ retryAt, seconds }: { retryAt: number; seconds: number }) {
  const t = useTranslation();
  const left = useSecondsLeft(retryAt, seconds);

  return (
    <>
      <Ring fraction={left / seconds} />
      <styled.span>{t.connection.lost}</styled.span>
      <styled.span
        color="fg.muted"
        fontVariantNumeric="tabular-nums"
        aria-hidden
      >
        {t.connection.retryIn.replace("{seconds}", String(left))}
      </styled.span>
      <styled.button
        type="button"
        className={styles["retry"]}
        onClick={() => void retryConnection()}
        cursor="pointer"
        fontWeight="medium"
        textDecoration="underline"
      >
        {t.connection.retryNow}
      </styled.button>
    </>
  );
}

function Content({ connection }: { connection: ConnectionState }) {
  const t = useTranslation();

  switch (connection.status) {
    case "waiting":
      return (
        <Countdown
          key={connection.retryAt}
          retryAt={connection.retryAt}
          seconds={connection.seconds}
        />
      );
    case "checking":
      return (
        <>
          <Ring fraction={1} checking />
          <span>{t.connection.checking}</span>
        </>
      );
    case "restored":
      return (
        <>
          <Check size={16} aria-hidden />
          <span>{t.connection.restored}</span>
        </>
      );
    default:
      return null;
  }
}

export function ConnectionStatus() {
  const connection = useConnection();

  useEffect(() => watchConnection(), []);

  if (connection.status === "online") return null;

  return (
    <Portal>
      <HStack
        role="status"
        className={styles["pill"]}
        position="fixed"
        insetX="0"
        marginX="auto"
        width="max"
        maxWidth="full"
        zIndex="toast"
        flexWrap="wrap"
        justifyContent="center"
        columnGap="2"
        rowGap="0"
        paddingX="4"
        paddingY="2"
        fontSize="sm"
        color="fg.default"
        backgroundColor="bg.default"
        borderWidth="thin"
        borderStyle="solid"
        borderColor="border.subtle"
        borderRadius="2xl"
        boxShadow="md"
      >
        <Content connection={connection} />
      </HStack>
    </Portal>
  );
}
