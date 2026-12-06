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
  const [value, setValue] = useState([
    clamp(min ?? lower),
    clamp(max ?? upper),
  ]);

  const [loText, setLoText] = useState<string | null>(null);
  const [hiText, setHiText] = useState<string | null>(null);

  const [lo = lower, hi = upper] = value;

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
  const label =
    lo <= lower && hi >= upper
      ? t.marketplace.anyPrice
      : hi >= upper
        ? `${format(lo)}+`
        : `${format(lo)} – ${format(hi)}`;

  return (
    <LStack gap="1" justifyContent="center" px="1">
      <WStack fontSize="xs">
        <styled.span color="fg.muted">{t.marketplace.priceLabel}</styled.span>
        <styled.span fontWeight="medium">{label}</styled.span>
      </WStack>
      <ArkSlider.Root
        className={styles.root}
        min={lower}
        max={upper}
        step={step}
        value={value}
        aria-label={[t.marketplace.priceFrom, t.marketplace.priceTo]}
        onValueChange={(d) => setValue(d.value)}
        onValueChangeEnd={(d) => commit(d.value[0], d.value[1])}
      >
        <ArkSlider.Control className={cx(styles.control, controlStyle)}>
          <ArkSlider.Track className={styles.track}>
            <ArkSlider.Range className={styles.range} />
          </ArkSlider.Track>
          {value.map((v, index) => (
            <ArkSlider.Thumb
              key={index}
              index={index}
              className={cx(styles.thumb, thumbStyle)}
            >
              <span className={bubbleStyle}>
                {format(v)}
                {index === 1 && v >= upper ? "+" : ""}
              </span>
              <ArkSlider.HiddenInput />
            </ArkSlider.Thumb>
          ))}
        </ArkSlider.Control>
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

const styles = slider({ size: "md" });

const controlStyle = css({
  h: "10",
  cursor: "pointer",
  touchAction: "none",
});

const thumbStyle = css({
  w: "6",
  h: "6",
  cursor: "grab",
  _before: {
    content: '""',
    position: "absolute",
    inset: "-3",
    borderRadius: "full",
  },
  _hover: { transform: "none" },
  _active: { transform: "none" },
  _dragging: {
    cursor: "grabbing",
    boxShadow: "[0 0 0 6px token(colors.colorPalette.a4)]",
  },
});

const bubbleStyle = css({
  position: "absolute",
  bottom: "[100%]",
  left: "[50%]",
  mb: "2",
  px: "2",
  py: "0.5",
  borderRadius: "l2",
  bg: "fg.default",
  color: "bg.default",
  fontSize: "sm",
  fontWeight: "semibold",
  fontVariantNumeric: "tabular-nums",
  whiteSpace: "nowrap",
  pointerEvents: "none",
  boxShadow: "md",
  opacity: "0",
  transform: "translate(-50%, 4px)",
  transitionProperty: "[opacity, transform]",
  transitionDuration: "fast",
  "[data-dragging] > &, :focus-visible > &": {
    opacity: "1",
    transform: "translate(-50%, 0)",
  },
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
