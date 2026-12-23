"use client";

import { usePathname } from "next/navigation";
import { useEffect, useRef } from "react";

import { UnreadyBanner } from "@/components/site/Unready";

import { Button } from "@/components/ui/button";
import { LinkButton } from "@/components/ui/link-button";
import { HStack, VStack } from "@/styled-system/jsx";
import {
  reportConnectionProblem,
  useConnection,
} from "@/lib/connection/connection";
import { useTranslation } from "@/lib/i18n";

export function GenericError({
  reset,
  message,
}: {
  reset?: () => void;
  message?: string;
}) {
  const t = useTranslation();
  const pathName = usePathname();

  const isHome = pathName === "/";

  const { status } = useConnection();
  const unreachable = status === "waiting" || status === "checking";
  const wasUnreachable = useRef(false);

  useEffect(() => reportConnectionProblem(), []);

  useEffect(() => {
    if (unreachable) {
      wasUnreachable.current = true;
    } else if (wasUnreachable.current) {
      window.location.reload();
    }
  }, [unreachable]);

  return (
    <VStack p="4" h="dvh" justify="center">
      <VStack maxW="sm" minH="60" gap="8">
        <UnreadyBanner
          error={
            unreachable
              ? t.connection.pageUnavailable
              : (message ?? t.validation.unexpectedError)
          }
          hideReload
        />
        <HStack flexWrap="wrap" justifyContent="center">
          {!isHome && (
            <LinkButton variant="subtle" href="/">
              {t.nav.home}
            </LinkButton>
          )}
          <Button variant="outline" onClick={reset}>
            {t.common.retry}
          </Button>
          <Button variant="outline" onClick={() => window.location.reload()}>
            {t.common.reload}
          </Button>
        </HStack>
      </VStack>
    </VStack>
  );
}
