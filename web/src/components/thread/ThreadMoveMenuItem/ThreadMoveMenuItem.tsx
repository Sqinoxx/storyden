"use client";

import { ThreadReference } from "@/api/openapi-schema";
import { CategoryPickerModal } from "@/components/category/CategoryPickerModal/CategoryPickerModal";
import { useCategoryTreeSelect } from "@/components/category/CategoryTreeSelect/useCategoryTreeSelect";
import { CategoryIcon } from "@/components/ui/icons/Category";
import * as Menu from "@/components/ui/menu";
import { useTranslation } from "@/lib/i18n";
import { useMoveThread } from "@/lib/thread/useMoveThread";
import { HStack } from "@/styled-system/jsx";
import { useDisclosure } from "@/utils/useDisclosure";

type Props = {
  thread: ThreadReference;
};

export function ThreadMoveMenuItem({ thread }: Props) {
  const t = useTranslation();
  const disclosure = useDisclosure();
  const moveThread = useMoveThread(thread);
  const { ready, error, tree, isSelectable } = useCategoryTreeSelect({});

  return (
    <>
      <Menu.Item value="move" onClick={disclosure.onOpen}>
        <HStack gap="1">
          <CategoryIcon /> {t.thread.move}
        </HStack>
      </Menu.Item>

      <CategoryPickerModal
        {...disclosure}
        title={t.thread.moveThread}
        ready={ready}
        error={error}
        tree={tree}
        value={thread.category?.id}
        isSelectable={isSelectable}
        onConfirm={moveThread}
      />
    </>
  );
}
