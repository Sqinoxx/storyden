"use client";

import {
  Activity,
  ArrowLeft,
  CalendarDays,
  ClipboardList,
  Files,
  LayoutDashboard,
  MessagesSquare,
  MousePointerClick,
  Server,
  ShieldCheck,
  SlidersHorizontal,
  Store,
  Target,
  Users,
} from "lucide-react";
import Link from "next/link";
import { ReactNode, useEffect, useRef } from "react";

import { useAdminStatisticsCollectionGet } from "@/api/openapi-client/admin";
import { Permission, StatisticsServiceSettings } from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { usePresence } from "@/lib/presence/usePresence";
import { hasPermission } from "@/utils/permissions";

import styles from "./center.module.css";

import { DiscussionsSection } from "./DiscussionsSection";
import { ExamsSection } from "./ExamsSection";
import { FilesSection } from "./FilesSection";
import { Finder } from "./Finder";
import { LiveSection } from "./LiveSection";
import { MarketSection } from "./MarketSection";
import { MembersSection } from "./MembersSection";
import { ModerationSection } from "./ModerationSection";
import { OverviewSection } from "./OverviewSection";
import { SubjectView } from "./SubjectView";
import { TechnologySection } from "./TechnologySection";
import { ThemeSwitch } from "./ThemeSwitch";
import { UsageSection } from "./UsageSection";
import { ViewMenu } from "./ViewMenu";
import { WatchSection } from "./WatchSection";
import { WeekSection } from "./WeekSection";
import { formatCount } from "./format";
import { Filters, SECTIONS, Section, useFilters } from "./useFilters";

const SECTION_LABEL: Record<Section, { label: string; icon: ReactNode }> = {
  uebersicht: { label: "Übersicht", icon: <LayoutDashboard size={18} /> },
  live: { label: "Live", icon: <Activity size={18} /> },
  bericht: { label: "Wochenbericht", icon: <CalendarDays size={18} /> },
  ziele: { label: "Ziele & Warnungen", icon: <Target size={18} /> },
  mitglieder: { label: "Mitglieder", icon: <Users size={18} /> },
  inhalte: { label: "Inhalte", icon: <MessagesSquare size={18} /> },
  nutzung: { label: "Nutzung", icon: <MousePointerClick size={18} /> },
  dateien: { label: "Dateien & Wiki", icon: <Files size={18} /> },
  flohmarkt: { label: "Flohmarkt", icon: <Store size={18} /> },
  protokolle: { label: "Protokolle", icon: <ClipboardList size={18} /> },
  moderation: { label: "Moderation", icon: <ShieldCheck size={18} /> },
  technik: { label: "Technik", icon: <Server size={18} /> },
};

export function StatisticsCenterScreen() {
  const session = useSession();
  const filters = useFilters();
  const { data: collection } = useAdminStatisticsCollectionGet();
  const settings = collection?.settings;
  const { subject } = filters;
  const isAdmin = hasPermission(session, Permission.ADMINISTRATOR);

  return (
    <main className={`${styles["ink"]} ${styles["page"]}`}>
      <header className={styles["top"]}>
        <Link
          href="/admin?tab=statistics"
          className={styles["back"]}
          aria-label="Zur Administration"
        >
          <ArrowLeft size={18} aria-hidden />
          <span>Administration</span>
        </Link>
        <h1>Statistik</h1>
        <Online />
        <Finder members={isAdmin} />
        <ViewMenu query={filters.query} isAdmin={isAdmin} />
        {hasPermission(session, Permission.MANAGE_SETTINGS) && (
          <Link
            href="/admin?tab=statistics#erfassung"
            className={styles["settings"]}
            aria-label="Erfassung einstellen"
          >
            <SlidersHorizontal size={16} aria-hidden />
            <span>Erfassung einstellen</span>
          </Link>
        )}
        <ThemeSwitch />
      </header>

      <div className={styles["shell"]}>
        <Rail filters={filters} />

        <div className={styles["content"]}>
          {settings?.enabled === false && (
            <p className={styles["notice"]}>
              Die Erfassung ist ausgeschaltet. Es kommen keine neuen Zahlen
              dazu.
            </p>
          )}
          {subject ? (
            <SubjectView
              key={`${subject.kind}:${subject.key}`}
              subject={subject}
              filters={filters}
            />
          ) : (
            <CurrentSection
              filters={filters}
              settings={settings}
              isAdmin={isAdmin}
            />
          )}
          <footer className={styles["foot"]}>
            Besuche und Seitenaufrufe erscheinen nach wenigen Sekunden, Beiträge
            und Mitglieder nach bis zu 15 Minuten. Tage beginnen um Mitternacht
            deutscher Zeit.
          </footer>
        </div>
      </div>
    </main>
  );
}

function Rail({ filters }: { filters: Filters }) {
  const ref = useRef<HTMLElement>(null);
  const current = filters.subject ? undefined : filters.section;

  useEffect(() => {
    const rail = ref.current;
    const button = rail?.querySelector<HTMLElement>("[aria-current]");
    if (!rail || !button) return;
    const { left, width } = button.getBoundingClientRect();
    const center = left - rail.getBoundingClientRect().left + width / 2;
    rail.scrollBy({ left: center - rail.clientWidth / 2 });
  }, [current]);

  return (
    <nav
      ref={ref}
      className={styles["rail"]}
      aria-label="Bereiche der Statistik"
    >
      {SECTIONS.map((id) => (
        <button
          key={id}
          type="button"
          aria-current={current === id ? "page" : undefined}
          onClick={() => filters.openSection(id)}
        >
          {SECTION_LABEL[id].icon}
          {SECTION_LABEL[id].label}
        </button>
      ))}
    </nav>
  );
}

function CurrentSection({
  filters,
  settings,
  isAdmin,
}: {
  filters: Filters;
  settings: StatisticsServiceSettings | undefined;
  isAdmin: boolean;
}) {
  switch (filters.section) {
    case "live":
      return <LiveSection includesTeam={settings?.include_team !== false} />;
    case "bericht":
      return <WeekSection filters={filters} />;
    case "ziele":
      return <WatchSection today={filters.today} canEdit={isAdmin} />;
    case "mitglieder":
      return <MembersSection filters={filters} />;
    case "inhalte":
      return <DiscussionsSection filters={filters} />;
    case "nutzung":
      return <UsageSection filters={filters} />;
    case "dateien":
      return <FilesSection filters={filters} />;
    case "flohmarkt":
      return <MarketSection filters={filters} />;
    case "protokolle":
      return <ExamsSection filters={filters} />;
    case "moderation":
      return <ModerationSection filters={filters} />;
    case "technik":
      return <TechnologySection filters={filters} />;
    default:
      return <OverviewSection filters={filters} settings={settings} />;
  }
}

function Online() {
  const presence = usePresence();
  if (!presence) return null;

  return (
    <p className={styles["online"]}>
      <i aria-hidden />
      {formatCount(presence.online)} online
    </p>
  );
}
