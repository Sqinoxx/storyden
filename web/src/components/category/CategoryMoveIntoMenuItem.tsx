"use client";

import { useMemo } from "react";

import { Category } from "@/api/openapi-schema";
import { CategoryIcon } from "@/components/ui/icons/Category";
import * as Menu from "@/components/ui/menu";
import { CategoryTree, excludeSubtree } from "@/lib/category/tree";
import { useTranslation } from "@/lib/i18n";
import { HStack } from "@/styled-system/jsx";
import { useDisclosure } from "@/utils/useDisclosure";

import { CategoryPickerModal } from "./CategoryPickerModal/CategoryPickerModal";

type Props = {
  category: Category;
  tree: CategoryTree[];
  onMoveInto: (targetCategory: string) => void;
};

export function CategoryMoveIntoMenuItem({
  category,
  tree,
  onMoveInto,
}: Props) {
  const t = useTranslation();
  const disclosure = useDisclosure();

  const targets = useMemo(
    () => excludeSubtree(tree, category.id),
    [tree, category.id],
  );

  if (targets.length === 0) {
    return null;
  }

  return (
    <>
      <Menu.Item value="move-into" onClick={disclosure.onOpen}>
        <HStack gap="1">
          <CategoryIcon />
          {t.category.moveIntoCategory}
        </HStack>
      </Menu.Item>

      <CategoryPickerModal
        {...disclosure}
        title={t.category.moveIntoCategory}
        tree={targets}
        value={category.parent}
        isSelectable={() => true}
        onConfirm={onMoveInto}
      />
    </>
  );
}
