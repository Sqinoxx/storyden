import { Slider as ArkSlider } from "@ark-ui/react/slider";
import { ComponentProps, useState } from "react";

import { Input } from "@/components/ui/input";
import { useTranslation } from "@/lib/i18n";
import { formatCents } from "@/lib/marketplace/marketplace";
import { css, cx } from "@/styled-system/css";
import { HStack, LStack, WStack, styled } from "@/styled-system/jsx";
import { slider } from "@/styled-system/recipes";

const STEPS = [1, 2, 5, 10, 20, 50, 100, 200, 500, 1000];
const TARGET_STEPS = 50;
const FINE_DIVISIONS = 20;

function stepFor(span: number) {
  return (
    STEPS.find((s) => span / s <= TARGET_STEPS) ?? STEPS[STEPS.length - 1]!
  );
}

type Props = {
  boundsMin: number;
  boundsMax: number;
  min: number | null;
  max: number | null;
  onChange: (min: number | null, max: number | null) => void;
};

export function PriceRangeSlider({
  boundsMin,
  boundsMax,
  min,
  max,
  onChange,
}: Props) {
  const t = useTranslation();

  const step = stepFor(boundsMax - boundsMin);
  const lower = Math.floor(boundsMin / step) * step;
  const upper = Math.max(Math.ceil(boundsMax / step) * step, lower + step);

  const clamp = (v: number) => Math.min(Math.max(v, lower), upper);
  const snap = (v: number) => clamp(Math.round(v / step) * step);
  const [value, setValue] = useState([
    clamp(min ?? lower),
    clamp(max ?? upper),
  ]);

  const [loText, setLoText] = useState<string | null>(null);
  const [hiText, setHiText] = useState<string | null>(null);
  const [active, setActive] = useState(-1);

  const [rawLo = lower, rawHi = upper] = value;
  const lo = snap(rawLo);
  const hi = snap(rawHi);

  const commit = (a = lower, b = upper) => {
    onChange(a <= lower ? null : a, b >= upper ? null : b);
  };

  const commitText = (text: string | null, which: "lo" | "hi") => {
    if (text === null) return;
    const parsed = Number(text);
    if (text.trim() === "" || Number.isNaN(parsed)) {
      setLoText(null);
      setHiText(null);
      return;
    }
    const n = clamp(Math.round(parsed));
    const next = which === "lo" ? [Math.min(n, hi), hi] : [lo, Math.max(n, lo)];
    setLoText(null);
    setHiText(null);
    setValue(next);
    commit(next[0], next[1]);
  };
  const format = (euros: number) => formatCents(euros * 100);
  const percent = (v: number) => ((v - lower) / (upper - lower)) * 100;
  const loPct = percent(rawLo);
  const hiPct = percent(rawHi);
  const hiLabel = `${format(hi)}${hi >= upper ? "+" : ""}`;
  const merged = hiPct - loPct < MERGE_DISTANCE;

  const nudge = (key: string, shift: boolean) => {
    const dir = {
      ArrowRight: 1,
      ArrowUp: 1,
      PageUp: 10,
      ArrowLeft: -1,
      ArrowDown: -1,
      PageDown: -10,
    }[key];
    if (dir === undefined || (active !== 0 && active !== 1)) return false;
    const delta = dir * step * (shift ? 10 : 1);
    const next =
      active === 0
        ? [Math.min(snap(lo + delta), hi), hi]
        : [lo, Math.max(snap(hi + delta), lo)];
    setValue(next);
    commit(next[0], next[1]);
    return true;
  };

  const labels = merged
    ? [
        {
          key: "both",
          pct: (loPct + hiPct) / 2,
          text: lo === hi ? hiLabel : `${format(lo)} – ${hiLabel}`,
          indexes: [0, 1],
        },
      ]
    : [
        { key: "lo", pct: loPct, text: format(lo), indexes: [0] },
        { key: "hi", pct: hiPct, text: hiLabel, indexes: [1] },
      ];

  return (
    <LStack
      gap="1"
      justifyContent="center"
      px="1"
      data-testid="price-range-slider"
    >
      <ArkSlider.Root
        className={cx(styles.root, rootStyle)}
        min={lower}
        max={upper}
        step={step / FINE_DIVISIONS}
        value={value}
        aria-label={[t.marketplace.priceFrom, t.marketplace.priceTo]}
        onValueChange={(d) => setValue(d.value)}
        onValueChangeEnd={(d) => {
          const next = d.value.map(snap);
          setValue(next);
          commit(next[0], next[1]);
        }}
        onKeyDownCapture={(e) => {
          if (nudge(e.key, e.shiftKey)) e.preventDefault();
        }}
        onFocusChange={(d) => setActive(d.focusedIndex)}
      >
        <ArkSlider.Context>
          {(api) => (
            <ArkSlider.Control className={cx(styles.control, controlStyle)}>
              {labels.map((l) => (
                <span
                  key={l.key}
                  data-testid="price-thumb-label"
                  data-active={
                    api.dragging && l.indexes.includes(active) ? "" : undefined
                  }
                  className={labelStyle}
                  style={{
                    left: `${l.pct}%`,
                    transform: `translate(-${l.pct}%, -100%)`,
                    transformOrigin: `${l.pct}% 100%`,
                  }}
                >
                  {l.text}
                </span>
              ))}
              <ArkSlider.Track className={cx(styles.track, trackStyle)}>
                <ArkSlider.Range className={cx(styles.range, trackStyle)} />
              </ArkSlider.Track>
              {value.map((_, index) => (
                <ArkSlider.Thumb
                  key={index}
                  index={index}
                  className={cx(styles.thumb, thumbStyle)}
                >
                  <ArkSlider.HiddenInput />
                </ArkSlider.Thumb>
              ))}
            </ArkSlider.Control>
          )}
        </ArkSlider.Context>
      </ArkSlider.Root>
      <WStack>
        <PriceBox
          min={lower}
          max={upper}
          step={step}
          aria-label={t.marketplace.priceFrom}
          value={loText ?? lo}
          onChange={(e) => setLoText(e.target.value)}
          onBlur={() => commitText(loText, "lo")}
          onKeyDown={(e) => e.key === "Enter" && commitText(loText, "lo")}
        />
        <PriceBox
          min={lower}
          max={upper}
          step={step}
          aria-label={t.marketplace.priceTo}
          value={hiText ?? hi}
          onChange={(e) => setHiText(e.target.value)}
          onBlur={() => commitText(hiText, "hi")}
          onKeyDown={(e) => e.key === "Enter" && commitText(hiText, "hi")}
        />
      </WStack>
    </LStack>
  );
}

