"use client";

import { useState } from "react";

import {
  useAdminStatisticsMarket,
  useAdminStatisticsReport,
} from "@/api/openapi-client/admin";
import {
  StatisticsMarket,
  StatisticsMarketCategory,
  StatisticsMarketListing,
} from "@/api/openapi-schema";
import { useMarketCategories } from "@/components/marketplace/useMarketCategories";

import styles from "./center.module.css";

import { Bars } from "./Bars";
import { Column, DataTable } from "./DataTable";
import { Facts } from "./Facts";
import { FilterBar } from "./FilterBar";
import { LoadState, Panel, Views } from "./Panel";
import { Recorder } from "./Recorder";
import { SubjectName } from "./SubjectName";
import {
  formatCount,
  formatDate,
  formatPrice,
  formatShare,
  formatSpan,
} from "./format";
import { indexMetrics, metricsOf, readMeasures } from "./measures";
import type { Filters } from "./useFilters";

const CHANNELS = [
  "listing",
  "listing_sold",
  "listing_volume",
  "listing_offer",
  "listing_favourite",
];

export function MarketSection({ filters }: { filters: Filters }) {
  const { from, to, compare, step } = filters.params;
  const [selectedID, setSelectedID] = useState(CHANNELS[0]!);
  const report = useAdminStatisticsReport({
    from,
    to,
    compare,
    step,
    metric: metricsOf(CHANNELS),
  });
  const market = useAdminStatisticsMarket({ from, to });

  const readings = readMeasures(CHANNELS, indexMetrics(report.data));

  return (
    <>
      <FilterBar
        filters={filters}
        from={market.data?.from}
        busy={report.isLoading || market.isLoading}
        choices={["compare", "step"]}
      />
      {!report.data || !market.data ? (
        <LoadState
          error={report.error ?? market.error}
          onRetry={() => {
            void report.mutate();
            void market.mutate();
          }}
        />
      ) : (
        <div className={styles["body"]}>
          <Stock market={market.data} />
          <Recorder
            report={report.data}
            channels={readings}
            selected={readings.find((r) => r.measure.id === selectedID)!}
            onSelect={setSelectedID}
            onZoom={filters.zoomTo}
          />
          <div className={styles["panels"]}>
            <div className={styles["stack"]}>
              <Listings market={market.data} />
              <Categories rows={market.data.categories} />
            </div>
            <Outcome market={market.data} />
          </div>
        </div>
      )}
    </>
  );
}

function Stock({ market }: { market: StatisticsMarket }) {
  const { median_price_cents: price, median_days: days } = market;

  return (
    <Facts
      items={[
        { label: "Jetzt im Angebot", value: formatCount(market.active) },
        { label: "Reserviert", value: formatCount(market.reserved) },
        { label: "Unverkauft abgelaufen", value: formatCount(market.expired) },
        price !== undefined && {
          label: "Üblicher Preis",
          value: formatPrice(price),
        },
        days !== undefined && {
          label: "Verkauft nach",
          value: formatSpan(days * 24),
        },
        market.offer_share !== undefined && {
          label: "Preisvorschläge liegen bei",
          value: `${formatShare(market.offer_share, 1)} vom Preis`,
        },
      ]}
    />
  );
}

const LISTING_VIEWS = {
  popular: "Meistgesehen",
  idle: "Ohne Interesse",
};

const TITLE: Column<StatisticsMarketListing> = {
  id: "title",
  label: "Inserat",
  cell: (l) => (
    <SubjectName kind="listing" subjectKey={l.key} known path={l.path}>
      {l.title}
    </SubjectName>
  ),
};
const PRICE: Column<StatisticsMarketListing> = {
  id: "price",
  label: "Preis",
  cell: (l) => formatPrice(l.price_cents),
  sort: (l) => l.price_cents,
};

const STATUS: Record<string, string> = {
  active: "Verfügbar",
  reserved: "Reserviert",
  sold: "Verkauft",
};

const POPULAR_COLUMNS: Column<StatisticsMarketListing>[] = [
  TITLE,
  {
    id: "views",
    label: "Angesehen",
    cell: (l) => <strong>{formatCount(l.views)}</strong>,
    sort: (l) => l.views,
  },
  {
    id: "favourites",
    label: "Gemerkt",
    cell: (l) => formatCount(l.favourites),
    sort: (l) => l.favourites,
    minor: true,
  },
  {
    id: "offers",
    label: "Vorschläge",
    cell: (l) => formatCount(l.offers),
    sort: (l) => l.offers,
    minor: true,
  },
  { ...PRICE, minor: true },
  { id: "status", label: "Status", cell: (l) => STATUS[l.status] ?? l.status },
];

