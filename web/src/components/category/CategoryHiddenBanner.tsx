"use client";

import { Category } from "@/api/openapi-schema";
import { HideIcon } from "@/components/ui/icons/HideIcon";
import { useHiddenCategoryIDs } from "@/lib/category/useHiddenCategories";
import { useTranslation } from "@/lib/i18n";
import { HStack, styled } from "@/styled-system/jsx";

export function CategoryHiddenBanner({ category }: { category: Category }) {
  const t = useTranslation();
  const hiddenIDs = useHiddenCategoryIDs();

  if (!category.hidden && !hiddenIDs.has(category.id)) return null;

  return (
    <HStack
      w="full"
      gap="2"
      px="3"
      py="2"
      borderRadius="md"
      bg="bg.muted"
      color="fg.muted"
      fontSize="sm"
      data-testid="category-hidden-banner"
    >
      <HideIcon w="4" h="4" flexShrink="0" />
      <styled.span>
        {category.hidden ? t.category.hiddenHint : t.category.hiddenByParentHint}
      </styled.span>
    </HStack>
  );
}
