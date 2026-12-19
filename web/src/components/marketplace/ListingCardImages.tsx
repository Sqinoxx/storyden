"use client";

import { ChevronLeft, ChevronRight } from "lucide-react";
import Link from "next/link";
import { useRef, useState } from "react";

import { useTranslation } from "@/lib/i18n";
import { css, cx } from "@/styled-system/css";
import { Box, HStack } from "@/styled-system/jsx";

import { ListingImage } from "./ListingImage";

const MAX_DOTS = 5;

type Props = {
  urls: string[];
  href?: string;
  faded?: boolean;
};

export function ListingCardImages({ urls, href, faded }: Props) {
  const t = useTranslation();
  const trackRef = useRef<HTMLDivElement>(null);
  const frame = useRef(0);
  const [index, setIndex] = useState(0);
  const [loadedUpTo, setLoadedUpTo] = useState(0);

  const multiple = urls.length > 1;

  function preload(upTo: number) {
    setLoadedUpTo((prev) => Math.max(prev, Math.min(upTo, urls.length - 1)));
  }

  function handleScroll() {
    cancelAnimationFrame(frame.current);
    frame.current = requestAnimationFrame(() => {
      const track = trackRef.current;
      if (!track || track.clientWidth === 0) return;
      const visible = Math.round(track.scrollLeft / track.clientWidth);
      setIndex(visible);
      preload(visible + 1);
    });
  }

  function go(delta: number) {
    const track = trackRef.current;
    if (!track) return;
    const next = Math.max(0, Math.min(urls.length - 1, index + delta));
    preload(next + 1);
    track.scrollTo({ left: next * track.clientWidth, behavior: "smooth" });
  }

  return (
    <Box
      position="relative"
      w="full"
      h="full"
      zIndex="docked"
      filter={faded ? "[grayscale(0.85)]" : undefined}
      opacity={faded ? "8" : undefined}
      className="group"
      onPointerEnter={multiple ? () => preload(index + 1) : undefined}
      onTouchStart={multiple ? () => preload(index + 1) : undefined}
    >
      <HStack
        ref={trackRef}
        onScroll={multiple ? handleScroll : undefined}
        gap="0"
        w="full"
        h="full"
        overflowX={multiple ? "auto" : "hidden"}
        overflowY="hidden"
        scrollSnapType="x"
        scrollSnapStrictness="mandatory"
        overscrollBehaviorX="contain"
        scrollbar="hidden"
      >
        {urls.map((url, i) => {
          const image =
            i <= loadedUpTo ? (
              <ListingImage
                src={url}
                alt=""
                loading={i === 0 ? undefined : "lazy"}
                decoding="async"
                draggable={false}
                className={imgClass}
              />
            ) : null;

          return href ? (
            <Link
              key={url + i}
              href={href}
              tabIndex={-1}
              aria-hidden
              draggable={false}
              className={slideClass}
            >
              {image}
            </Link>
          ) : (
            <div key={url + i} className={slideClass}>
              {image}
            </div>
          );
        })}
      </HStack>

      {multiple && (
        <>
          <HStack
            position="absolute"
            left="2"
            bottom="3"
            gap="1"
            pointerEvents="none"
            aria-hidden
          >
            {urls.slice(0, MAX_DOTS).map((url, i) => {
              const active = i === Math.min(index, MAX_DOTS - 1);
              return (
                <Box
                  key={url + i}
                  w={active ? "4" : "1.5"}
                  h="1.5"
                  borderRadius="full"
                  bg={active ? "white" : "white.a7"}
                  shadow="xs"
                  transitionProperty="[width, background-color]"
                  transitionDuration="fast"
                />
              );
            })}
          </HStack>

          {index > 0 && (
            <button
              type="button"
              tabIndex={-1}
              aria-label={t.marketplace.lightbox.previous}
              onClick={() => go(-1)}
              className={cx(arrowClass, css({ left: "1.5" }))}
            >
              <ChevronLeft />
            </button>
          )}
          {index < urls.length - 1 && (
            <button
              type="button"
              tabIndex={-1}
              aria-label={t.marketplace.lightbox.next}
              onClick={() => go(1)}
              className={cx(arrowClass, css({ right: "1.5" }))}
            >
              <ChevronRight />
            </button>
          )}
        </>
      )}
    </Box>
  );
}

const imgClass = css({
  objectFit: "cover",
  pointerEvents: "none",
  userSelect: "none",
});

const slideClass = css({
  display: "block",
  flexShrink: "0",
  w: "full",
  h: "full",
  scrollSnapAlign: "center",
  scrollSnapStop: "always",
});

const arrowClass = css({
  display: "none",
  position: "absolute",
  top: "0",
  bottom: "0",
  my: "auto",
  w: "7",
  h: "7",
  alignItems: "center",
  justifyContent: "center",
  borderRadius: "full",
  bg: "bg.default/80",
  color: "fg.default",
  shadow: "sm",
  cursor: "pointer",
  opacity: "0",
  transition: "opacity",
  "& svg": { w: "4", h: "4" },
  "@media (hover: hover)": { display: "flex" },
  _groupHover: { opacity: "full" },
  _focusVisible: { opacity: "full" },
});
