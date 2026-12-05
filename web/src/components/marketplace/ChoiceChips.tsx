"use client";

import { PropsWithChildren } from "react";
import { UseFormRegisterReturn } from "react-hook-form";

import { css } from "@/styled-system/css";
import { HStack, styled } from "@/styled-system/jsx";
import { SystemStyleObject } from "@/styled-system/types";

const chipBase = {
  display: "inline-flex",
  alignItems: "center",
  flexShrink: "0",
  minH: { base: "9", md: "8" },
  px: "3",
  fontSize: "sm",
  whiteSpace: "nowrap",
  borderRadius: "full",
  borderWidth: "thin",
  borderStyle: "solid",
  borderColor: "border.default",
  bg: "bg.default",
  color: "fg.default",
  cursor: "pointer",
  userSelect: "none",
  transitionProperty: "common",
  transitionDuration: "fast",
  _hover: { bg: "bg.muted" },
} satisfies SystemStyleObject;

const chipActive = {
  borderColor: "fg.default",
  bg: "fg.default",
  color: "bg.default",
  _hover: { bg: "fg.default" },
} satisfies SystemStyleObject;

const chipFocus = {
  outlineWidth: "medium",
  outlineStyle: "solid",
  outlineColor: "border.accent",
  outlineOffset: "0.5",
} satisfies SystemStyleObject;

type ChipProps = PropsWithChildren<{
  active: boolean;
  onClick: () => void;
}>;

export function Chip({ active, onClick, children }: ChipProps) {
  return (
    <button
      type="button"
      className={css(chipBase, active ? chipActive : undefined, {
        _focusVisible: chipFocus,
      })}
      aria-pressed={active}
      onClick={onClick}
    >
      {children}
    </button>
  );
}

type Option = { value: string; label: string };

type ChoiceChipsProps = {
  label: string;
  name: string;
  options: Option[];
  wrap?: boolean;
} & (
  | { registration: UseFormRegisterReturn; value?: never; onChange?: never }
  | {
      registration?: never;
      value: string;
      onChange: (value: string) => void;
    }
);

export function ChoiceChips({
  label,
  name,
  options,
  wrap = true,
  registration,
  value,
  onChange,
}: ChoiceChipsProps) {
  return (
    <HStack
      role="radiogroup"
      aria-label={label}
      gap="2"
      w="full"
      flexWrap={wrap ? "wrap" : "nowrap"}
      overflowX={wrap ? undefined : "auto"}
      scrollbar={wrap ? undefined : "hidden"}
    >
      {options.map((o) => (
        <styled.label key={o.value} display="inline-flex" flexShrink="0">
          <styled.input
            type="radio"
            className="peer"
            srOnly
            value={o.value}
            {...(registration
              ? registration
              : {
                  name,
                  checked: value === o.value,
                  onChange: () => onChange?.(o.value),
                })}
          />
          <span
            className={css(chipBase, {
              _peerChecked: chipActive,
              _peerFocusVisible: chipFocus,
            })}
          >
            {o.label}
          </span>
        </styled.label>
      ))}
    </HStack>
  );
}
