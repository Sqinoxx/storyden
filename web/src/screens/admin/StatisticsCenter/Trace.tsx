import styles from "./center.module.css";

import type { Point } from "./measures";

const WIDTH = 96;
const HEIGHT = 28;
const PAD = 2;

export function Trace({ points }: { points: Point[] }) {
  const values = points.map((p) => p.current);
  const top = Math.max(0, ...values.map((v) => v ?? 0));
  const known = values.filter((v) => v !== undefined).length;

  if (known < 2) return <svg className={styles["trace"]} aria-hidden />;

  const x = (i: number) => PAD + (i / (values.length - 1)) * (WIDTH - 2 * PAD);
  const y = (v: number) =>
    HEIGHT - PAD - (top === 0 ? 0 : v / top) * (HEIGHT - 2 * PAD);

  let path = "";
  values.forEach((v, i) => {
    if (v === undefined) return;
    const command = i === 0 || values[i - 1] === undefined ? "M" : "L";
    path += `${command}${x(i).toFixed(1)} ${y(v).toFixed(1)}`;
  });

  return (
    <svg
      className={styles["trace"]}
      viewBox={`0 0 ${WIDTH} ${HEIGHT}`}
      preserveAspectRatio="none"
      aria-hidden
    >
      <path d={path} vectorEffect="non-scaling-stroke" />
    </svg>
  );
}
