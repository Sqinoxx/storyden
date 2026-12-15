"use client";

import { TabsValueChangeDetails } from "@ark-ui/react";
import { useQueryState } from "nuqs";
import { ReactNode, useEffect } from "react";

import { Permission } from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { BuildInfo } from "@/components/site/Navigation/AccountMenu/BuildInfo";
import * as Tabs from "@/components/ui/tabs";
import { useTranslation } from "@/lib/i18n";
import { useCapability } from "@/lib/settings/capabilities";
import { hasPermission } from "@/utils/permissions";

import { AISettingsScreen } from "./AISettingsScreen";
import { AccessKeySettingsScreen } from "./AccessKeySettingsScreen";
import { AnnouncementSettingsScreen } from "./AnnouncementSettingsScreen";
import { AssetSettingsScreen } from "./AssetSettingsScreen";
import { AuditLogSettingsScreen } from "./AuditLogSettingsScreen/AuditLogSettingsScreen";
import { AuthenticationSettingsScreen } from "./AuthenticationSettingsScreen";
import { BrandSettingsScreen } from "./BrandSettingsScreen";
import { BugReportSettingsScreen } from "./BugReportSettingsScreen/BugReportSettingsScreen";
import { ContentSettingsScreen } from "./ContentSettingsScreen";
import { DriveSettingsScreen } from "./DriveSettingsScreen";
import { EmailLogSettingsScreen } from "./EmailLogSettingsScreen/EmailLogSettingsScreen";
import { ExamProtocolSettingsScreen } from "./ExamProtocolSettingsScreen";
import { InterfaceSettingsScreen } from "./InterfaceSettingsScreen";
import { MarketSettingsScreen } from "./MarketSettingsScreen";
import { ModerationSettingsScreen } from "./ModerationSettingsScreen";
import { OAuthSettingsScreen } from "./OAuthSettingsScreen";
import { OCRSettingsScreen } from "./OCRSettingsScreen/OCRSettingsScreen";
import { PluginSettingsScreen } from "./PluginSettingsScreen";
import { RobotsSettingsScreen } from "./RobotsSettingsScreen/RobotsSettingsScreen";
import { ServerErrorSettingsScreen } from "./ServerErrorSettingsScreen/ServerErrorSettingsScreen";
import { ServerSettingsScreen } from "./ServerSettingsScreen/ServerSettingsScreen";
import { SessionSettingsScreen } from "./SessionSettingsScreen";
import { SpotlightSettingsScreen } from "./SpotlightSettingsScreen";
import { StatisticsSettingsScreen } from "./StatisticsSettingsScreen/StatisticsSettingsScreen";
import { StorageSettingsScreen } from "./StorageSettingsScreen/StorageSettingsScreen";
import { SystemSettingsScreen } from "./SystemSettingsScreen";

type AdminTab = {
  value: string;
  label: string;
  permission: Permission;
  enabled?: boolean;
  render: () => ReactNode;
};

