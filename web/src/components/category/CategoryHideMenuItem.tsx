"use client";

import { handle } from "@/api/client";
import { Category } from "@/api/openapi-schema";
import { HideIcon } from "@/components/ui/icons/HideIcon";
import { ShowIcon } from "@/components/ui/icons/ShowIcon";
import { Item } from "@/components/ui/menu";
import { useCategoryMutations } from "@/lib/category/mutation";
import { useHiddenCategoryIDs } from "@/lib/category/useHiddenCategories";
import { useTranslation } from "@/lib/i18n";
import { HStack } from "@/styled-system/jsx";

export function CategoryHideMenuItem({ category }: { category: Category }) {
  const t = useTranslation();
  const hiddenIDs = useHiddenCategoryIDs();
  const { revalidateList, updateCategory } = useCategoryMutations();

  const hidden = category.hidden ?? false;

  if (!hidden && hiddenIDs.has(category.id)) {
    return (
      <Item value="toggle-hidden" disabled>
        <HStack gap="1">
          <HideIcon w="4" />
          {t.category.hiddenByParent}
        </HStack>
      </Item>
    );
  }

  async function handleToggle() {
    await handle(
      async () => {
        await updateCategory(category.slug, { hidden: !hidden });
      },
      {
        promiseToast: {
          loading: t.category.updating,
          success: hidden ? t.category.shownToast : t.category.hiddenToast,
        },
        cleanup: async () => {
          await revalidateList();
        },
      },
    );
  }

  return (
    <Item value="toggle-hidden" onClick={handleToggle}>
      <HStack gap="1">
        {hidden ? <ShowIcon w="4" /> : <HideIcon w="4" />}
        {hidden ? t.category.showForEveryone : t.category.hideForEveryone}
      </HStack>
    </Item>
  );
}
