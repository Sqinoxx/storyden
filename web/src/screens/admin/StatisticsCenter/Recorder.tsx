"use client";

import { Download, LineChart as LineIcon, Table2 } from "lucide-react";
import { useState } from "react";
import {
  Area,
  CartesianGrid,
  ComposedChart,
  Line,
  MouseHandlerDataParam,
  ReferenceArea,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip,
  TooltipContentProps,
  XAxis,
  YAxis,
} from "recharts";

import { useAdminStatisticsMarkerList } from "@/api/openapi-client/admin";
import type { StatisticsReport } from "@/api/openapi-schema";

import styles from "./center.module.css";

import { ChangeMark } from "./ChangeMark";
import { Trace } from "./Trace";
import { formatValue, toCSV } from "./format";
import {
  PlacedMarker,
  bucketEnd,
  describeMarkers,
  markerName,
  placeMarkers,
  pointKey,
} from "./markers";
import { Reading, changeOf } from "./measures";
import {
  Range,
  addDays,
  daysBetween,
  formatDay,
  formatPoint,
  formatPointTick,
  formatRange,
} from "./range";

type Props = {
  report: StatisticsReport;
  channels: Reading[];
  selected: Reading;
  onSelect: (id: string) => void;
  onZoom?: (range: Range) => void;
};

export function Recorder({
  report,
  channels,
  selected,
  onSelect,
  onZoom,
}: Props) {
  const isChannel = channels.some((c) => c.measure.id === selected.measure.id);

  return (
    <section className={styles["recorder"]} aria-label="Verlauf">
      <div className={styles["channels"]}>
        {channels.map((reading) => (
          <button
            key={reading.measure.id}
            type="button"
            className={styles["channel"]}
            aria-pressed={reading.measure.id === selected.measure.id}
            onClick={() => onSelect(reading.measure.id)}
          >
            <span className={styles["channelName"]}>
              {reading.measure.label}
            </span>
            <span className={styles["channelValue"]}>
              {formatValue(reading.current, reading.measure.unit)}
            </span>
            <ChangeMark change={changeOf(reading)} />
            <Trace points={reading.points} />
          </button>
        ))}
      </div>
      <Plot
        report={report}
        reading={selected}
        attached={isChannel}
        onZoom={onZoom}
      />
    </section>
  );
}

function previousDate(report: StatisticsReport, date: string) {
  return report.previous_from
    ? addDays(report.previous_from, daysBetween(report.from, date))
    : undefined;
}

