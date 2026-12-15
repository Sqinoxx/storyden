"use client";

import { Layers } from "lucide-react";
import { useState } from "react";

import { useAdminServerServices } from "@/api/openapi-client/admin";
import type {
  ServerService,
  ServerServicePart,
  ServerServices,
} from "@/api/openapi-schema";
import { Button } from "@/components/ui/button";
import { Box, Flex, styled } from "@/styled-system/jsx";

import { StatSection } from "../StatisticsSettingsScreen/layout";

import { LoadBar } from "./ServerSettingsScreen";
import { formatBytes, formatDecimal, percentOf } from "./format";

const REFRESH_MS = 3000;

const SERVICE_LABEL: Record<string, string> = {
  storyden: "Forum",
  postgres: "Datenbank (Postgres)",
  ollama: "Lokale KI (Ollama)",
  caddy: "Webserver (Caddy)",
  ddns: "DynDNS",
  watchdog: "Watchdog",
  api: "API (Go)",
  web: "Website (Next.js)",
  system: "System & Rest",
};

const label = (name: string) => SERVICE_LABEL[name] ?? name;

const cpuText = (percent: number) =>
  `${formatDecimal(percent, percent < 10 ? 1 : 0)} %`;

export function ServicesSection() {
  const [open, setOpen] = useState(false);

  return (
    <StatSection
      title="Pro Dienst"
      description="CPU und Arbeitsspeicher aufgeteilt auf die einzelnen Dienste. Wird nur gemessen, solange diese Ansicht offen ist."
    >
      {open ? (
        <ServicesTable onClose={() => setOpen(false)} />
      ) : (
        <Box>
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => setOpen(true)}
          >
            <Layers size={16} />
            Nach Diensten aufschlüsseln
          </Button>
        </Box>
      )}
    </StatSection>
  );
}

function ServicesTable({ onClose }: { onClose: () => void }) {
  const { data, error } = useAdminServerServices({
    swr: { refreshInterval: REFRESH_MS },
  });

  return (
    <Flex
      direction="column"
      gap="3"
      p="4"
      borderRadius="lg"
      borderWidth="thin"
      borderColor="border.subtle"
      bgColor="bg.default"
      data-testid="server-services"
    >
      <Flex justifyContent="space-between" alignItems="center" gap="2">
        <styled.span fontSize="sm" fontWeight="medium" color="fg.muted">
          Anteil am ganzen Server
        </styled.span>
        <Button type="button" size="xs" variant="ghost" onClick={onClose}>
          Schließen
        </Button>
      </Flex>
      <ServicesBody data={data} failed={!!error && !data} />
    </Flex>
  );
}

function ServicesBody({
  data,
  failed,
}: {
  data: ServerServices | undefined;
  failed: boolean;
}) {
  if (failed) {
    return (
      <styled.span fontSize="sm" color="fg.error">
        Werte pro Dienst konnten nicht geladen werden.
      </styled.span>
    );
  }

  if (!data) {
    return (
      <styled.span fontSize="sm" color="fg.muted">
        Messe …
      </styled.span>
    );
  }

  if (!data.available) {
    return (
      <styled.span fontSize="sm" color="fg.muted">
        Auf diesem Server nicht verfügbar. Dafür braucht der Forum-Container
        lesenden Zugriff auf /sys/fs/cgroup und die Namensliste des Watchdogs
        (siehe docker-compose.yml der Ubuntu-Installation).
      </styled.span>
    );
  }

  return (
    <Flex direction="column" gap="2">
      {data.services.map((s) => (
        <ServiceRows key={s.name} service={s} memTotal={data.mem_total} />
      ))}
      <UsageRow part={data.other} memTotal={data.mem_total} muted />
      <Flex
        justifyContent="space-between"
        gap="2"
        pt="2"
        borderTopWidth="thin"
        borderColor="border.subtle"
        fontSize="xs"
        color="fg.muted"
        fontVariantNumeric="tabular-nums"
      >
        <span>Gesamt</span>
        <span>
          {cpuText(data.cpu_percent)} CPU · {formatBytes(data.mem_used)} von{" "}
          {formatBytes(data.mem_total)}
        </span>
      </Flex>
    </Flex>
  );
}

function ServiceRows({
  service,
  memTotal,
}: {
  service: ServerService;
  memTotal: number;
}) {
  return (
    <>
      <UsageRow
        part={service}
        memTotal={memTotal}
        memLimit={service.mem_limit}
      />
      {service.parts?.map((p) => (
        <UsageRow key={p.name} part={p} memTotal={memTotal} nested />
      ))}
    </>
  );
}

function UsageRow({
  part,
  memTotal,
  memLimit,
  nested,
  muted,
}: {
  part: ServerServicePart;
  memTotal: number;
  memLimit?: number;
  nested?: boolean;
  muted?: boolean;
}) {
  const memPercent = percentOf(part.mem_bytes, memTotal);
  const memDetail =
    memLimit !== undefined
      ? `${formatBytes(part.mem_bytes)} / ${formatBytes(memLimit, 0)}`
      : formatBytes(part.mem_bytes);

  return (
    <Flex
      alignItems="center"
      gap={{ base: "2", md: "4" }}
      flexWrap={{ base: "wrap", md: "nowrap" }}
      pl={nested ? "6" : "0"}
      data-testid="server-service-row"
    >
      <styled.span
        fontSize={nested ? "xs" : "sm"}
        fontWeight={nested ? "normal" : "medium"}
        color={nested || muted ? "fg.muted" : "fg.default"}
        w={{ base: "full", md: nested ? "40" : "48" }}
        flexShrink="0"
        truncate
      >
        {label(part.name)}
      </styled.span>
      <Meter
        title="CPU"
        percent={part.cpu_percent}
        text={cpuText(part.cpu_percent)}
      />
      <Meter
        title="RAM"
        percent={memPercent}
        text={memDetail}
        hint={
          memLimit !== undefined
            ? `${formatBytes(part.mem_bytes)} von ${formatBytes(memLimit)} Limit`
            : undefined
        }
      />
    </Flex>
  );
}

function Meter({
  title,
  percent,
  text,
  hint,
}: {
  title: string;
  percent: number;
  text: string;
  hint?: string;
}) {
  return (
    <Flex alignItems="center" gap="2" flex="1" minW="0">
      <styled.span fontSize="xs" color="fg.subtle" w="8" flexShrink="0">
        {title}
      </styled.span>
      <Box flex="1" minW="12">
        <LoadBar percent={percent} />
      </Box>
      <styled.span
        fontSize="xs"
        color="fg.default"
        w="28"
        textAlign="right"
        flexShrink="0"
        whiteSpace="nowrap"
        fontVariantNumeric="tabular-nums"
        title={hint}
      >
        {text}
      </styled.span>
    </Flex>
  );
}
