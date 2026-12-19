import styles from "./published-check.module.css";

export function PublishedCheck({
  label,
  size = "md",
}: {
  label?: string;
  size?: "md" | "lg";
}) {
  return (
    <span className={styles["root"]} data-size={size}>
      <svg className={styles["icon"]} viewBox="0 0 24 24" aria-hidden>
        <circle
          className={styles["ring"]}
          cx="12"
          cy="12"
          r="10"
          pathLength={1}
        />
        <path
          className={styles["tick"]}
          d="M7.5 12.5l3 3 6-6.5"
          pathLength={1}
        />
      </svg>
      {label && <span className={styles["label"]}>{label}</span>}
    </span>
  );
}