export function Plot({
  report,
  reading,
  attached,
  onZoom,
}: {
  report: StatisticsReport;
  reading: Reading;
  attached: boolean;
  onZoom?: (range: Range) => void;
}) {
  const [view, setView] = useState<"chart" | "table">("chart");
  const { measure, points, current, previous } = reading;
  const compared = points.some((p) => p.previous !== undefined);
  const known = points.some((p) => p.current !== undefined);
  const single = points.length === 1;

  const { data: stored } = useAdminStatisticsMarkerList();
  const markers = placeMarkers(stored?.markers ?? [], report, points);
  const explained = describeMarkers(markers);
  const [drag, setDrag] = useState<{ start: number; end: number }>();
  const canZoom = !!onZoom && report.step !== "hour" && points.length > 2;

  function indexAt({ activeTooltipIndex }: MouseHandlerDataParam) {
    const index = Number(activeTooltipIndex ?? NaN);
    return points[index] ? index : undefined;
  }

  function handleDragStart(at: MouseHandlerDataParam) {
    const start = indexAt(at);
    if (canZoom && start !== undefined) setDrag({ start, end: start });
  }

  function handleDragMove(at: MouseHandlerDataParam) {
    const end = indexAt(at);
    if (drag && end !== undefined && end !== drag.end)
      setDrag({ ...drag, end });
  }

  function handleDragEnd() {
    setDrag(undefined);
    if (!drag || drag.start === drag.end) return;
    const [first, last] = [drag.start, drag.end].sort((a, b) => a - b);
    onZoom?.({
      from: points[first!]!.date,
      to: bucketEnd(report, points, last!),
    });
  }

  const comparedWith =
    report.previous_from && report.previous_to
      ? formatRange(report.previous_from, report.previous_to)
      : undefined;

  function handleDownload() {
    const rows: (string | number | undefined)[][] = [
      [
        "Datum",
        ...(report.step === "hour" ? ["Stunde"] : []),
        measure.label,
        ...(compared ? ["Vergleich ab", "Vergleich"] : []),
      ],
      ...points.map((p) => [
        p.date,
        ...(report.step === "hour" ? [p.hour] : []),
        p.current,
        ...(compared ? [previousDate(report, p.date), p.previous] : []),
      ]),
    ];
    const url = URL.createObjectURL(
      new Blob([toCSV(rows)], { type: "text/csv;charset=utf-8" }),
    );
    const link = document.createElement("a");
    link.href = url;
    link.download = `${measure.label} ${report.from} bis ${report.to}.csv`;
    link.click();
    URL.revokeObjectURL(url);
  }

  return (
    <div className={styles["plot"]} data-attached={attached || undefined}>
      <header className={styles["plotHead"]}>
        <div>
          <h2>{measure.label}</h2>
          <p>{measure.hint}</p>
        </div>
        <div className={styles["tools"]}>
          <button
            type="button"
            aria-pressed={view === "table"}
            disabled={!known}
            onClick={() => setView(view === "chart" ? "table" : "chart")}
          >
            {view === "chart" ? <Table2 size={16} /> : <LineIcon size={16} />}
            {view === "chart" ? "Tabelle" : "Diagramm"}
          </button>
          <button type="button" disabled={!known} onClick={handleDownload}>
            <Download size={16} />
            CSV
          </button>
        </div>
      </header>

      <div className={styles["figure"]}>
        <strong>{formatValue(current, measure.unit)}</strong>
        <div>
          <ChangeMark change={changeOf(reading)} />
          {previous !== undefined && (
            <span>
              vorher {formatValue(previous, measure.unit)}
              {report.previous_until_hour !== undefined &&
                `, bis ${report.previous_until_hour + 1} Uhr`}
            </span>
          )}
          {previous === undefined && comparedWith && known && reading.since && (
            <span>
              Noch kein Vergleich möglich, gezählt wird seit{" "}
              {formatDay(reading.since)}.
            </span>
          )}
          {reading.everybody && (
            <span>Gibt es nur für alle zusammen, nicht pro Gruppe.</span>
          )}
        </div>
      </div>

      {compared && view === "chart" && (
        <ul className={styles["legend"]}>
          <li data-line="current">{formatRange(report.from, report.to)}</li>
          <li data-line="previous">{comparedWith}</li>
        </ul>
      )}

      {!known ? (
        <EmptyPlot reading={reading} hourly={report.step === "hour"} />
      ) : view === "table" ? (
        <PlotTable report={report} reading={reading} compared={compared} />
      ) : (
        <div className={styles["chart"]} data-zoom={canZoom || undefined}>
          <ResponsiveContainer width="100%" height="100%">
            <ComposedChart
              data={points}
              margin={{ top: 12, right: 12, left: 0, bottom: 0 }}
              accessibilityLayer
              onMouseDown={handleDragStart}
              onMouseMove={handleDragMove}
              onMouseUp={handleDragEnd}
              onMouseLeave={() => setDrag(undefined)}
            >
              <CartesianGrid stroke="var(--grid)" vertical={false} />
              <XAxis
                dataKey={pointKey}
                tickFormatter={(key: string) => {
                  const [date = "", hour] = key.split(" ");
                  return formatPointTick(
                    report.step,
                    date,
                    hour ? Number(hour) : undefined,
                  );
                }}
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
                allowDecimals={measure.unit !== "count"}
                domain={[0, "auto"]}
                tickFormatter={(v: number) => formatValue(v, measure.unit)}
              />
              <Tooltip
                cursor={{ stroke: "var(--muted)", strokeWidth: 1 }}
                isAnimationActive={false}
                content={(props) => (
                  <PlotTooltip
                    {...props}
                    report={report}
                    reading={reading}
                    markers={markers}
                  />
                )}
              />
              {markers.map((m) =>
                m.start === m.end ? (
                  <ReferenceLine
                    key={m.marker.id}
                    x={pointKey(points[m.start]!)}
                    stroke="var(--muted)"
                    strokeDasharray={
                      m.marker.kind === "release" ? "2 4" : "6 3"
                    }
                  />
                ) : (
                  <ReferenceArea
                    key={m.marker.id}
                    x1={pointKey(points[m.start]!)}
                    x2={pointKey(points[m.end]!)}
                    fill="var(--muted)"
                    fillOpacity={0.14}
                  />
                ),
              )}
              {drag && drag.start !== drag.end && (
                <ReferenceArea
                  x1={pointKey(points[Math.min(drag.start, drag.end)]!)}
                  x2={pointKey(points[Math.max(drag.start, drag.end)]!)}
                  fill="var(--lamp)"
                  fillOpacity={0.25}
                />
              )}
              {compared && (
                <Line
                  type="linear"
                  dataKey="previous"
                  stroke="var(--ghost)"
                  strokeWidth={2}
                  dot={single && { r: 4, fill: "var(--ghost)", strokeWidth: 0 }}
                  activeDot={{
                    r: 4,
                    fill: "var(--ghost)",
                    stroke: "var(--panel)",
                    strokeWidth: 2,
                  }}
                  isAnimationActive={false}
                />
              )}
              <Area
                type="linear"
                dataKey="current"
                stroke="var(--lamp)"
                strokeWidth={2}
                fill="var(--lamp)"
                fillOpacity={0.1}
                dot={
                  single && {
                    r: 5,
                    fill: "var(--lamp)",
                    fillOpacity: 1,
                    strokeWidth: 0,
                  }
                }
                activeDot={{
                  r: 5,
                  fill: "var(--lamp)",
                  stroke: "var(--panel)",
                  strokeWidth: 2,
                }}
                isAnimationActive={false}
              />
            </ComposedChart>
          </ResponsiveContainer>
        </div>
      )}
      {known && view === "chart" && (explained.length > 0 || canZoom) && (
        <div className={styles["marks"]}>
          <ul aria-label="Markierungen im Diagramm">
            {explained.map((text) => (
              <li key={text}>{text}</li>
            ))}
          </ul>
          {canZoom && <p>Im Diagramm ziehen, um hineinzuzoomen</p>}
        </div>
      )}
    </div>
  );
}

