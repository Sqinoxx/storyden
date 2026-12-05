import { Controller, useWatch } from "react-hook-form";

import { Permission } from "@/api/openapi-schema";
import { DeleteWithConfirmationButton } from "@/components/site/DeleteConfirmationButton";
import { InfoTip } from "@/components/site/InfoTip";
import { ColourPickerField } from "@/components/ui/ColourPickerField";
import { FormControl } from "@/components/ui/FormControl";
import { FormErrorText } from "@/components/ui/FormErrorText";
import { FormLabel } from "@/components/ui/FormLabel";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { InfoIcon } from "@/components/ui/icons/Info";
import { Input } from "@/components/ui/input";
import { useTranslation } from "@/lib/i18n";
import { PermissionGroups } from "@/lib/permission/hierarchy";
import {
  isAdminRole,
  isDefaultRole,
  isGuestRole,
  isStoredDefaultRole,
  readPermissions,
} from "@/lib/role/defaults";
import { DefaultRoleMetadata } from "@/lib/role/metadata";
import { LStack, WStack, styled } from "@/styled-system/jsx";
import { lstack } from "@/styled-system/patterns";

import { PermissionGroupSelect } from "../PermissionGroupSelect";

import { Props, useRoleEditScreen } from "./useRoleEdit";

export function RoleEditScreen(props: Props) {
  const t = useTranslation();
  const {
    form,
    handlers: { handleSave, handleDelete, handleReset },
  } = useRoleEditScreen(props);

  const permissionGroups = isGuestRole(props.role)
    ? PermissionGroups.map((g) => ({
        ...g,
        permissions: g.permissions.filter((p) =>
          (readPermissions as Permission[]).includes(p),
        ),
      })).filter((g) => g.permissions.length > 0)
    : PermissionGroups;
  const canEditPermissions = !isAdminRole(props.role);

  const isStored = isStoredDefaultRole(props.role);
  const isDefault = isDefaultRole(props.role);
  const roleName = useWatch({
    control: form.control,
    name: "name",
  });
  const roleColour = useWatch({
    control: form.control,
    name: "colour",
  });
  const roleBold = useWatch({
    control: form.control,
    name: "meta.bold",
  });
  const roleItalic = useWatch({
    control: form.control,
    name: "meta.italic",
  });
  const roleColoured = useWatch({
    control: form.control,
    name: "meta.coloured",
  });
  const roleMeta = {
    bold: roleBold ?? DefaultRoleMetadata.bold,
    italic: roleItalic ?? DefaultRoleMetadata.italic,
    coloured: roleColoured ?? DefaultRoleMetadata.coloured,
  };

  return (
    <styled.form
      className={lstack()}
      h="full"
      justifyContent="space-between"
      onSubmit={handleSave}
    >
      <LStack px="0.5" maxH="full" pb="1" overflowY="scroll">
        <FormControl>
          <FormLabel>{t.roles.name}</FormLabel>
          <Input {...form.register("name")} />
          <FormErrorText>{form.formState.errors.name?.message}</FormErrorText>
        </FormControl>

        <FormControl>
          <FormLabel>{t.roles.colour}</FormLabel>
          <ColourPickerField control={form.control} name="colour" />
          <FormErrorText>{form.formState.errors.colour?.message}</FormErrorText>
        </FormControl>

        <FormControl>
          <FormLabel>{t.roles.nameDecorations}</FormLabel>

          <LStack gap="1">
            <Controller
              control={form.control}
              name="meta.bold"
              render={({ field }) => (
                <Checkbox
                  size="sm"
                  checked={!!field.value}
                  onCheckedChange={({ checked }) => {
                    field.onChange(checked === true);
                  }}
                >
                  {t.roles.bold}
                </Checkbox>
              )}
            />

            <Controller
              control={form.control}
              name="meta.italic"
              render={({ field }) => (
                <Checkbox
                  size="sm"
                  checked={!!field.value}
                  onCheckedChange={({ checked }) => {
                    field.onChange(checked === true);
                  }}
                >
                  {t.roles.italic}
                </Checkbox>
              )}
            />

            <Controller
              control={form.control}
              name="meta.coloured"
              render={({ field }) => (
                <Checkbox
                  size="sm"
                  checked={!!field.value}
                  onCheckedChange={({ checked }) => {
                    field.onChange(checked === true);
                  }}
                >
                  {t.roles.coloured}{" "}
                  <InfoTip title={t.roles.colourTipTitle}>
                    {t.roles.colourTipBody}
                  </InfoTip>
                </Checkbox>
              )}
            />
          </LStack>
        </FormControl>

        <FormControl>
          <FormLabel>{t.roles.preview}</FormLabel>
          <LStack gap="1.5">
            <RoleNamePreview
              mode="light"
              roleName={roleName}
              roleColour={roleColour}
              roleMeta={roleMeta}
            />

            <RoleNamePreview
              mode="dark"
              roleName={roleName}
              roleColour={roleColour}
              roleMeta={roleMeta}
            />
          </LStack>
        </FormControl>

        <FormControl>
          <FormLabel>{t.roles.permissions}</FormLabel>
          {canEditPermissions ? (
            <>
              <styled.p color="fg.muted" fontSize="sm">
                {t.roles.permissionsHelp}
              </styled.p>
              <PermissionGroupSelect
                control={form.control}
                groups={permissionGroups}
              />
            </>
          ) : (
            <styled.p color="fg.muted" fontSize="sm">
              <InfoIcon display="inline" w="4" />
              &nbsp;{t.roles.adminPermissionsLocked}
            </styled.p>
          )}
          <FormErrorText>
            {form.formState.errors.permissions?.message}
          </FormErrorText>
        </FormControl>
      </LStack>

      <WStack>
        {isDefault ? (
          <>
            {isStored ? (
              <DeleteWithConfirmationButton
                type="button"
                flexGrow="1"
                onDelete={handleReset}
              >
                {t.roles.reset}
              </DeleteWithConfirmationButton>
            ) : null}
          </>
        ) : (
          <DeleteWithConfirmationButton
            type="button"
            flexGrow="1"
            onDelete={handleDelete}
          />
        )}
        <Button
          flexGrow="1"
          variant="outline"
          disabled={!form.formState.isDirty}
        >
          {t.roles.save}
        </Button>
      </WStack>
    </styled.form>
  );
}

