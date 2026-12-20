"use client";

import type { PDFDocumentProxy, RenderTask } from "pdfjs-dist";
import { ReactNode, useEffect, useRef, useState } from "react";

import { styled } from "@/styled-system/jsx";

import { PdfFind, PdfHit, findInPdf } from "./findInPdf";

type PageSize = { width: number; height: number };

type ViewerState =
  | { status: "loading" }
  | { status: "failed" }
  | {
      status: "ready";
      doc: PDFDocumentProxy;
      pages: PageSize[];
      transform: (m1: number[], m2: number[]) => number[];
    };

const MAX_PIXEL_RATIO = 2;

let workerPort: Worker | undefined;

async function loadPdfjs() {
  const pdfjs = await import("pdfjs-dist/legacy/build/pdf.mjs");

  if (!workerPort) {
    workerPort = new Worker(new URL("./pdf.worker.ts", import.meta.url), {
      type: "module",
    });
    pdfjs.GlobalWorkerOptions.workerPort = workerPort;
  }

  return pdfjs;
}

/**
 * Mobile WebKit clips a PDF shown in an iframe to its first page and Android
 * browsers do not render one at all, so on those devices the pages are drawn
 * here instead.
 */
export function canFramePdf(): boolean {
  if (typeof navigator === "undefined") return true;

  if (/iPad|iPhone|iPod|Android/i.test(navigator.userAgent)) return false;

  const iPadOS = navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1;
  return !iPadOS;
}

type Props = {
  url: string;
  title: string;
  loading: ReactNode;
  failed: ReactNode;
  find?: PdfFind;
};

export function PdfPageViewer({ url, title, loading, failed, find }: Props) {
  const scrollRef = useRef<HTMLDivElement>(null);
  const [state, setState] = useState<ViewerState>({ status: "loading" });
  const [hit, setHit] = useState<PdfHit | null>(null);
  const findQuery = find?.query;
  const findPage = find?.page;

  useEffect(() => {
    let cancelled = false;
    let destroy: (() => void) | undefined;

    setState({ status: "loading" });

    (async () => {
      const pdfjs = await loadPdfjs();
      const task = pdfjs.getDocument({ url, withCredentials: true });
      destroy = () => void task.destroy();

      const doc = await task.promise;
      const pages = await Promise.all(
        Array.from({ length: doc.numPages }, async (_, i) => {
          const page = await doc.getPage(i + 1);
          const { width, height } = page.getViewport({ scale: 1 });
          return { width, height };
        }),
      );

      if (!cancelled) {
        setState({
          status: "ready",
          doc,
          pages,
          transform: pdfjs.Util.transform,
        });
      }
    })().catch(() => {
      if (!cancelled) setState({ status: "failed" });
    });

    return () => {
      cancelled = true;
      destroy?.();
    };
  }, [url]);

  useEffect(() => {
    setHit(null);
    if (state.status !== "ready" || !findQuery) return;

    let cancelled = false;

    findInPdf(state.doc, { query: findQuery, page: findPage }, state.transform)
      .then((result) => {
        if (!cancelled) setHit(result);
      })
      .catch(() => {});

    return () => {
      cancelled = true;
    };
  }, [state, findQuery, findPage]);

  if (state.status === "loading") return loading;
  if (state.status === "failed") return failed;

  return (
    <styled.div
      ref={scrollRef}
      role="document"
      aria-label={title}
      position="relative"
      w="full"
      h="full"
      overflowY="auto"
      overscrollBehavior="contain"
      display="flex"
      flexDirection="column"
      alignItems="center"
      gap="2"
      p="2"
      bgColor="bg.muted"
      style={{ WebkitOverflowScrolling: "touch" }}
    >
      {state.pages.map((size, i) => (
        <PdfPage
          key={i}
          doc={state.doc}
          pageNumber={i + 1}
          size={size}
          scrollRoot={scrollRef}
          hit={hit?.page === i + 1 ? hit : undefined}
        />
      ))}
    </styled.div>
  );
}

