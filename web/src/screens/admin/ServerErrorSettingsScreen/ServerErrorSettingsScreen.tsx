"use client";

import { formatDate, formatDistanceToNow } from "date-fns";
import { de } from "date-fns/locale";
import { useState } from "react";

import { handle } from "@/api/client";
import {
  adminServerErrorDelete,
  adminServerErrorResolveAll,
  adminServerErrorUpdate,
  useAdminServerErrorList,
} from "@/api/openapi-client/admin";
import { ServerError } from "@/api/openapi-schema";
import { EmptyState } from "@/components/site/EmptyState";
import { PaginationControls } from "@/components/site/PaginationControls/PaginationControls";
import { UnreadyBanner } from "@/components/site/Unready";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Heading } from "@/components/ui/heading";
import { CardBox, HStack, LStack, WStack, styled } from "@/styled-system/jsx";
import { CardBox as cardBox, lstack } from "@/styled-system/patterns";

type Filter = "open" | "resolved" | "all";

const FILTERS: { value: Filter; label: string }[] = [
  { value: "open", label: "Offen" },
  { value: "resolved", label: "Erledigt" },
  { value: "all", label: "Alle" },
];

function resolvedParam(filter: Filter) {
  if (filter === "all") return undefined;
  return filter === "resolved";
}

export function ServerErrorSettingsScreen() {
  const [filter, setFilter] = useState<Filter>("open");
  const [page, setPage] = useState(1);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [resolvingAll, setResolvingAll] = useState(false);

  const { data, error, mutate } = useAdminServerErrorList(
    { resolved: resolvedParam(filter), page: page.toString() },
    { swr: { refreshInterval: 30_000 } },
  );

  if (!data) {
    return <UnreadyBanner error={error} />;
  }

  function handleFilter(next: Filter) {
    setFilter(next);
    setPage(1);
  }

  async function handleSetResolved(item: ServerError, resolved: boolean) {
    setBusyId(item.id);
    await handle(
      async () => {
        await adminServerErrorUpdate(item.id, { resolved });
        await mutate();
      },
      { cleanup: async () => setBusyId(null) },
    );
  }

  async function handleDelete(item: ServerError) {
    if (!window.confirm("Diesen Fehler endgültig löschen?")) return;

    setBusyId(item.id);
    await handle(
      async () => {
        await adminServerErrorDelete(item.id);
        await mutate();
      },
      { cleanup: async () => setBusyId(null) },
    );
  }

  async function handleResolveAll() {
    if (!window.confirm("Alle offenen Fehler als erledigt markieren?")) return;

    setResolvingAll(true);
    await handle(
      async () => {
        await adminServerErrorResolveAll();
        await mutate();
      },
      { cleanup: async () => setResolvingAll(false) },
    );
  }

  const hasOpen =
    filter !== "resolved" && data.server_errors.some((e) => !e.resolved_at);

  return (
    <CardBox className={lstack()} gap="4">
      <WStack>
        <Heading size="md">Serverfehler</Heading>
        <HStack gap="2">
          {hasOpen && (
            <Button
              type="button"
              size="xs"
              variant="outline"
              loading={resolvingAll}
              onClick={handleResolveAll}
            >
              Alle erledigen
            </Button>
          )}
          <Button
            type="button"
            size="xs"
            variant="subtle"
            onClick={() => mutate()}
          >
            Aktualisieren
          </Button>
        </HStack>
      </WStack>
      <styled.p>
        Interne Fehler (HTTP 500) und Abstürze des Servers, gleiche Fehler
        zusammengefasst. Ein erledigter Fehler wird automatisch wieder geöffnet,
        wenn er erneut auftritt. Ist <code>NTFY_URL</code> gesetzt, kommt bei
        neuen oder wiederkehrenden Fehlern eine Push-Nachricht. Erledigte Fehler
        werden nach 30 Tagen gelöscht.
      </styled.p>

      <HStack gap="2" flexWrap="wrap">
        {FILTERS.map((f) => (
          <Button
            key={f.value}
            type="button"
            size="xs"
            variant={filter === f.value ? "solid" : "outline"}
            onClick={() => handleFilter(f.value)}
          >
            {f.label}
          </Button>
        ))}
      </HStack>

      {data.server_errors.length === 0 ? (
        <EmptyState w="full" hideContributionLabel>
          {filter === "open"
            ? "Keine offenen Fehler. Alles läuft."
            : "Keine Fehler vorhanden."}
        </EmptyState>
      ) : (
        <>
          <ul className={lstack({ gap: "3" })}>
            {data.server_errors.map((item) => (
              <ServerErrorItem
                key={item.id}
                item={item}
                busy={busyId === item.id}
                onSetResolved={handleSetResolved}
                onDelete={handleDelete}
              />
            ))}
          </ul>

          <PaginationControls
            path="/admin"
            currentPage={page}
            totalPages={data.total_pages}
            pageSize={data.page_size}
            onClick={setPage}
          />
        </>
      )}
    </CardBox>
  );
}

