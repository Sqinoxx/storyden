"use client";

import { usePathname, useSearchParams } from "next/navigation";

import { LinkButton } from "@/components/ui/link-button";
import { useTranslation } from "@/lib/i18n";
import { CardBox, LStack, styled } from "@/styled-system/jsx";

export const PHONE_SETTINGS_URL = "/settings?tab=phone";

export function phoneSettingsUrl(returnTo: string) {
  return `${PHONE_SETTINGS_URL}&returnTo=${encodeURIComponent(returnTo)}`;
}

export function PhoneRequiredNotice() {
  const t = useTranslation();
  const pathname = usePathname();
  const search = useSearchParams().toString();
  const returnTo = search ? `${pathname}?${search}` : pathname;

  return (
    <CardBox w="full" data-testid="phone-required">
      <LStack gap="2">
        <styled.h2 fontWeight="semibold">
          {t.marketplace.phoneRequired.title}
        </styled.h2>
        <styled.p color="fg.muted" fontSize="sm">
          {t.marketplace.phoneRequired.description}
        </styled.p>
        <LinkButton href={phoneSettingsUrl(returnTo)} size="sm">
          {t.marketplace.phoneRequired.action}
        </LinkButton>
      </LStack>
    </CardBox>
  );
}
