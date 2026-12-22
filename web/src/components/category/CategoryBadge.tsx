import Link from "next/link";

import { CategoryReference } from "@/api/openapi-schema";
import { categoryColourCSS } from "@/lib/category/colours";

import { HideIcon } from "../ui/icons/HideIcon";
import { Badge, BadgeProps } from "../ui/badge";

type Props = {
  category: Pick<CategoryReference, "name" | "slug" | "colour">;
  asLink?: boolean;
  muted?: boolean;
};

export function CategoryBadge({
  category,
  asLink = true,
  muted = false,
  ...props
}: Props & BadgeProps) {
  const cssProps = categoryColourCSS(category.colour);

  const path = `/d/${category.slug}`;

  const children = (
    <Badge
      size="sm"
      style={cssProps}
      bgColor="colorPalette.bg"
      borderColor="colorPalette.border"
      color="colorPalette.fg"
      opacity={muted ? "5" : undefined}
      // as any: expression produces a union that is too complex... (???)
      {...(props as any)}
    >
      {muted && <HideIcon w="3" h="3" />}
      {category.name}
    </Badge>
  );

  if (asLink) {
    return <Link href={path}>{children}</Link>;
  }

  return children;
}