type RoleNamePreviewProps = {
  mode: "light" | "dark";
  roleName: string;
  roleColour?: string;
  roleMeta: {
    bold: boolean;
    italic: boolean;
    coloured: boolean;
  };
};

function RoleNamePreview({
  mode,
  roleName,
  roleColour,
  roleMeta,
}: RoleNamePreviewProps) {
  const t = useTranslation();
  const isDark = mode === "dark";
  const backgroundColor = isDark ? "slate.dark.2" : "neutral.light.2";
  const borderColor = isDark ? "neutral.dark.6" : "neutral.light.5";
  const labelColour = isDark ? "neutral.dark.11" : "neutral.light.11";
  const handleColour = isDark ? "neutral.dark.10" : "neutral.light.10";
  const defaultNameColour = isDark ? "neutral.dark.12" : "neutral.light.12";

  return (
    <WStack
      p="2"
      borderWidth="thin"
      borderStyle="solid"
      borderColor={borderColor}
      backgroundColor={backgroundColor}
      borderRadius="md"
    >
      <styled.p fontSize="xs" color={labelColour} textTransform="uppercase">
        {isDark ? t.roles.previewDark : t.roles.previewLight}
      </styled.p>

      <styled.p lineHeight="tight" fontSize="md">
        <styled.span
          color={
            !roleColour || !roleMeta.coloured ? defaultNameColour : undefined
          }
          style={
            roleColour && roleMeta.coloured ? { color: roleColour } : undefined
          }
          fontWeight={roleMeta.bold ? "bold" : "medium"}
          fontStyle={roleMeta.italic ? "italic" : "normal"}
        >
          {roleName}
        </styled.span>{" "}
        <styled.span
          color={handleColour}
          fontWeight={roleMeta.bold ? "semibold" : "medium"}
        >
          {t.roles.previewHandle}
        </styled.span>
      </styled.p>
    </WStack>
  );
}
