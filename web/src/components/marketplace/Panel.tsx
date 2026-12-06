import { styled } from "@/styled-system/jsx";

export const Panel = styled("section", {
  base: {
    display: "flex",
    flexDirection: "column",
    gap: "3",
    w: "full",
    p: "4",
    borderRadius: "xl",
    bg: "bg.default",
    borderWidth: "thin",
    borderStyle: "solid",
    borderColor: "border.subtle",
  },
  variants: {
    tone: {
      default: {},
      success: { bg: "bg.success", borderColor: "border.success" },
    },
  },
  defaultVariants: { tone: "default" },
});