const IDLE_COLUMNS: Column<StatisticsMarketListing>[] = [
  TITLE,
  {
    id: "created",
    label: "Eingestellt",
    cell: (l) => formatDate(l.created_at),
    sort: (l) => -Date.parse(l.created_at),
  },
  {
    id: "views",
    label: "Angesehen",
    cell: (l) => formatCount(l.views),
    sort: (l) => l.views,
    minor: true,
  },
  { ...PRICE, minor: true },
];

function Listings({ market }: { market: StatisticsMarket }) {
  const [view, setView] = useState<keyof typeof LISTING_VIEWS>("popular");

  return (
    <Panel
      title="Inserate"
      action={<Views options={LISTING_VIEWS} value={view} onChange={setView} />}
    >
      {view === "idle" && market.idle_count > 0 && (
        <p className={styles["lead"]}>
          {market.idle_count === 1
            ? "Ein Inserat steht"
            : `${formatCount(market.idle_count)} Inserate stehen`}{" "}
          seit mindestens zwei Wochen online, ohne dass jemand es sich gemerkt
          oder einen Preis vorgeschlagen hat.
        </p>
      )}
      <DataTable
        key={view}
        label={LISTING_VIEWS[view]}
        rows={market[view]}
        rowKey={(l) => l.key}
        columns={view === "popular" ? POPULAR_COLUMNS : IDLE_COLUMNS}
        empty={
          view === "popular"
            ? "In diesem Zeitraum wurde nichts eingestellt."
            : "Für jedes ältere Inserat interessiert sich jemand."
        }
      />
    </Panel>
  );
}

function Categories({ rows }: { rows: StatisticsMarketCategory[] }) {
  const { label } = useMarketCategories();
  const columns: Column<StatisticsMarketCategory>[] = [
    { id: "name", label: "Kategorie", cell: (c) => label(c.category) },
    {
      id: "created",
      label: "Neu",
      cell: (c) => <strong>{formatCount(c.created)}</strong>,
      sort: (c) => c.created,
    },
    {
      id: "sold",
      label: "Verkauft",
      cell: (c) => formatCount(c.sold),
      sort: (c) => c.sold,
    },
    {
      id: "active",
      label: "Im Angebot",
      cell: (c) => formatCount(c.active),
      sort: (c) => c.active,
      minor: true,
    },
    {
      id: "price",
      label: "Üblicher Preis",
      cell: (c) =>
        c.median_price_cents === undefined
          ? "–"
          : formatPrice(c.median_price_cents),
      sort: (c) => c.median_price_cents ?? -1,
      minor: true,
    },
    {
      id: "days",
      label: "Verkauft nach",
      cell: (c) =>
        c.median_days === undefined ? "–" : formatSpan(c.median_days * 24),
      sort: (c) => c.median_days ?? -1,
      minor: true,
    },
  ];

  return (
    <Panel title="Was läuft gut?">
      <DataTable
        label="Kategorien im Flohmarkt"
        rows={rows}
        rowKey={(c) => c.category}
        columns={columns}
        empty="Auf dem Flohmarkt war in diesem Zeitraum nichts los."
      />
    </Panel>
  );
}

function Outcome({ market }: { market: StatisticsMarket }) {
  const { created, viewed, favourited, offered, sold } = market.outcome;

  return (
    <Panel title="Was wird aus neuen Inseraten?">
      {created === 0 ? (
        <p className={styles["empty"]}>
          In diesem Zeitraum wurde nichts eingestellt.
        </p>
      ) : (
        <>
          <Bars
            label="Was aus neuen Inseraten wurde"
            total={created}
            items={[
              { id: "created", name: "Eingestellt", value: created },
              { id: "viewed", name: "Angesehen", value: viewed },
              { id: "favourited", name: "Gemerkt", value: favourited },
              { id: "offered", name: "Mit Preisvorschlag", value: offered },
              { id: "sold", name: "Verkauft", value: sold },
            ]}
          />
          <p className={styles["note"]}>
            Zählt nur Inserate aus diesem Zeitraum. Neue können noch verkauft
            werden.
          </p>
        </>
      )}
    </Panel>
  );
}
