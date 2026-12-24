"use client";

import { PropsWithChildren } from "react";
import { SWRConfig } from "swr";

import { AuthProvider } from "@/auth/AuthProvider";

import { CookieNotice } from "@/components/site/CookieNotice/CookieNotice";
import { AttachmentFocusHost } from "@/components/search/AttachmentFocus/AttachmentFocusHost";
import { PushPromptProvider } from "@/components/notifications/PushPrompt/PushPromptProvider";
import { ConnectionStatus } from "@/components/site/ConnectionStatus/ConnectionStatus";
import { KonamiEasterEgg } from "@/components/site/KonamiEasterEgg/KonamiEasterEgg";
import { HistoryNavigation } from "@/components/site/HistoryNavigation/HistoryNavigation";
import { RouteProgress } from "@/components/site/RouteProgress/RouteProgress";
import { SiteToaster } from "@/components/site/SiteToaster/SiteToaster";
import { DndProvider } from "@/lib/dragdrop/provider";
import { LanguageProvider } from "@/lib/i18n";
import { PushServiceWorker } from "@/lib/push/PushServiceWorker";
import { UsageTracker } from "@/lib/usage/UsageTracker";
import { ThemeProvider } from "@/lib/theme/ThemeProvider";

export function Providers({ children }: PropsWithChildren) {
  return (
    <ThemeProvider>
      <LanguageProvider>
        <AuthProvider>
          <SWRConfig
            value={{
              keepPreviousData: true,
              focusThrottleInterval: 60_000,
            }}
          >
            <DndProvider>
              <PushPromptProvider>
                <HistoryNavigation />
                <RouteProgress />
                <SiteToaster />
                <ConnectionStatus />
                <CookieNotice />
                <KonamiEasterEgg />
                <PushServiceWorker />
                <UsageTracker />
                <AttachmentFocusHost />

                {/* -- */}
                {children}
                {/* -- */}
              </PushPromptProvider>
            </DndProvider>
          </SWRConfig>
        </AuthProvider>
      </LanguageProvider>
    </ThemeProvider>
  );
}
