"use client";

import { MenuSelectionDetails, Portal } from "@ark-ui/react";

import { Category, Permission } from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { MoreAction } from "@/components/site/Action/More";
import { ArrowDownIcon, ArrowUpIcon, PromoteCategoryIcon } from "@/components/ui/icons/Arrow";
import { Heading } from "@/components/ui/heading";
import * as Menu from "@/components/ui/menu";
import { WEB_ADDRESS } from "@/config";
import { CategoryTree } from "@/lib/category/tree";
import { HStack, styled } from "@/styled-system/jsx";
import { useShare } from "@/utils/client";
import { hasPermission } from "@/utils/permissions";
import { useCopyToClipboard } from "@/utils/useCopyToClipboard";

import { CategoryCreateMenuItem } from "../CategoryCreate/CategoryCreateMenuItem";
import { CategoryDeleteMenuItem } from "../CategoryDelete/CategoryDeleteMenuItem";
import { CategoryEditMenuItem } from "../CategoryEdit/CategoryEdit";
import { CategoryHideMenuItem } from "../CategoryHideMenuItem";
import { CategoryMoveIntoMenuItem } from "../CategoryMoveIntoMenuItem";
import { useTranslation } from "@/lib/i18n";

type Props = {
  category: Category;
  onMoveUp?: () => void;
  onMoveDown?: () => void;
  onPromote?: () => void;
  moveTargets?: CategoryTree[];
  onMoveInto?: (targetCategory: string) => void;
};

export function useCategoryMenu({
  category,
  onMoveUp,
  onMoveDown,
  onPromote,
}: Props) {
  const t = useTranslation();
  const account = useSession();
  const [, copyToClipboard] = useCopyToClipboard();

  const isEditingEnabled = hasPermission(account, Permission.MANAGE_CATEGORIES);

  const isAdministrator = hasPermission(account, Permission.ADMINISTRATOR);

  const isSharingEnabled = useShare();

  const permalink = `${WEB_ADDRESS}/d/${category.slug}`;

  async function handleCopyLink() {
    await copyToClipboard(permalink);
  }

  async function handleShare() {
    await navigator.share({
      title: `${t.category.discussionCategory}: ${category.name}`,
      url: permalink,
      text: category.description,
    });
  }

  async function handleSelect({ value }: MenuSelectionDetails) {
    switch (value) {
      case "copy-link":
        return handleCopyLink();

      case "share":
        return handleShare();

      case "edit":
        // Handled by item component
        return;

      case "create-subcategory":
        // Handled by item component
        return;

      case "toggle-hidden":
        // Handled by item component
        return;

      case "delete":
        // Handled by item component
        return;

      case "move-into":
        // Handled by item component
        return;

      case "move-up":
        return onMoveUp?.();

      case "move-down":
        return onMoveDown?.();

      case "promote":
        return onPromote?.();
    }
  }

  return {
    isSharingEnabled,
    isEditingEnabled,
    isAdministrator,
    handlers: {
      handleSelect,
    },
  };
}

export function CategoryMenu(props: Props) {
  const { isSharingEnabled, isEditingEnabled, isAdministrator, handlers } =
    useCategoryMenu(props);
  const t = useTranslation();

  const { category, onMoveUp, onMoveDown, onPromote, moveTargets, onMoveInto } =
    props;

  const hasReorderActions =
    isEditingEnabled && (onMoveUp || onMoveDown || onPromote || onMoveInto);

  return (
    <Menu.Root lazyMount onSelect={handlers.handleSelect}>
      <Menu.Trigger asChild>
        <MoreAction size="xs" />
      </Menu.Trigger>

      <Portal>
        <Menu.Positioner>
          <Menu.Content minW="48" userSelect="none">
            <Menu.ItemGroup id="account">
              <Menu.ItemGroupLabel>
                <Heading size="sm">{category.name}</Heading>
                <styled.span color="fg.subtle">{t.category.discussionCategory}</styled.span>
              </Menu.ItemGroupLabel>

              <Menu.Separator />

              <Menu.Item value="copy-link">{t.actions.copyLink}</Menu.Item>
              {isSharingEnabled && <Menu.Item value="share">{t.actions.share}</Menu.Item>}
            </Menu.ItemGroup>

            {hasReorderActions && (
              <>
                <Menu.Separator />

                <Menu.ItemGroup id="reorder">
                  {onMoveUp && (
                    <Menu.Item value="move-up">
                      <HStack gap="1">
                        <ArrowUpIcon />
                        {t.category.moveUp}
                      </HStack>
                    </Menu.Item>
                  )}
                  {onMoveDown && (
                    <Menu.Item value="move-down">
                      <HStack gap="1">
                        <ArrowDownIcon />
                        {t.category.moveDown}
                      </HStack>
                    </Menu.Item>
                  )}
                  {onPromote && (
                    <Menu.Item value="promote">
                      <HStack gap="1">
                        <PromoteCategoryIcon />
                        {t.category.promoteToParentLevel}
                      </HStack>
                    </Menu.Item>
                  )}
                  {onMoveInto && moveTargets && (
                    <CategoryMoveIntoMenuItem
                      category={category}
                      tree={moveTargets}
                      onMoveInto={onMoveInto}
                    />
                  )}
                </Menu.ItemGroup>
              </>
            )}

            {isEditingEnabled && (
              <>
                <Menu.Separator />

                <Menu.ItemGroup id="manage">
                  <CategoryCreateMenuItem parentCategory={category} />
                  <CategoryEditMenuItem {...category} />
                  {isAdministrator && (
                    <CategoryHideMenuItem category={category} />
                  )}
                  <CategoryDeleteMenuItem {...category} />
                </Menu.ItemGroup>
              </>
            )}
          </Menu.Content>
        </Menu.Positioner>
      </Portal>
    </Menu.Root>
  );
}