function ServerErrorItem({
  item,
  busy,
  onSetResolved,
  onDelete,
}: {
  item: ServerError;
  busy: boolean;
  onSetResolved: (item: ServerError, resolved: boolean) => Promise<void>;
  onDelete: (item: ServerError) => Promise<void>;
}) {
  const resolved = Boolean(item.resolved_at);
  const lastSeen = new Date(item.last_seen_at);
  const firstSeen = new Date(item.first_seen_at);

  return (
    <li className={cardBox()}>
      <LStack gap="3">
        <WStack gap="2" alignItems="center" flexWrap="wrap">
          <HStack gap="2" flexWrap="wrap">
            <Badge variant="solid" colorPalette={resolved ? "gray" : "red"}>
              {item.status}
            </Badge>
            {item.panic && (
              <Badge variant="solid" colorPalette="orange">
                Absturz
              </Badge>
            )}
            {resolved && <Badge variant="outline">Erledigt</Badge>}
            <Badge variant="outline">{item.count}×</Badge>
          </HStack>

          <styled.time
            fontSize="xs"
            color="fg.muted"
            title={formatDate(lastSeen, "dd.MM.yyyy HH:mm:ss")}
          >
            zuletzt{" "}
            {formatDistanceToNow(lastSeen, { addSuffix: true, locale: de })}
          </styled.time>
        </WStack>

        <styled.code fontSize="sm" fontWeight="medium" overflowWrap="anywhere">
          {item.method} {item.route}
        </styled.code>

        <styled.details>
          <styled.summary cursor="pointer" fontSize="sm" color="fg.muted">
            Fehlermeldung
          </styled.summary>
          <styled.pre
            mt="2"
            p="2"
            fontSize="xs"
            whiteSpace="pre-wrap"
            overflowWrap="anywhere"
            bg="bg.subtle"
            borderRadius="md"
          >
            {item.message || "(keine Meldung)"}
          </styled.pre>
        </styled.details>

        <LStack gap="1" fontSize="xs" color="fg.muted">
          <span>
            Erstmals am {formatDate(firstSeen, "dd.MM.yyyy HH:mm")}, zuletzt am{" "}
            {formatDate(lastSeen, "dd.MM.yyyy HH:mm")}
          </span>
          {item.last_trace_id && (
            <styled.span overflowWrap="anywhere">
              Trace-ID: {item.last_trace_id}
            </styled.span>
          )}
        </LStack>

        <HStack gap="2" justify="end" flexWrap="wrap">
          <Button
            type="button"
            size="xs"
            variant="subtle"
            colorPalette="red"
            disabled={busy}
            onClick={() => onDelete(item)}
          >
            Löschen
          </Button>
          <Button
            type="button"
            size="xs"
            variant={resolved ? "outline" : "solid"}
            loading={busy}
            onClick={() => onSetResolved(item, !resolved)}
          >
            {resolved ? "Wieder öffnen" : "Als erledigt markieren"}
          </Button>
        </HStack>
      </LStack>
    </li>
  );
}
