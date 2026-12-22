"use client";

import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";

import { useAdminStatisticsFiles } from "@/api/openapi-client/admin";
import {
  StatisticsFile,
  StatisticsFileType,
  StatisticsFiles,
  StatisticsStorage,
  StatisticsUnreadPage,
} from "@/api/openapi-schema";
import { getCleanFilename } from "@/utils/asset";

import styles from "./center.module.css";

import { Column, DataTable } from "./DataTable";
import { FilterBar } from "./FilterBar";
import { LoadState, Panel } from "./Panel";
import { SubjectName } from "./SubjectName";
import {
  formatBytes,
  formatCount,
  formatDate,
  formatRunway,
  formatShare,
} from "./format";
import { fileTypeLabel } from "./labels";
import { formatDay, formatTick } from "./range";
import type { Filters } from "./useFilters";

export function FilesSection({ filters }: { filters: Filters }) {
  const { from, to } = filters.params;
  const { data, error, isLoading, mutate } = useAdminStatisticsFiles({
    from,
    to,
  });

  return (
    <>
      <FilterBar
        filters={filters}
        from={data?.from}
        busy={isLoading}
        choices={[]}
      />
      {!data ? (
        <LoadState error={error} onRetry={() => mutate()} />
      ) : (
        <div className={styles["body"]}>
          <StoragePanel storage={data.storage} />
          <div className={styles["panels"]}>
            <div className={styles["stack"]}>
              <Panel title="Meistgeöffnete Dateien">
                <DataTable
                  label="Meistgeöffnete Dateien"
                  rows={data.opened}
                  rowKey={(f) => `${f.kind} ${f.key}`}
                  columns={OPENED_COLUMNS}
                  empty="In diesem Zeitraum wurde keine Datei geöffnet."
                />
              </Panel>
              <UnopenedPanel data={data} />
            </div>
            <div className={styles["stack"]}>
              <TypesPanel types={data.types} total={data.storage.bytes} />
              <UnreadPanel data={data} />
            </div>
          </div>
        </div>
      )}
    </>
  );
}

function fileName(f: StatisticsFile) {
  if (f.name) return f.kind === "asset" ? getCleanFilename(f.name) : f.name;
  return f.kind === "asset"
    ? "Gelöschte oder verborgene Datei"
    : "Datei aus dem Drive";
}

const NAME_COLUMN: Column<StatisticsFile> = {
  id: "name",
  label: "Datei",
  cell: (f) => (
    <SubjectName kind={f.kind} subjectKey={f.key} known={!!f.name}>
      {fileName(f)}
    </SubjectName>
  ),
};

const OPENED_COLUMNS: Column<StatisticsFile>[] = [
  NAME_COLUMN,
  {
    id: "total",
    label: "Geöffnet",
    cell: (f) => <strong>{formatCount(f.previews + f.downloads)}</strong>,
    sort: (f) => f.previews + f.downloads,
  },
  {
    id: "previews",
    label: "Vorschau",
    cell: (f) => formatCount(f.previews),
    sort: (f) => f.previews,
    minor: true,
  },
  {
    id: "downloads",
    label: "Download",
    cell: (f) => formatCount(f.downloads),
    sort: (f) => f.downloads,
    minor: true,
  },
];

const UNOPENED_COLUMNS: Column<StatisticsFile>[] = [
  NAME_COLUMN,
  {
    id: "size",
    label: "Größe",
    cell: (f) => <strong>{formatBytes(f.size)}</strong>,
    sort: (f) => f.size,
  },
  {
    id: "created",
    label: "Hochgeladen",
    cell: (f) => (f.created_at ? formatDate(f.created_at) : "–"),
    sort: (f) => -Date.parse(f.created_at ?? ""),
    minor: true,
  },
];

