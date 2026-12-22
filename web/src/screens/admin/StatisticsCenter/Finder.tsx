"use client";

import { Combobox, createListCollection } from "@ark-ui/react/combobox";
import { Portal } from "@ark-ui/react/portal";
import { Search } from "lucide-react";
import { useDeferredValue, useState } from "react";

import { useAdminStatisticsSubjectFind } from "@/api/openapi-client/admin";
import type { StatisticsSubjectLink } from "@/api/openapi-schema";

import styles from "./center.module.css";

import { linkName } from "./SubjectView";
import { KIND_LABEL } from "./subjects";
import { useSubjectLink } from "./useFilters";

const MIN_LENGTH = 2;

export function Finder({ members }: { members: boolean }) {
  const { open } = useSubjectLink();
  const [input, setInput] = useState("");
  const q = useDeferredValue(input.trim());
  const enabled = q.length >= MIN_LENGTH;
  const { data } = useAdminStatisticsSubjectFind(
    { q },
    { swr: { enabled, dedupingInterval: 30_000 } },
  );

  const items = enabled ? (data?.subjects ?? []) : [];
  const collection = createListCollection<StatisticsSubjectLink>({
    items,
    itemToValue: (i) => `${i.kind}:${i.key}`,
    itemToString: linkName,
  });
  const label = members
    ? "Mitglied, Thema oder Datei suchen"
    : "Thema, Wiki-Seite oder Datei suchen";

  return (
    <Combobox.Root
      collection={collection}
      inputValue={input}
      onInputValueChange={(e) => setInput(e.inputValue)}
      value={[]}
      onValueChange={(e) => {
        const [found] = e.items;
        if (!found) return;
        open({ kind: found.kind, key: found.key });
        setInput("");
      }}
      selectionBehavior="clear"
      inputBehavior="autohighlight"
      positioning={{ placement: "bottom-end", sameWidth: true }}
      className={styles["finder"]}
    >
      <Combobox.Label className={styles["srOnly"]}>{label}</Combobox.Label>
      <Combobox.Control>
        <Search size={16} aria-hidden />
        <Combobox.Input placeholder={label} />
      </Combobox.Control>
      <Portal>
        <Combobox.Positioner className={styles["layer"]}>
          {enabled && data && (
            <Combobox.Content
              className={`${styles["ink"]} ${styles["picker"]} ${styles["found"]}`}
            >
              {items.length === 0 && <p>Nichts gefunden.</p>}
              {items.map((item) => (
                <Combobox.Item key={`${item.kind}:${item.key}`} item={item}>
                  <Combobox.ItemText>{linkName(item)}</Combobox.ItemText>
                  <span>{KIND_LABEL[item.kind]}</span>
                </Combobox.Item>
              ))}
            </Combobox.Content>
          )}
        </Combobox.Positioner>
      </Portal>
    </Combobox.Root>
  );
}