export function AdminScreen() {
  const t = useTranslation();
  const pluginsEnabled = useCapability("plugins");
  const oauthCapabilityEnabled = useCapability("oauth");
  const session = useSession();
  const [tab, setTab] = useQueryState("tab");

  const allTabs: AdminTab[] = [
    {
      value: "brand",
      label: "Brand",
      permission: Permission.MANAGE_SETTINGS,
      render: () => <BrandSettingsScreen />,
    },
    {
      value: "announcement",
      label: t.settings.motd.tab,
      permission: Permission.MANAGE_ANNOUNCEMENTS,
      render: () => <AnnouncementSettingsScreen />,
    },
    {
      value: "spotlights",
      label: t.featureSpotlight.admin.tab,
      permission: Permission.MANAGE_SETTINGS,
      render: () => <SpotlightSettingsScreen />,
    },
    {
      value: "content",
      label: "Content",
      permission: Permission.MANAGE_SETTINGS,
      render: () => <ContentSettingsScreen />,
    },
    {
      value: "uploads",
      label: "Uploads",
      permission: Permission.MANAGE_SETTINGS,
      render: () => <AssetSettingsScreen />,
    },
    {
      value: "market",
      label: "Flohmarkt",
      permission: Permission.MANAGE_MARKET_SETTINGS,
      render: () => <MarketSettingsScreen />,
    },
    {
      value: "exam_protocols",
      label: "Gedankenprotokolle",
      permission: Permission.MANAGE_EXAM_SETTINGS,
      render: () => <ExamProtocolSettingsScreen />,
    },
    {
      value: "ai",
      label: "KI",
      permission: Permission.MANAGE_SETTINGS,
      render: () => <AISettingsScreen />,
    },
    {
      value: "moderation",
      label: "Moderation",
      permission: Permission.MANAGE_SETTINGS,
      render: () => <ModerationSettingsScreen />,
    },
    {
      value: "system",
      label: "System",
      permission: Permission.MANAGE_SETTINGS,
      render: () => <SystemSettingsScreen />,
    },
    {
      value: "ocr",
      label: "OCR & Bildtext",
      permission: Permission.MANAGE_SETTINGS,
      render: () => <OCRSettingsScreen />,
    },
    {
      value: "statistics",
      label: "Statistiken",
      permission: Permission.VIEW_STATISTICS,
      render: () => <StatisticsSettingsScreen />,
    },
    {
      value: "server",
      label: "Server",
      permission: Permission.ADMINISTRATOR,
      render: () => <ServerSettingsScreen />,
    },
    {
      value: "storage",
      label: "Speicher",
      permission: Permission.ADMINISTRATOR,
      render: () => <StorageSettingsScreen />,
    },
    {
      value: "errors",
      label: "Serverfehler",
      permission: Permission.ADMINISTRATOR,
      render: () => <ServerErrorSettingsScreen />,
    },
    {
      value: "bug_reports",
      label: "Feedback",
      permission: Permission.MANAGE_FEEDBACK,
      render: () => <BugReportSettingsScreen />,
    },
    {
      value: "audit",
      label: "Audit Log",
      permission: Permission.VIEW_AUDIT_LOG,
      render: () => <AuditLogSettingsScreen />,
    },
    {
      value: "email",
      label: "Email",
      permission: Permission.ADMINISTRATOR,
      render: () => <EmailLogSettingsScreen />,
    },
    {
      value: "interface",
      label: "Interface",
      permission: Permission.MANAGE_SETTINGS,
      render: () => <InterfaceSettingsScreen />,
    },
    {
      value: "authentication",
      label: "Authentication",
      permission: Permission.MANAGE_SETTINGS,
      render: () => <AuthenticationSettingsScreen />,
    },
    {
      value: "sessions",
      label: "Sessions",
      permission: Permission.MANAGE_SETTINGS,
      render: () => <SessionSettingsScreen />,
    },
    {
      value: "access_keys",
      label: "Access keys",
      permission: Permission.MANAGE_SETTINGS,
      render: () => <AccessKeySettingsScreen />,
    },
    {
      value: "oauth",
      label: "OAuth",
      permission: Permission.ADMINISTRATOR,
      enabled: oauthCapabilityEnabled,
      render: () => <OAuthSettingsScreen />,
    },
    {
      value: "plugins",
      label: "Plugins",
      permission: Permission.ADMINISTRATOR,
      enabled: pluginsEnabled,
      render: () => <PluginSettingsScreen />,
    },
    {
      value: "drive",
      label: "Drive",
      permission: Permission.MANAGE_DRIVE,
      render: () => <DriveSettingsScreen />,
    },
    {
      value: "robots",
      label: "Robots",
      permission: Permission.MANAGE_SETTINGS,
      render: () => <RobotsSettingsScreen />,
    },
  ];

  const tabs = allTabs.filter(
    (entry) =>
      entry.enabled !== false && hasPermission(session, entry.permission),
  );
  const visibleKey = tabs.map((entry) => entry.value).join(",");
  const firstTab = tabs[0]?.value;
  const isVisible = tabs.some((entry) => entry.value === tab);

  // NOTE: A hack because for some reason, the tab component renders twice and
  // the associated hook gets lost and results in `ready` always being false,
  // despite the useSettings hook returning the correct data. Not sure if this
  // is a Next.js bug, a React bug or a Ark, Park or something else bug...
  useEffect(() => {
    if (!isVisible && firstTab) {
      setTab(firstTab);
    }
  }, [isVisible, firstTab, setTab]);

  function handleTabChange({ value }: TabsValueChangeDetails) {
    setTab(value);
  }

  const current = isVisible ? tab : firstTab;

  return (
    <>
      <BuildInfo />
      <Tabs.Root
        key={visibleKey}
        width="full"
        variant="enclosed"
        defaultValue={firstTab}
        value={current}
        onValueChange={handleTabChange}
      >
        <Tabs.List
          flexWrap="wrap"
          overflow="visible"
          height="auto!"
          rowGap="1"
          columnGap="1"
          py="1"
        >
          {tabs.map((entry) => (
            <Tabs.Trigger key={entry.value} value={entry.value}>
              {entry.label}
            </Tabs.Trigger>
          ))}
          <Tabs.Indicator />
        </Tabs.List>

        {tabs.map((entry) => (
          <Tabs.Content key={entry.value} value={entry.value}>
            {current === entry.value && entry.render()}
          </Tabs.Content>
        ))}
      </Tabs.Root>
    </>
  );
}