function StoragePanel({ storage }: { storage: StatisticsStorage }) {
  const { disk_used: used, disk_total: total, full_in_days: left } = storage;
  const growing = storage.bytes_per_day > 0;

  return (
    <section className={styles["plot"]}>
      <header className={styles["plotHead"]}>
        <div>
          <h2>Speicher</h2>
          <p>Alle Dateien, die heute im Forum liegen, nach Upload-Datum.</p>
        </div>
      </header>
      <div className={styles["figure"]}>
        <strong>{formatBytes(storage.bytes)}</strong>
        <div>
          <span>{formatCount(storage.files)} Dateien</span>
          <span>
            {growing
              ? `zuletzt ${formatBytes(storage.bytes_per_day)} mehr pro Tag`
              : "in den letzten 90 Tagen kam nichts dazu"}
          </span>
        </div>
      </div>
      <div className={styles["chart"]} data-low>
        <ResponsiveContainer width="100%" height="100%">
          <AreaChart
            data={storage.points}
            margin={{ top: 12, right: 12, left: 0, bottom: 0 }}
            accessibilityLayer
          >
            <CartesianGrid stroke="var(--grid)" vertical={false} />
            <XAxis
              dataKey="day"
              tickFormatter={(day: string) => formatTick(day, undefined)}
              stroke="var(--muted)"
              fontSize={12}
              tickLine={false}
              axisLine={{ stroke: "var(--axis)" }}
              minTickGap={28}
              tickMargin={8}
            />
            <YAxis
              stroke="var(--muted)"
              fontSize={12}
              tickLine={false}
              axisLine={false}
              width={64}
              domain={[0, "auto"]}
              tickFormatter={formatBytes}
            />
            <Tooltip
              cursor={{ stroke: "var(--muted)", strokeWidth: 1 }}
              isAnimationActive={false}
              content={({ active, payload }) => {
                const point = payload?.[0]?.payload as
                  | StatisticsStorage["points"][number]
                  | undefined;
                return active && point ? (
                  <div className={styles["tooltip"]}>
                    <p data-line="current">
                      <strong>{formatBytes(point.bytes)}</strong>
                      <span>{formatDay(point.day)}</span>
                    </p>
                  </div>
                ) : null;
              }}
            />
            <Area
              type="linear"
              dataKey="bytes"
              stroke="var(--lamp)"
              strokeWidth={2}
              fill="var(--lamp)"
              fillOpacity={0.1}
              isAnimationActive={false}
              dot={storage.points.length === 1}
            />
          </AreaChart>
        </ResponsiveContainer>
      </div>
      {used !== undefined && total !== undefined ? (
        <div className={styles["disk"]}>
          <span className={styles["bar"]} aria-hidden>
            <i style={{ width: `${(used / total) * 100}%` }} />
          </span>
          <p>
            Auf dem Server sind {formatBytes(used)} von {formatBytes(total)}{" "}
            belegt.{" "}
            {left !== undefined &&
              `Wenn weiter so viel hochgeladen wird, reicht der Platz noch ${formatRunway(left)}.`}
          </p>
        </div>
      ) : (
        <p className={styles["note"]}>
          Wie voll der Server ist, steht hier nach der ersten gemessenen Stunde.
        </p>
      )}
    </section>
  );
}

function UnopenedPanel({ data }: { data: StatisticsFiles }) {
  return (
    <Panel title="Nie geöffnet">
      {!data.since ? (
        <p className={styles["empty"]}>
          Geöffnete Dateien werden noch nicht gezählt. Sobald die ersten Daten
          da sind, stehen hier Dateien, die niemand braucht.
        </p>
      ) : (
        <>
          <p className={styles["lead"]}>
            {formatCount(data.unopened_count)} von {formatCount(data.documents)}{" "}
            Dateien hat seit {formatDay(data.since)} niemand geöffnet. Zusammen
            belegen sie {formatBytes(data.unopened_bytes)}. Bilder zählen nicht
            mit.
          </p>
          <DataTable
            label="Nie geöffnete Dateien"
            rows={data.unopened}
            rowKey={(f) => f.key}
            columns={UNOPENED_COLUMNS}
            empty="Jede Datei wurde mindestens einmal geöffnet."
          />
        </>
      )}
    </Panel>
  );
}

function TypesPanel({
  types,
  total,
}: {
  types: StatisticsFileType[];
  total: number;
}) {
  const top = Math.max(1, ...types.map((t) => t.bytes));

  return (
    <Panel title="Was braucht Platz?">
      {types.length === 0 ? (
        <p className={styles["empty"]}>Es gibt noch keine Dateien.</p>
      ) : (
        <ol className={styles["bars"]}>
          {types.map((t) => (
            <li key={t.type}>
              <span className={styles["barName"]}>
                {fileTypeLabel(t.type)}{" "}
                <small>{formatCount(t.count)} Dateien</small>
              </span>
              <span className={styles["barValue"]}>{formatBytes(t.bytes)}</span>
              <span className={styles["barShare"]}>
                {formatShare(t.bytes, total)}
              </span>
              <span className={styles["bar"]} aria-hidden>
                <i style={{ width: `${(t.bytes / top) * 100}%` }} />
              </span>
            </li>
          ))}
        </ol>
      )}
    </Panel>
  );
}

const UNREAD_COLUMNS: Column<StatisticsUnreadPage>[] = [
  {
    id: "name",
    label: "Seite",
    cell: (p) => (
      <SubjectName kind="node" subjectKey={p.key} known>
        {p.name}
      </SubjectName>
    ),
  },
  {
    id: "updated",
    label: "Zuletzt geändert",
    cell: (p) => formatDate(p.updated_at),
  },
];

function UnreadPanel({ data }: { data: StatisticsFiles }) {
  return (
    <Panel title="Ungelesene Wiki-Seiten">
      {!data.since ? (
        <p className={styles["empty"]}>
          Aufrufe werden noch nicht gezählt. Danach stehen hier Seiten, die
          niemand liest.
        </p>
      ) : (
        <>
          <p className={styles["lead"]}>
            {formatCount(data.unread_page_count)} von{" "}
            {formatCount(data.published_pages)} Seiten hat seit{" "}
            {formatDay(data.since)} niemand geöffnet.
          </p>
          <DataTable
            label="Ungelesene Wiki-Seiten"
            rows={data.unread_pages}
            rowKey={(p) => p.key}
            columns={UNREAD_COLUMNS}
            empty="Jede Wiki-Seite wurde mindestens einmal gelesen."
          />
        </>
      )}
    </Panel>
  );
}
