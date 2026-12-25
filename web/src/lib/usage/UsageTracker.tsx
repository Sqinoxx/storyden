"use client";

import { usePathname } from "next/navigation";
import { useReportWebVitals } from "next/web-vitals";
import { useEffect, useRef } from "react";

import { API_ADDRESS } from "@/config";

import { VisibleTimer, classifyLink, externalReferrer } from "./events";
import { flushUsage, trackUsage } from "./usage";

const MIN_PAGE_TIME = 1_000;
const VITALS = new Set(["LCP", "INP", "CLS", "TTFB", "FCP"]);

const timer = new VisibleTimer();
let current: string | undefined;
let detail: string | undefined;

function finishPage() {
  const spent = timer.take(performance.now());
  if (current && spent >= MIN_PAGE_TIME) {
    trackUsage({ t: "page_time", p: current, v: spent });
  }
}

function isReload() {
  const [entry] = performance.getEntriesByType("navigation");
  return (entry as PerformanceNavigationTiming | undefined)?.type === "reload";
}

function openPage(pathname: string) {
  if (current === pathname) return;

  const previous = current;
  finishPage();
  current = pathname;

  if (previous) {
    trackUsage({ t: "page_view", p: pathname, f: previous });
  } else if (isReload()) {
    trackUsage({ t: "page_view", p: pathname });
  } else {
    trackUsage({
      t: "page_view",
      p: pathname,
      r: externalReferrer(document.referrer, window.location.href),
      i: true,
    });
  }

  if (document.visibilityState === "visible") timer.start(performance.now());
}

type Metric = Parameters<Parameters<typeof useReportWebVitals>[0]>[0];

function reportVital(metric: Metric) {
  if (!VITALS.has(metric.name)) return;
  trackUsage({
    t: "vital",
    p: window.location.pathname,
    n: metric.name,
    q: metric.rating,
    v: metric.value,
  });
}

function onLinkClick(event: MouseEvent) {
  if (!event.isTrusted || event.defaultPrevented) return;
  if (event.type === "auxclick" && event.button !== 1) return;

  const anchor = (event.target as Element | null)?.closest?.("a[href]");
  if (!(anchor instanceof HTMLAnchorElement)) return;

  const found = classifyLink(
    anchor.href,
    anchor.hasAttribute("download"),
    window.location.href,
    API_ADDRESS,
  );
  if (found) trackUsage({ ...found, p: window.location.pathname });
}

function onVisibilityChange() {
  if (document.visibilityState === "visible") {
    timer.start(performance.now());
    return;
  }
  timer.pause(performance.now());
  finishPage();
  flushUsage();
}

function onPageHide() {
  finishPage();
  if (current) trackUsage({ t: "page_exit", p: current });
  flushUsage();
}

export function useUsageDetail(path: string | null) {
  useEffect(() => {
    detail = path ?? undefined;
    openPage(path ?? window.location.pathname);
    return () => {
      detail = undefined;
    };
  }, [path]);
}

export function UsageTracker() {
  const pathname = usePathname();
  useReportWebVitals(reportVital);

  useEffect(() => {
    if (pathname) openPage(detail ?? pathname);
  }, [pathname]);

  useEffect(() => {
    document.addEventListener("click", onLinkClick);
    document.addEventListener("auxclick", onLinkClick);
    document.addEventListener("visibilitychange", onVisibilityChange);
    window.addEventListener("pagehide", onPageHide);
    return () => {
      document.removeEventListener("click", onLinkClick);
      document.removeEventListener("auxclick", onLinkClick);
      document.removeEventListener("visibilitychange", onVisibilityChange);
      window.removeEventListener("pagehide", onPageHide);
    };
  }, []);

  return null;
}

export function UsageNotFound() {
  const reported = useRef(false);

  useEffect(() => {
    if (reported.current) return;
    reported.current = true;
    trackUsage({ t: "not_found", p: window.location.pathname });
  }, []);

  return null;
}
