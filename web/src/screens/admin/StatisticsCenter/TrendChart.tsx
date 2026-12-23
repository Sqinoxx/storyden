"use client";

import {
  Area,
  CartesianGrid,
  ComposedChart,
  Line,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";

import styles from "./center.module.css";

export type TrendPoint = { id: string; value?: number; peak?: number };

export function TrendChart({
  points,
  format,
  formatTick,
  formatPoint,
  labels,
  top = "auto",
}: {
  points: TrendPoint[];
  format: (value: number) => string;
  formatTick: (id: string) => string;
  formatPoint: (id: string) => string;
  // Naming the lines is only needed when there is a second one.
  labels?: { value: string; peak: string };
  top?: number | "auto";
}) {
  const single = points.length === 1;

  return (
    <>
      {labels && (
        <ul className={styles["legend"]}>
          <li data-line="current">{labels.value}</li>
          <li data-line="previous">{labels.peak}</li>
        </ul>
      )}
      <div className={styles["chart"]} data-low>
        <ResponsiveContainer width="100%" height="100%">
          <ComposedChart
            data={points}
            margin={{ top: 12, right: 12, left: 0, bottom: 0 }}
            accessibilityLayer
          >
            <CartesianGrid stroke="var(--grid)" vertical={false} />
            <XAxis
              dataKey="id"
              tickFormatter={formatTick}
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
              domain={[0, top]}
              tickFormatter={format}
            />
            <Tooltip
              cursor={{ stroke: "var(--muted)", strokeWidth: 1 }}
              isAnimationActive={false}
              content={({ active, payload }) => {
                const point = payload?.[0]?.payload as TrendPoint | undefined;
                if (!active || point?.value === undefined) return null;
                return (
                  <div className={styles["tooltip"]}>
                    <p data-line="current">
                      <strong>{format(point.value)}</strong>
                      <span>{formatPoint(point.id)}</span>
                    </p>
                    {labels && point.peak !== undefined && (
                      <p data-line="previous">
                        <strong>{format(point.peak)}</strong>
                        <span>{labels.peak}</span>
                      </p>
                    )}
                  </div>
                );
              }}
            />
            {labels && (
              <Line
                type="linear"
                dataKey="peak"
                stroke="var(--ghost)"
                strokeWidth={2}
                dot={single && { r: 4, fill: "var(--ghost)", strokeWidth: 0 }}
                isAnimationActive={false}
              />
            )}
            <Area
              type="linear"
              dataKey="value"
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
              isAnimationActive={false}
            />
          </ComposedChart>
        </ResponsiveContainer>
      </div>
    </>
  );
}
