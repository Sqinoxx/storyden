"use client";

import { TabsValueChangeDetails } from "@ark-ui/react";
import { useQueryState } from "nuqs";
import { useEffect } from "react";

import { Permission } from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { BuildInfo } from "@/components/site/Navigation/AccountMenu/BuildInfo";
import * as Tabs from "@/components/ui/tabs";
import { useCapability } from "@/lib/settings/capabilities";
import { hasPermission } from "@/utils/permissions";

import { AISettingsScreen } from "./AISettingsScreen";
import { AccessKeySettingsScreen } from "./AccessKeySettingsScreen";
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
import { ServerSettingsScreen } from "./ServerSettingsScreen/ServerSettingsScreen";
import { SessionSettingsScreen } from "./SessionSettingsScreen";
import { StatisticsSettingsScreen } from "./StatisticsSettingsScreen/StatisticsSettingsScreen";
import { SystemSettingsScreen } from "./SystemSettingsScreen";

const DEFAULT_TAB = "brand";

export function AdminScreen() {
  const pluginsEnabled = useCapability("plugins");
  const oauthCapabilityEnabled = useCapability("oauth");
  const session = useSession();
  const canViewEmailLog = hasPermission(session, Permission.ADMINISTRATOR);
  const canViewStatistics = hasPermission(session, Permission.ADMINISTRATOR);
  const canViewBugReports = hasPermission(session, Permission.ADMINISTRATOR);
  const canViewOAuth =
    oauthCapabilityEnabled && hasPermission(session, Permission.ADMINISTRATOR);
  const [tab, setTab] = useQueryState("tab", {
    defaultValue: DEFAULT_TAB,
  });

  // NOTE: A hack because for some reason, the tab component renders twice and
  // the associated hook gets lost and results in `ready` always being false,
  // despite the useSettings hook returning the correct data. Not sure if this
  // is a Next.js bug, a React bug or a Ark, Park or something else bug...
  useEffect(() => {
    if (!tab) {
      setTab(DEFAULT_TAB);
      return;
    }

    if (!pluginsEnabled && tab === "plugins") {
      setTab(DEFAULT_TAB);
    }

    if (!canViewEmailLog && tab === "email") {
      setTab(DEFAULT_TAB);
    }

    if (!canViewStatistics && (tab === "statistics" || tab === "server")) {
      setTab(DEFAULT_TAB);
    }

    if (!canViewOAuth && tab === "oauth") {
      setTab(DEFAULT_TAB);
    }

    if (!canViewBugReports && tab === "bug_reports") {
      setTab(DEFAULT_TAB);
    }
  }, [
    canViewBugReports,
    canViewEmailLog,
    canViewStatistics,
    canViewOAuth,
    pluginsEnabled,
    tab,
    setTab,
  ]);

  function handleTabChange({ value }: TabsValueChangeDetails) {
    setTab(value);
  }

  return (
    <>
      <BuildInfo />
      <Tabs.Root
        key={[
          canViewBugReports,
          canViewStatistics,
          canViewEmailLog,
          canViewOAuth,
          pluginsEnabled,
        ].join(",")}
        width="full"
        variant="enclosed"
        // variant="line"
        // variant="outline"
        defaultValue={DEFAULT_TAB}
        value={tab}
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
          <Tabs.Trigger value="brand">Brand</Tabs.Trigger>
          <Tabs.Trigger value="content">Content</Tabs.Trigger>
          <Tabs.Trigger value="uploads">Uploads</Tabs.Trigger>
          <Tabs.Trigger value="market">Flohmarkt</Tabs.Trigger>
          <Tabs.Trigger value="exam_protocols">Gedankenprotokolle</Tabs.Trigger>
          <Tabs.Trigger value="ai">KI</Tabs.Trigger>
          <Tabs.Trigger value="moderation">Moderation</Tabs.Trigger>
          <Tabs.Trigger value="system">System</Tabs.Trigger>
          <Tabs.Trigger value="ocr">OCR & Bildtext</Tabs.Trigger>
          {canViewStatistics && (
            <Tabs.Trigger value="statistics">Statistiken</Tabs.Trigger>
          )}
          {canViewStatistics && (
            <Tabs.Trigger value="server">Server</Tabs.Trigger>
          )}
          {canViewBugReports && (
            <Tabs.Trigger value="bug_reports">Feedback</Tabs.Trigger>
          )}
          <Tabs.Trigger value="audit">Audit Log</Tabs.Trigger>
          {canViewEmailLog && <Tabs.Trigger value="email">Email</Tabs.Trigger>}
          <Tabs.Trigger value="interface">Interface</Tabs.Trigger>
          <Tabs.Trigger value="authentication">Authentication</Tabs.Trigger>
          <Tabs.Trigger value="sessions">Sessions</Tabs.Trigger>
          <Tabs.Trigger value="access_keys">Access keys</Tabs.Trigger>
          {canViewOAuth && <Tabs.Trigger value="oauth">OAuth</Tabs.Trigger>}
          {pluginsEnabled && (
            <Tabs.Trigger value="plugins">Plugins</Tabs.Trigger>
          )}
          <Tabs.Trigger value="drive">Drive</Tabs.Trigger>
          <Tabs.Trigger value="robots">Robots</Tabs.Trigger>
          <Tabs.Indicator />
        </Tabs.List>

        <Tabs.Content value="brand">
          {tab === "brand" && <BrandSettingsScreen />}
        </Tabs.Content>

        <Tabs.Content value="content">
          {tab === "content" && <ContentSettingsScreen />}
        </Tabs.Content>

        <Tabs.Content value="uploads">
          {tab === "uploads" && <AssetSettingsScreen />}
        </Tabs.Content>

        <Tabs.Content value="market">
          {tab === "market" && <MarketSettingsScreen />}
        </Tabs.Content>

        <Tabs.Content value="exam_protocols">
          {tab === "exam_protocols" && <ExamProtocolSettingsScreen />}
        </Tabs.Content>

        <Tabs.Content value="ai">
          {tab === "ai" && <AISettingsScreen />}
        </Tabs.Content>

        <Tabs.Content value="moderation">
          {tab === "moderation" && <ModerationSettingsScreen />}
        </Tabs.Content>

        <Tabs.Content value="system">
          {tab === "system" && <SystemSettingsScreen />}
        </Tabs.Content>

        <Tabs.Content value="ocr">
          {tab === "ocr" && <OCRSettingsScreen />}
        </Tabs.Content>

        {canViewStatistics && (
          <Tabs.Content value="statistics">
            {tab === "statistics" && <StatisticsSettingsScreen />}
          </Tabs.Content>
        )}

        {canViewStatistics && (
          <Tabs.Content value="server">
            {tab === "server" && <ServerSettingsScreen />}
          </Tabs.Content>
        )}

        {canViewBugReports && (
          <Tabs.Content value="bug_reports">
            {tab === "bug_reports" && <BugReportSettingsScreen />}
          </Tabs.Content>
        )}

        <Tabs.Content value="audit">
          {tab === "audit" && <AuditLogSettingsScreen />}
        </Tabs.Content>

        {canViewEmailLog && (
          <Tabs.Content value="email">
            {tab === "email" && <EmailLogSettingsScreen />}
          </Tabs.Content>
        )}

        <Tabs.Content value="interface">
          {tab === "interface" && <InterfaceSettingsScreen />}
        </Tabs.Content>

        <Tabs.Content value="authentication">
          {tab === "authentication" && <AuthenticationSettingsScreen />}
        </Tabs.Content>

        <Tabs.Content value="sessions">
          {tab === "sessions" && <SessionSettingsScreen />}
        </Tabs.Content>

        <Tabs.Content value="access_keys">
          {tab === "access_keys" && <AccessKeySettingsScreen />}
        </Tabs.Content>

        {canViewOAuth && (
          <Tabs.Content value="oauth">
            {tab === "oauth" && <OAuthSettingsScreen />}
          </Tabs.Content>
        )}

        {pluginsEnabled && (
          <Tabs.Content value="plugins">
            {tab === "plugins" && <PluginSettingsScreen />}
          </Tabs.Content>
        )}

        <Tabs.Content value="drive">
          {tab === "drive" && <DriveSettingsScreen />}
        </Tabs.Content>

        <Tabs.Content value="robots">
          {tab === "robots" && <RobotsSettingsScreen />}
        </Tabs.Content>
      </Tabs.Root>
    </>
  );
}
