"use client";

import { ImageOff } from "lucide-react";
import {
  ComponentProps,
  Ref,
  SyntheticEvent,
  useCallback,
  useLayoutEffect,
  useRef,
  useState,
} from "react";

import { cx } from "@/styled-system/css";

import styles from "./ListingImage.module.css";

type State = "loading" | "loaded" | "error";

const revealed = new Set<string>();

type Props = Omit<ComponentProps<"img">, "ref"> & {
  ref?: Ref<HTMLImageElement>;
  frameClassName?: string;
  variant?: "framed" | "soft";
  reveal?: boolean;
};

export function ListingImage({
  ref,
  src,
  className,
  frameClassName,
  variant = "framed",
  reveal = true,
  onLoad,
  onError,
  ...rest
}: Props) {
  const [state, setState] = useState<State>("loading");
  const [instant, setInstant] = useState(false);
  const node = useRef<HTMLImageElement | null>(null);

  useLayoutEffect(() => {
    const img = node.current;
    const seen = typeof src === "string" && revealed.has(src);
    if (img?.complete && img.naturalWidth > 0) {
      setInstant(true);
      setState("loaded");
    } else {
      setInstant(seen);
      setState("loading");
    }
  }, [src]);

  const setRef = useCallback(
    (img: HTMLImageElement | null) => {
      node.current = img;
      if (typeof ref === "function") ref(img);
      else if (ref) ref.current = img;
    },
    [ref],
  );

  function handleLoad(e: SyntheticEvent<HTMLImageElement>) {
    if (typeof src === "string") revealed.add(src);
    setState("loaded");
    onLoad?.(e);
  }

  function handleError(e: SyntheticEvent<HTMLImageElement>) {
    setState("error");
    onError?.(e);
  }

  const img = (
    <img
      ref={setRef}
      src={src}
      data-state={state}
      data-instant={instant || !reveal || undefined}
      onLoad={handleLoad}
      onError={handleError}
      className={cx(
        variant === "soft" ? styles["soft"] : styles["reveal"],
        variant === "framed" && styles["fill"],
        className,
      )}
      {...rest}
    />
  );

  if (variant === "soft") return img;

  return (
    <span
      data-state={state}
      className={cx(styles["frame"], frameClassName)}
    >
      {img}
      {state === "error" && (
        <span className={styles["broken"]} aria-hidden>
          <ImageOff />
        </span>
      )}
    </span>
  );
}