function PdfPage({
  doc,
  pageNumber,
  size,
  scrollRoot,
  hit,
}: {
  doc: PDFDocumentProxy;
  pageNumber: number;
  size: PageSize;
  scrollRoot: React.RefObject<HTMLDivElement | null>;
  hit?: PdfHit;
}) {
  const frameRef = useRef<HTMLDivElement>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const frame = frameRef.current;
    const canvas = canvasRef.current;
    if (!frame || !canvas) return;

    let task: RenderTask | undefined;
    let drawn = false;

    // Canvas memory on iOS is capped, so pages far off screen are released.
    const release = () => {
      task?.cancel();
      task = undefined;
      drawn = false;
      canvas.width = 0;
      canvas.height = 0;
    };

    const draw = async () => {
      if (drawn) return;
      drawn = true;

      const page = await doc.getPage(pageNumber);
      if (!drawn) return;

      const ratio = Math.min(window.devicePixelRatio || 1, MAX_PIXEL_RATIO);
      const scale = (frame.clientWidth * ratio) / size.width;
      const viewport = page.getViewport({ scale });

      canvas.width = Math.floor(viewport.width);
      canvas.height = Math.floor(viewport.height);

      task = page.render({ canvas, viewport });
      await task.promise.catch(() => {});
    };

    const observer = new IntersectionObserver(
      ([entry]) => {
        if (entry?.isIntersecting) void draw();
        else release();
      },
      { root: scrollRoot.current, rootMargin: "150% 0px" },
    );

    observer.observe(frame);

    return () => {
      observer.disconnect();
      release();
    };
  }, [doc, pageNumber, size.width, scrollRoot]);

  useEffect(() => {
    const frame = frameRef.current;
    const root = scrollRoot.current;
    if (!hit || !frame || !root) return;

    const first = hit.rects[0];
    const anchor = first
      ? frame.offsetTop + (first.top + first.height / 2) * frame.clientHeight
      : frame.offsetTop + Math.min(frame.clientHeight, root.clientHeight) / 2;

    root.scrollTo({ top: Math.max(0, anchor - root.clientHeight / 2) });
  }, [hit, scrollRoot]);

  return (
    <styled.div
      ref={frameRef}
      position="relative"
      w="full"
      maxW="breakpoint-md"
      flexShrink="0"
      bgColor="white"
      boxShadow="sm"
      style={{ aspectRatio: `${size.width} / ${size.height}` }}
    >
      <styled.canvas ref={canvasRef} display="block" w="full" h="full" />
      {hit && <HitHighlight hit={hit} />}
    </styled.div>
  );
}

function HitHighlight({ hit }: { hit: PdfHit }) {
  return (
    <>
      <style jsx global>{`
        @keyframes pdfHitMark {
          0% {
            opacity: 0;
            transform: scale(1.6);
          }
          12% {
            opacity: 1;
            transform: scale(1);
          }
          24% {
            box-shadow: 0 0 0 var(--spacing-2) var(--colors-amber-a5);
          }
          36% {
            box-shadow: 0 0 0 0 transparent;
          }
          48% {
            box-shadow: 0 0 0 var(--spacing-2) var(--colors-amber-a5);
          }
          60% {
            opacity: 1;
            box-shadow: 0 0 0 0 transparent;
          }
          100% {
            opacity: 0;
          }
        }
        @keyframes pdfHitPage {
          0% {
            opacity: 0;
          }
          15%,
          60% {
            opacity: 1;
          }
          100% {
            opacity: 0;
          }
        }
      `}</style>

      {hit.rects.length === 0 ? (
        <styled.div
          aria-hidden
          position="absolute"
          inset="0"
          pointerEvents="none"
          borderRadius="sm"
          style={{
            opacity: 0,
            boxShadow: "inset 0 0 0 var(--spacing-1) var(--colors-amber-9)",
            animation: "pdfHitPage 2.4s ease-out 0.2s forwards",
          }}
        />
      ) : (
        hit.rects.map((r, i) => (
          <styled.div
            key={i}
            aria-hidden
            position="absolute"
            pointerEvents="none"
            borderRadius="xs"
            style={{
              left: `calc(${r.left * 100}% - var(--spacing-0\\.5))`,
              top: `${r.top * 100}%`,
              width: `calc(${r.width * 100}% + var(--spacing-1))`,
              height: `${r.height * 100}%`,
              opacity: 0,
              backgroundColor: "var(--colors-amber-a7)",
              outline: "var(--border-widths-medium) solid var(--colors-amber-9)",
              mixBlendMode: "multiply",
              animation: "pdfHitMark 2.8s ease-out 0.25s forwards",
            }}
          />
        ))
      )}
    </>
  );
}
