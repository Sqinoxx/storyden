import { ReactNode } from "react";

import styles from "./center.module.css";

export function Panel({
  title,
  description,
  action,
  children,
}: {
  title: string;
  description?: ReactNode;
  action?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section className={styles["panel"]}>
      <header className={styles["panelHead"]}>
        <h2>{title}</h2>
        {action}
        {description && <p>{description}</p>}
      </header>
      {children}
    </section>
  );
}

export function Views<T extends string>({
  options,
  value,
  onChange,
}: {
  options: Record<T, string>;
  value: T;
  onChange: (value: T) => void;
}) {
  return (
    <div className={styles["views"]}>
      {(Object.keys(options) as T[]).map((id) => (
        <button
          key={id}
          type="button"
          aria-pressed={id === value}
          onClick={() => onChange(id)}
        >
          {options[id]}
        </button>
      ))}
    </div>
  );
}

export function LoadState({
  error,
  onRetry,
}: {
  error: unknown;
  onRetry: () => void;
}) {
  if (!error) {
    return (
      <div className={styles["loading"]} role="status">
        <span className={styles["srOnly"]}>Statistik wird geladen</span>
      </div>
    );
  }
  return (
    <div className={styles["failed"]} role="alert">
      <p>Die Statistik konnte nicht geladen werden.</p>
      <button type="button" className={styles["primary"]} onClick={onRetry}>
        Erneut versuchen
      </button>
    </div>
  );
}
