import {
  ComponentProps,
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
} from "react";

import { styled } from "@/styled-system/jsx";

type Props = ComponentProps<typeof styled.textarea>;

export function AutoTextarea({ value, ...props }: Props) {
  const ref = useRef<HTMLTextAreaElement>(null);

  const fit = useCallback(() => {
    const el = ref.current;
    if (!el) return;
    el.style.height = "auto";
    el.style.height = `${el.scrollHeight + el.offsetHeight - el.clientHeight}px`;
  }, []);

  useLayoutEffect(fit, [fit, value]);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    let width = el.clientWidth;
    const observer = new ResizeObserver(() => {
      if (el.clientWidth === width) return;
      width = el.clientWidth;
      fit();
    });
    observer.observe(el);
    return () => observer.disconnect();
  }, [fit]);

  return (
    <styled.textarea
      ref={ref}
      value={value}
      resize="none"
      overflowY="hidden"
      {...props}
    />
  );
}
