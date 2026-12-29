"use client";

import { PropsWithChildren } from "react";
import { SWRConfig } from "swr";

import { AuthProvider } from "@/auth/AuthProvider";
import { PushPromptProvider } from "@/components/notifications/PushPrompt/PushPromptProvider";
import { AttachmentFocusHost } from "@/components/search/AttachmentFocus/AttachmentFocusHost";
import { ConnectionStatus } from "@/components/site/ConnectionStatus/ConnectionStatus";
import { CookieNotice } from "@/components/site/CookieNotice/CookieNotice";
import { DownloadProgressHost } from "@/components/site/DownloadProgress/DownloadProgress";
import { HistoryNavigation } from "@/components/site/HistoryNavigation/HistoryNavigation";
import { KonamiEasterEgg } from "@/components/site/KonamiEasterEgg/KonamiEasterEgg";
import { RouteProgress } from "@/components/site/RouteProgress/RouteProgress";
import { SiteToaster } from "@/components/site/SiteToaster/SiteToaster";
import { DndProvider } from "@/lib/dragdrop/provider";
import { LanguageProvider } from "@/lib/i18n";
import { PushServiceWorker } from "@/lib/push/PushServiceWorker";
import { ThemeProvider } from "@/lib/theme/ThemeProvider";
import { UsageTracker } from "@/lib/usage/UsageTracker";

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
                <DownloadProgressHost />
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