const MERGE_DISTANCE = 30;

const styles = slider({ size: "md" });

const rootStyle = css({ pt: "10" });

const trackStyle = css({ h: "2.5" });

const controlStyle = css({
  h: "12",
  cursor: "pointer",
  touchAction: "none",
});

const thumbStyle = css({
  w: "8",
  h: "8",
  borderWidth: "medium",
  cursor: "grab",
  _before: {
    content: '""',
    position: "absolute",
    inset: "-2",
    borderRadius: "full",
  },
  _hover: { transform: "none" },
  _active: { transform: "none" },
  _dragging: {
    cursor: "grabbing",
    boxShadow: "[0 0 0 6px token(colors.colorPalette.a4)]",
  },
});

const labelStyle = css({
  position: "absolute",
  top: "0",
  mt: "-1",
  px: "2",
  py: "0.5",
  borderRadius: "l2",
  borderWidth: "thin",
  borderColor: "border.default",
  bg: "bg.default",
  color: "fg.default",
  fontSize: "sm",
  fontWeight: "semibold",
  fontVariantNumeric: "tabular-nums",
  whiteSpace: "nowrap",
  pointerEvents: "none",
  boxShadow: "xs",
  transitionProperty:
    "[background-color, border-color, color, box-shadow, scale, translate]",
  transitionDuration: "fast",
  transitionTimingFunction: "default",
  "&[data-active]": {
    bg: "fg.default",
    borderColor: "fg.default",
    color: "bg.default",
    boxShadow: "md",
    scale: "[1.45]",
    translate: "[0 calc(var(--spacing-3) * -1)]",
  },
  _motionReduce: { transitionDuration: "[0s]" },
});

function PriceBox(props: ComponentProps<typeof Input>) {
  return (
    <HStack
      gap="1"
      h="7"
      w="20"
      px="2"
      borderWidth="thin"
      borderColor="border.default"
      borderRadius="l2"
      bg="bg.default"
      transitionProperty="common"
      transitionDuration="normal"
      _focusWithin={{ borderColor: "border.accent", boxShadow: "xs" }}
    >
      <Input
        size="xs"
        variant="ghost"
        type="number"
        inputMode="numeric"
        textAlign="right"
        fontVariantNumeric="tabular-nums"
        minW="0"
        css={{
          appearance: "textfield",
          "&::-webkit-inner-spin-button, &::-webkit-outer-spin-button": {
            WebkitAppearance: "none",
            m: "0",
          },
        }}
        {...props}
      />
      <styled.span fontSize="xs" color="fg.muted">
        €
      </styled.span>
    </HStack>
  );
}
