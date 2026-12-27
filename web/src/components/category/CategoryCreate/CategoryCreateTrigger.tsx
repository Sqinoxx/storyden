import { useDisclosure } from "@/utils/useDisclosure";

import { Permission } from "@/api/openapi-schema";
import { useSession } from "@/auth";
import { ButtonProps } from "@/components/ui/button";
import { IconButton } from "@/components/ui/icon-button";
import { CreateIcon } from "@/components/ui/icons/Create";
import { hasPermission } from "@/utils/permissions";
import { useTranslation } from "@/lib/i18n";

import { CategoryCreateModal } from "./CategoryCreateModal";

type Props = ButtonProps & {
  parentSlug?: string;
  hideLabel?: boolean;
};

export const CreateCategoryLabel = "Create";
export const CreateCategoryIcon = <CreateIcon />;

export function CategoryCreateTrigger({
  parentSlug,
  hideLabel,
  ...props
}: Props) {
  const session = useSession();
  const useDisclosureProps = useDisclosure();
  const t = useTranslation();

  if (!hasPermission(session, Permission.MANAGE_CATEGORIES)) {
    return null;
  }

  return (
    <>
      <IconButton
        type="button"
        size="xs"
        variant="ghost"
        px={hideLabel ? "0" : "1"}
        onClick={useDisclosureProps.onOpen}
        {...props}
      >
        {CreateCategoryIcon}
        {!hideLabel && (
          <>
            <span>{t.actions.create}</span>
          </>
        )}
      </IconButton>

      <CategoryCreateModal {...useDisclosureProps} defaultParent={parentSlug} />
    </>
  );
}
