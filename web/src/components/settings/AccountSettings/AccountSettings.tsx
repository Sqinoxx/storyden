"use client";

import { useState } from "react";
import { useSWRConfig } from "swr";

import { fetcher, handle } from "@/api/client";
import { useSession } from "@/auth";
import { Heading } from "@/components/ui/heading";
import { HoldToConfirmButton } from "@/components/ui/hold-to-confirm";
import { useLanguage } from "@/lib/i18n/LanguageContext";
import { css } from "@/styled-system/css";
import { CardBox, LStack, styled } from "@/styled-system/jsx";
import { lstack } from "@/styled-system/patterns";

export function AccountSettings() {
  const { t } = useLanguage();
  const session = useSession();
  const { mutate } = useSWRConfig();
  const [isDeleting, setIsDeleting] = useState(false);

  const isAdmin = session?.admin === true;

  async function handleDeleteAccount() {
    if (isAdmin || isDeleting) return;

    setIsDeleting(true);
    const res = await handle(
      async () => {
        return await fetcher<void>({
          url: "/accounts",
          method: "DELETE",
        });
      },
      {
        promiseToast: {
          loading: t.settings?.deletingAccount || "Konto wird gelöscht...",
          success:
            t.settings?.accountDeletedSuccess ||
            "Dein Konto wurde erfolgreich gelöscht.",
        },
        cleanup: async () => {
          setIsDeleting(false);
        },
      },
    );

    if (res !== undefined) {
      mutate(() => true, undefined, { revalidate: false });
      window.location.href = "/";
    }
  }

  return (
    <CardBox className={lstack()} gap="6">
      <LStack gap="1">
        <Heading size="md">
          {t.settings?.accountTitle || "Konto-Einstellungen"}
        </Heading>
        <styled.p color="fg.muted">
          {t.settings?.accountSubtitle ||
            "Verwalte deine Kontoeinstellungen und deinen Kontostatus."}
        </styled.p>
      </LStack>

      <div
        className={css({
          borderTopWidth: "thin",
          borderColor: "border.subtle",
          pt: "6",
        })}
      >
        <LStack gap="4">
          <div
            className={css({
              p: "4",
              borderRadius: "l2",
              borderWidth: "thin",
              borderColor: isAdmin ? "border.subtle" : "red.8",
              bg: isAdmin ? "bg.subtle" : "red.1",
              _dark: {
                bg: isAdmin ? "bg.subtle" : "red.12",
                borderColor: isAdmin ? "border.subtle" : "red.10",
              },
            })}
          >
            <LStack gap="3">
              <Heading
                size="sm"
                className={css({
                  color: isAdmin ? "fg.default" : "red.10",
                  _dark: { color: isAdmin ? "fg.default" : "red.8" },
                })}
              >
                {t.settings?.dangerZoneTitle || "Gefahrenzone: Konto löschen"}
              </Heading>
              <styled.p color="fg.muted">
                {isAdmin
                  ? t.settings?.adminCannotDeleteOwnAccount ||
                    "Administratoren können ihr eigenes Konto nicht löschen."
                  : t.settings?.dangerZoneDescription ||
                    "Wenn du dein Konto löschst, werden deine persönlichen Anmeldedaten, E-Mails und Sitzungen unwiderruflich entfernt. Deine verfassten Beiträge bleiben anonymisiert erhalten."}
              </styled.p>

              {!isAdmin && (
                <LStack gap="2" alignItems="flex-start">
                  <HoldToConfirmButton
                    label={t.settings.holdToDeleteAccount}
                    holdingLabel={t.settings.holdingDeleteAccount}
                    doneLabel={t.settings.deletingAccount}
                    hint={t.settings.holdToDeleteHint}
                    disabled={isDeleting}
                    onConfirm={handleDeleteAccount}
                  />
                </LStack>
              )}
            </LStack>
          </div>
        </LStack>
      </div>
    </CardBox>
  );
}
