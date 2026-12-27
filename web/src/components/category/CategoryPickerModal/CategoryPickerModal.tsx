"use client";

import { SyntheticEvent, useState } from "react";

import { ModalDrawer } from "@/components/site/Modaldrawer/Modaldrawer";
import { Unready } from "@/components/site/Unready";
import { Button } from "@/components/ui/button";
import { CategoryTree } from "@/lib/category/tree";
import { useTranslation } from "@/lib/i18n";
import { HStack, LStack, styled } from "@/styled-system/jsx";
import { UseDisclosureProps } from "@/utils/useDisclosure";

import { CategoryTreePanel } from "../CategoryTreeSelect/CategoryTreePanel";

type PickerProps = {
  tree: CategoryTree[];
  value?: string;
  isSelectable: (node: CategoryTree) => boolean;
  onConfirm: (categoryID: string) => void;
};

type Props = PickerProps &
  UseDisclosureProps & {
    title: string;
    ready?: boolean;
    error?: unknown;
  };

function stopPropagation(event: SyntheticEvent) {
  event.stopPropagation();
}

export function CategoryPickerModal({
  title,
  ready = true,
  error,
  tree,
  value,
  isSelectable,
  onConfirm,
  ...disclosure
}: Props) {
  function handleConfirm(categoryID: string) {
    disclosure.onClose?.();
    onConfirm(categoryID);
  }

  return (
    <ModalDrawer
      isOpen={disclosure.isOpen}
      onClose={disclosure.onClose}
      onOpenChange={disclosure.onOpenChange}
      title={title}
    >
      {ready ? (
        <CategoryPicker
          tree={tree}
          value={value}
          isSelectable={isSelectable}
          onConfirm={handleConfirm}
          onCancel={disclosure.onClose}
        />
      ) : (
        <Unready error={error} />
      )}
    </ModalDrawer>
  );
}

function CategoryPicker({
  tree,
  value,
  isSelectable,
  onConfirm,
  onCancel,
}: PickerProps & { onCancel?: () => void }) {
  const t = useTranslation();
  const [selected, setSelected] = useState(value);

  if (tree.length === 0) {
    return (
      <styled.p color="fg.muted" fontSize="sm">
        {t.thread.noCategoriesToMoveTo}
      </styled.p>
    );
  }

  return (
    <LStack
      gap="2"
      onKeyDown={stopPropagation}
      onPointerDown={stopPropagation}
    >
      <CategoryTreePanel
        tree={tree}
        value={selected}
        isSelectable={isSelectable}
        onSelect={setSelected}
        expandOnSelect
      />

      <HStack
        w="full"
        justify="end"
        gap="2"
        pt="2"
        position="sticky"
        bottom="0"
        bgColor="bg.default"
      >
        <Button type="button" variant="ghost" size="sm" onClick={onCancel}>
          {t.common.cancel}
        </Button>
        <Button
          type="button"
          size="sm"
          disabled={!selected || selected === value}
          onClick={() => selected && onConfirm(selected)}
        >
          {t.thread.move}
        </Button>
      </HStack>
    </LStack>
  );
}