function EmptyPlot({ reading, hourly }: { reading: Reading; hourly: boolean }) {
  let text = "In diesem Zeitraum wurde das noch nicht gezählt.";
  if (reading.mixed) {
    text =
      "Dieser Wert lässt sich nicht pro Gruppe berechnen. Wähle oben „Alle“, um ihn zu sehen.";
  } else if (
    hourly &&
    reading.points.length === 0 &&
    reading.current !== undefined
  ) {
    text =
      "Für einzelne Stunden gibt es diesen Wert nicht. Wähle einen längeren Zeitraum, um den Verlauf zu sehen.";
  } else if (!reading.since) {
    text =
      "Dafür gibt es noch keine Daten. Sobald die ersten eintreffen, erscheint hier der Verlauf.";
  } else if (reading.current !== undefined || reading.points.length > 0) {
    text = `In diesem Zeitraum gibt es keinen Wert. Gezählt wird seit ${formatDay(reading.since)}.`;
  }
  return <p className={styles["empty"]}>{text}</p>;
}

function PlotTooltip({
  active,
  payload,
  report,
  reading,
  markers,
}: TooltipContentProps & {
  report: StatisticsReport;
  reading: Reading;
  markers: PlacedMarker[];
}) {
  const point = payload?.[0]?.payload as Reading["points"][number] | undefined;
  if (!active || !point) return null;
  const { unit } = reading.measure;
  const before = previousDate(report, point.date);
  const index = reading.points.indexOf(point);
  const here = markers.filter((m) => m.start <= index && index <= m.end);

  return (
    <div className={styles["tooltip"]}>
      {point.current !== undefined && (
        <p data-line="current">
          <strong>{formatValue(point.current, unit)}</strong>
          <span>{formatPoint(report.step, point.date, point.hour)}</span>
        </p>
      )}
      {point.previous !== undefined && before && (
        <p data-line="previous">
          <strong>{formatValue(point.previous, unit)}</strong>
          <span>{formatPoint(report.step, before, point.hour)}</span>
        </p>
      )}
      {here.map((m) => (
        <p key={m.marker.id} data-line="marker">
          <span>{markerName(m.marker)}</span>
        </p>
      ))}
    </div>
  );
}

function PlotTable({
  report,
  reading,
  compared,
}: {
  report: StatisticsReport;
  reading: Reading;
  compared: boolean;
}) {
  const { unit, label } = reading.measure;

  return (
    <div className={styles["tableScroll"]} tabIndex={0}>
      <table className={styles["table"]}>
        <thead>
          <tr>
            <th scope="col">Zeit</th>
            <th scope="col">{label}</th>
            {compared && <th scope="col">Vergleich</th>}
          </tr>
        </thead>
        <tbody>
          {reading.points.map((p) => (
            <tr key={`${p.date} ${p.hour ?? ""}`}>
              <th scope="row">{formatPoint(report.step, p.date, p.hour)}</th>
              <td>{formatValue(p.current, unit)}</td>
              {compared && <td>{formatValue(p.previous, unit)}</td>}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
