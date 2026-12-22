"use client";

import { useState } from "react";

import { useAdminStatisticsLive } from "@/api/openapi-client/admin";
import { usePresenceMemberList } from "@/api/openapi-client/misc";
import {
  StatisticsAttendance,
  StatisticsHappening,
  StatisticsLive,
  StatisticsLiveMinute,
} from "@/api/openapi-schema";

import styles from "./center.module.css";

import { LoadState, Panel } from "./Panel";
import { SubjectName } from "./SubjectName";
import { formatAgo, formatClock, formatCount, formatDuration } from "./format";
import { keyLabel, routeLabel } from "./labels";

const REFRESH = 10_000;

const HAPPENING: Record<string, string> = {
  thread: "Neues Thema",
  reply: "Neue Antwort",
  signup: "Neues Mitglied",
  library_edit: "Wiki bearbeitet",
  listing: "Neues Inserat",
};

export function LiveSection({ includesTeam }: { includesTeam: boolean }) {
  const swr = { refreshInterval: REFRESH };
  const { data, error, mutate } = useAdminStatisticsLive({ swr });
  const { data: presence } = usePresenceMemberList({ swr });

  if (!data) return <LoadState error={error} onRetry={() => mutate()} />;

  return (
    <div className={styles["body"]}>
      <Pulse live={data} includesTeam={includesTeam} />
      <div className={styles["panels"]}>
        <div className={styles["stack"]}>
          <OpenPages live={data} />
          <Happenings items={data.happenings} canOpenMembers={!!data.today} />
        </div>
        <Attendance online={presence?.members ?? []} today={data.today} />
      </div>
    </div>
  );
}

function visitorsText({ members, guests }: StatisticsLive) {
  const parts = [
    `${formatCount(members)} ${members === 1 ? "Mitglied" : "Mitglieder"}`,
    `${formatCount(guests)} ${guests === 1 ? "Gast" : "Gäste"}`,
  ];
  return parts.join(", ");
}

function Pulse({
  live,
  includesTeam,
}: {
  live: StatisticsLive;
  includesTeam: boolean;
}) {
  const [active, setActive] = useState<string>();
  const { minutes } = live;
  const shown = minutes.find((m) => m.at === active);
  const top = Math.max(1, ...minutes.map((m) => m.views));
  const sum = (pick: (m: StatisticsLiveMinute) => number) =>
    minutes.reduce((total, m) => total + pick(m), 0);
  const views = sum((m) => m.views);
  const devices = Object.entries(live.devices).sort((a, b) => b[1] - a[1]);

  return (
    <section className={styles["pulse"]} aria-label="Gerade jetzt">
      <div>
        <h2>Gerade hier</h2>
        <strong>{formatCount(live.members + live.guests)}</strong>
        <p>{visitorsText(live)}</p>
        {devices.length > 0 && (
          <p>
            {devices
              .map(([d, n]) => `${keyLabel("device", d)} ${formatCount(n)}`)
              .join(", ")}
          </p>
        )}
        {!includesTeam && <p>Admins sind hier nicht mitgezählt.</p>}
      </div>
      <div>
        <p className={styles["readout"]}>
          {shown ? (
            <>
              <strong>{formatCount(shown.views)}</strong> Seitenaufrufe um{" "}
              {formatClock(shown.at)} Uhr
              {shown.searches > 0 && `, ${shown.searches} Suchen`}
              {shown.files > 0 && `, ${shown.files} Dateien geöffnet`}
            </>
          ) : (
            <>
              <strong>{formatCount(views)}</strong> Seitenaufrufe,{" "}
              {formatCount(sum((m) => m.searches))} Suchen und{" "}
              {formatCount(sum((m) => m.files))} geöffnete Dateien in den
              letzten 30 Minuten
            </>
          )}
        </p>
        <div
          className={styles["minutes"]}
          role="img"
          aria-label={`Seitenaufrufe pro Minute in den letzten 30 Minuten, zusammen ${views}`}
          onPointerLeave={() => setActive(undefined)}
        >
          {minutes.map((m) => (
            <span
              key={m.at}
              data-active={m.at === active || undefined}
              onPointerEnter={() => setActive(m.at)}
              onPointerDown={() => setActive(m.at)}
            >
              <i style={{ height: `${(m.views / top) * 100}%` }} />
            </span>
          ))}
        </div>
        <div className={styles["minuteAxis"]} aria-hidden>
          <span>vor 30 Minuten</span>
          <span>jetzt</span>
        </div>
      </div>
    </section>
  );
}

