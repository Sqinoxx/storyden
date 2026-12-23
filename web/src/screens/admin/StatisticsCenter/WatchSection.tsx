"use client";

import {
  useAdminStatisticsSubscriptionGet,
  useAdminStatisticsWatch,
} from "@/api/openapi-client/admin";

import styles from "./center.module.css";

import { AlertPanel } from "./AlertPanel";
import { GoalPanel } from "./GoalPanel";
import { MarkerPanel } from "./MarkerPanel";
import { LoadState } from "./Panel";
import { SubscriptionPanel } from "./SubscriptionPanel";

const REFRESH = 5 * 60_000;

export function WatchSection({
  today,
  canEdit,
}: {
  today: string;
  canEdit: boolean;
}) {
  const { data, error, mutate } = useAdminStatisticsWatch({
    swr: { refreshInterval: REFRESH },
  });
  const { data: subscription } = useAdminStatisticsSubscriptionGet();
  if (!data) return <LoadState error={error} onRetry={() => mutate()} />;

  const silent =
    data.goals.length + data.alerts.length > 0 &&
    subscription &&
    !subscription.alert_notice &&
    !subscription.alert_email;
  const shared = { today, canEdit, onChange: () => mutate() };

  return (
    <div className={styles["body"]}>
      {silent && (
        <p className={styles["notice"]}>
          Du bekommst noch keine Nachricht, wenn eine Warnung zutrifft oder ein
          Ziel geschafft ist. Das schaltest du unter „Was du bekommst“ ein.
        </p>
      )}
      <div className={styles["panels"]}>
        <div className={styles["stack"]}>
          <GoalPanel goals={data.goals} {...shared} />
          <MarkerPanel today={today} canEdit={canEdit} />
        </div>
        <div className={styles["stack"]}>
          <AlertPanel alerts={data.alerts} {...shared} />
          <SubscriptionPanel />
        </div>
      </div>
    </div>
  );
}
