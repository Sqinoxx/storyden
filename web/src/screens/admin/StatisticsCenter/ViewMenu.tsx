"use client";

import { Popover } from "@ark-ui/react/popover";
import { Portal } from "@ark-ui/react/portal";
import { Bookmark, Check, Trash2 } from "lucide-react";
import Link from "next/link";
import { FormEvent, useState } from "react";

import { handle } from "@/api/client";
import {
  adminStatisticsViewCreate,
  adminStatisticsViewDelete,
  useAdminStatisticsViewList,
} from "@/api/openapi-client/admin";
import type { StatisticsView } from "@/api/openapi-schema";
import { useConfirmation } from "@/components/site/useConfirmation";

import styles from "./center.module.css";

const PATH = "/admin/statistik";
const MAX_NAME = 60;

export function ViewMenu({
  query,
  isAdmin,
}: {
  query: string;
  isAdmin: boolean;
}) {
  const [open, setOpen] = useState(false);
  const { data, mutate } = useAdminStatisticsViewList({
    swr: { enabled: open },
  });
  const views = data?.views ?? [];

  async function handleDelete(id: string) {
    await handle(
      async () => {
        await adminStatisticsViewDelete(id);
        await mutate();
      },
      { describeError: () => ({ title: "Die Ansicht wurde nicht gelöscht." }) },
    );
  }

  return (
    <Popover.Root
      open={open}
      onOpenChange={(e) => setOpen(e.open)}
      positioning={{ placement: "bottom-end" }}
      lazyMount
      unmountOnExit
    >
      <Popover.Trigger
        className={styles["settings"]}
        aria-label="Gespeicherte Ansichten"
      >
        <Bookmark size={16} aria-hidden />
        <span>Ansichten</span>
      </Popover.Trigger>
      <Portal>
        <Popover.Positioner>
          <Popover.Content className={`${styles["ink"]} ${styles["picker"]}`}>
            <Popover.Title className={styles["srOnly"]}>
              Gespeicherte Ansichten
            </Popover.Title>
            {views.length > 0 && (
              <ul className={styles["saved"]}>
                {views.map((v) => (
                  <SavedView
                    key={v.id}
                    view={v}
                    active={v.query === query}
                    canDelete={v.own || isAdmin}
                    onOpen={() => setOpen(false)}
                    onDelete={() => handleDelete(v.id)}
                  />
                ))}
              </ul>
            )}
            <SaveForm
              query={query}
              separated={views.length > 0}
              onSaved={() => mutate()}
            />
          </Popover.Content>
        </Popover.Positioner>
      </Portal>
    </Popover.Root>
  );
}

function SavedView({
  view,
  active,
  canDelete,
  onOpen,
  onDelete,
}: {
  view: StatisticsView;
  active: boolean;
  canDelete: boolean;
  onOpen: () => void;
  onDelete: () => Promise<void>;
}) {
  const { isConfirming, handleConfirmAction, handleCancelAction } =
    useConfirmation(onDelete);

  if (isConfirming) {
    return (
      <li>
        <span>„{view.name}“ löschen?</span>
        <div className={styles["rowActions"]}>
          <button type="button" data-danger onClick={handleConfirmAction}>
            Löschen
          </button>
          <button type="button" onClick={handleCancelAction}>
            Behalten
          </button>
        </div>
      </li>
    );
  }

  return (
    <li>
      <Link
        href={view.query ? `${PATH}?${view.query}` : PATH}
        aria-current={active ? "page" : undefined}
        onClick={onOpen}
      >
        <span>{view.name}</span>
        {view.shared && <small>{view.own ? "geteilt" : "vom Team"}</small>}
        {active && <Check size={16} aria-hidden />}
      </Link>
      {canDelete && (
        <div className={styles["rowActions"]}>
          <button
            type="button"
            aria-label={`Ansicht ${view.name} löschen`}
            title="Löschen"
            onClick={handleConfirmAction}
          >
            <Trash2 size={16} aria-hidden />
          </button>
        </div>
      )}
    </li>
  );
}

function SaveForm({
  query,
  separated,
  onSaved,
}: {
  query: string;
  separated: boolean;
  onSaved: () => Promise<unknown>;
}) {
  const [name, setName] = useState("");
  const [shared, setShared] = useState(false);
  const [busy, setBusy] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    await handle(
      async () => {
        await adminStatisticsViewCreate({ name: name.trim(), query, shared });
        await onSaved();
        setName("");
        setShared(false);
      },
      {
        describeError: () => ({
          title: "Die Ansicht wurde nicht gespeichert.",
        }),
        cleanup: async () => setBusy(false),
      },
    );
  }

  return (
    <form
      className={styles["saveView"]}
      data-separated={separated || undefined}
      onSubmit={handleSubmit}
    >
      <label>
        <span>Was du gerade siehst, speichern als</span>
        <input
          type="text"
          value={name}
          maxLength={MAX_NAME}
          placeholder="Zum Beispiel: Semesterstart"
          onChange={(e) => setName(e.target.value)}
        />
      </label>
      <label className={styles["check"]}>
        <input
          type="checkbox"
          checked={shared}
          onChange={(e) => setShared(e.target.checked)}
        />
        Auch für andere mit Zugang zur Statistik
      </label>
      <button
        type="submit"
        className={styles["primary"]}
        disabled={!name.trim() || busy}
      >
        Ansicht speichern
      </button>
    </form>
  );
}