function OpenPages({ live }: { live: StatisticsLive }) {
  const top = Math.max(1, ...live.pages.map((p) => p.count));

  return (
    <Panel title="Offene Seiten">
      {live.pages_hidden ? (
        <p className={styles["empty"]}>
          Gerade sind weniger als drei Personen hier. Damit niemand erkennen
          kann, wer was liest, erscheinen offene Seiten erst ab drei.
        </p>
      ) : live.pages.length === 0 ? (
        <p className={styles["empty"]}>Gerade ist keine Seite offen.</p>
      ) : (
        <ol className={styles["bars"]}>
          {live.pages.map((p) => (
            <li key={`${p.route} ${p.key ?? ""}`}>
              <span className={styles["barName"]}>
                <SubjectName
                  kind={p.kind}
                  subjectKey={p.key}
                  known={!!p.label}
                  path={p.path}
                >
                  {p.label ?? routeLabel(p.route)}
                </SubjectName>
              </span>
              <span className={styles["barValue"]}>{formatCount(p.count)}</span>
              <span />
              <span className={styles["bar"]} aria-hidden>
                <i style={{ width: `${(p.count / top) * 100}%` }} />
              </span>
            </li>
          ))}
        </ol>
      )}
    </Panel>
  );
}

function Happenings({
  items,
  canOpenMembers,
}: {
  items: StatisticsHappening[];
  canOpenMembers: boolean;
}) {
  const now = Date.now();

  return (
    <Panel title="Zuletzt passiert">
      {items.length === 0 ? (
        <p className={styles["empty"]}>
          In den letzten sieben Tagen ist nichts dazugekommen.
        </p>
      ) : (
        <ol className={styles["feed"]}>
          {items.map((h, i) => (
            <li key={`${h.at} ${h.kind} ${i}`}>
              <span>{HAPPENING[h.kind] ?? h.kind}</span>
              <span className={styles["barName"]}>
                <SubjectName
                  kind={h.subject?.kind}
                  subjectKey={h.subject?.key}
                  known={h.subject?.kind !== "member" || canOpenMembers}
                  path={h.path}
                >
                  {h.name}
                </SubjectName>
              </span>
              <time dateTime={h.at}>{formatAgo(h.at, now)}</time>
            </li>
          ))}
        </ol>
      )}
    </Panel>
  );
}

function Attendance({
  online,
  today,
}: {
  online: { id: string; name: string; handle: string }[];
  today: StatisticsAttendance[] | undefined;
}) {
  const known = new Map(today?.map((t) => [t.id, t]));
  const onlineIDs = new Set(online.map((m) => m.id));
  const earlier = today?.filter((t) => !onlineIDs.has(t.id)) ?? [];
  const now = Date.now();

  const detail = (t: StatisticsAttendance | undefined) =>
    t && t.active_seconds > 0
      ? `heute ${formatDuration(t.active_seconds)}`
      : undefined;

  return (
    <div className={styles["stack"]}>
      <Panel title="Online" description={formatCount(online.length)}>
        {online.length === 0 ? (
          <p className={styles["empty"]}>Gerade ist niemand angemeldet da.</p>
        ) : (
          <ul className={styles["people"]}>
            {online.map((m) => (
              <li key={m.id}>
                <SubjectName
                  kind="member"
                  subjectKey={m.id}
                  known={!!today}
                  path={`/m/${m.handle}`}
                >
                  {m.name}
                </SubjectName>
                <span>{detail(known.get(m.id))}</span>
              </li>
            ))}
          </ul>
        )}
      </Panel>
      {today && (
        <Panel
          title="Heute schon da gewesen"
          description={formatCount(earlier.length)}
        >
          {earlier.length === 0 ? (
            <p className={styles["empty"]}>Heute war sonst noch niemand da.</p>
          ) : (
            <ul className={styles["people"]}>
              {earlier.map((t) => (
                <li key={t.id}>
                  <SubjectName kind="member" subjectKey={t.id} known>
                    {t.name}
                  </SubjectName>
                  <span>
                    {[formatAgo(t.last_seen_at, now), detail(t)]
                      .filter(Boolean)
                      .join(", ")}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </Panel>
      )}
    </div>
  );
}
