"use client";

import type { PDFDocumentProxy, RenderTask } from "pdfjs-dist";
import { ReactNode, useEffect, useRef, useState } from "react";

import { styled } from "@/styled-system/jsx";

type PageSize = { width: number; height: number };

type ViewerState =
  | { status: "loading" }
  | { status: "failed" }
  | { status: "ready"; doc: PDFDocumentProxy; pages: PageSize[] };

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
};

export function PdfPageViewer({ url, title, loading, failed }: Props) {
  const scrollRef = useRef<HTMLDivElement>(null);
  const [state, setState] = useState<ViewerState>({ status: "loading" });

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

      if (!cancelled) setState({ status: "ready", doc, pages });
    })().catch(() => {
      if (!cancelled) setState({ status: "failed" });
    });

    return () => {
      cancelled = true;
      destroy?.();
    };
  }, [url]);

  if (state.status === "loading") return loading;
  if (state.status === "failed") return failed;

  return (
    <styled.div
      ref={scrollRef}
      role="document"
      aria-label={title}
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
}: {
  doc: PDFDocumentProxy;
  pageNumber: number;
  size: PageSize;
  scrollRoot: React.RefObject<HTMLDivElement | null>;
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

  return (
    <styled.div
      ref={frameRef}
      w="full"
      maxW="breakpoint-md"
      flexShrink="0"
      bgColor="white"
      boxShadow="sm"
      style={{ aspectRatio: `${size.width} / ${size.height}` }}
    >
      <styled.canvas ref={canvasRef} display="block" w="full" h="full" />
    </styled.div>
  );
}
