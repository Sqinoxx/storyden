"use client";

import { useState } from "react";
import { toast } from "sonner";

import { handle } from "@/api/client";
import {
  adminStatisticsSubscriptionUpdate,
  adminStatisticsWeekSend,
  useAdminStatisticsSubscriptionGet,
} from "@/api/openapi-client/admin";
import type { StatisticsSubscriptionInput } from "@/api/openapi-schema";

import styles from "./center.module.css";

import { Panel } from "./Panel";

type Channel = keyof StatisticsSubscriptionInput;

const TOPICS: {
  title: string;
  description: string;
  notice: Channel;
  email: Channel;
}[] = [
  {
    title: "Warnungen und Ziele",
    description: "Sobald eine Warnung zutrifft oder ein Ziel geschafft ist",
    notice: "alert_notice",
    email: "alert_email",
  },
  {
    title: "Wochenbericht",
    description: "Montags um 7 Uhr über die Woche davor",
    notice: "report_notice",
    email: "report_email",
  },
];

export function SubscriptionPanel() {
  const { data, mutate } = useAdminStatisticsSubscriptionGet();
  const [sending, setSending] = useState(false);
  if (!data) return null;

  const canMail = data.mails && !!data.address;

  async function handleToggle(channel: Channel, checked: boolean) {
    if (!data) return;
    const { report_email, report_notice, alert_email, alert_notice } = data;
    const next = {
      report_email,
      report_notice,
      alert_email,
      alert_notice,
      [channel]: checked,
    };
    await handle(
      async () => {
        await mutate(adminStatisticsSubscriptionUpdate(next), {
          optimisticData: { ...data, ...next },
          rollbackOnError: true,
          revalidate: false,
        });
      },
      {
        describeError: () => ({
          title: "Deine Auswahl wurde nicht gespeichert.",
        }),
      },
    );
  }

  async function handleSend() {
    setSending(true);
    await handle(
      async () => {
        await adminStatisticsWeekSend();
        toast.success("Der Bericht ist unterwegs.");
      },
      {
        describeError: () => ({
          title: "Der Bericht wurde nicht verschickt.",
          description: "Versuch es in ein paar Minuten noch einmal.",
        }),
        cleanup: async () => setSending(false),
      },
    );
  }

  return (
    <Panel title="Was du bekommst" description="Gilt nur für dich">
      <table className={styles["topics"]}>
        <thead>
          <tr>
            <th scope="col">
              <span className={styles["srOnly"]}>Thema</span>
            </th>
            <th scope="col">Im Forum</th>
            <th scope="col">Per E-Mail</th>
          </tr>
        </thead>
        <tbody>
          {TOPICS.map((t) => (
            <tr key={t.title}>
              <th scope="row">
                {t.title}
                <small>{t.description}</small>
              </th>
              <td>
                <input
                  type="checkbox"
                  aria-label={`${t.title} im Forum`}
                  checked={data[t.notice]}
                  onChange={(e) => handleToggle(t.notice, e.target.checked)}
                />
              </td>
              <td>
                <input
                  type="checkbox"
                  aria-label={`${t.title} per E-Mail`}
                  checked={canMail && data[t.email]}
                  disabled={!canMail}
                  onChange={(e) => handleToggle(t.email, e.target.checked)}
                />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <p className={styles["note"]}>
        {!data.mails
          ? "Dieses Forum kann gerade keine E-Mails verschicken."
          : data.address
            ? `E-Mails gehen an ${data.address}.`
            : "Für E-Mails brauchst du eine bestätigte Adresse in deinem Konto."}{" "}
        Ob „Im Forum“ auch als Push aufs Handy kommt, stellst du bei deinen
        Benachrichtigungen ein.
      </p>
      {canMail && (
        <button
          type="button"
          className={styles["more"]}
          disabled={sending}
          onClick={handleSend}
        >
          Letzten Wochenbericht jetzt an mich schicken
        </button>
      )}
    </Panel>
  );
}
