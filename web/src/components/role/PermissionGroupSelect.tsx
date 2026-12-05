import { Control, Controller } from "react-hook-form";

import { Permission } from "@/api/openapi-schema";
import * as Checkbox from "@/components/ui/checkbox";
import { CheckIcon } from "@/components/ui/icons/Check";
import { useTranslation } from "@/lib/i18n";
import { PermissionGroup, PermissionParent } from "@/lib/permission/hierarchy";
import { getPermissionDetail } from "@/lib/permission/permission";
import { Box, CardBox, LStack, styled } from "@/styled-system/jsx";
import { hstack } from "@/styled-system/patterns";

import { Form } from "./RoleEdit/useRoleEdit";

type Props = {
  control: Control<Form>;
  groups: PermissionGroup[];
};

export function PermissionGroupSelect({ control, groups }: Props) {
  const t = useTranslation();

  return (
    <Controller
      control={control}
      name="permissions"
      render={({ field }) => {
        const value: Permission[] = field.value ?? [];
        const selected = new Set(value);

        function toggle(permission: Permission, checked: boolean) {
          const rest = value.filter((p) => p !== permission);
          field.onChange(checked ? [...rest, permission] : rest);
        }

        return (
          <LStack gap="4" w="full">
            {groups.map((group) => (
              <LStack
                key={group.key}
                gap="2"
                w="full"
                data-testid={`permission-group-${group.key}`}
              >
                <styled.h3
                  fontSize="sm"
                  fontWeight="semibold"
                  color="fg.muted"
                  textTransform="uppercase"
                  letterSpacing="wide"
                >
                  {t.permissions.groups[group.key]}
                </styled.h3>

                {group.permissions.map((permission) => {
                  const detail = getPermissionDetail(t, permission);
                  const parent = PermissionParent[permission];
                  const isChild =
                    parent !== undefined && group.permissions.includes(parent);
                  const inherited =
                    parent !== undefined && selected.has(parent);
                  const checked = selected.has(permission) || inherited;
                  const parentName = parent
                    ? getPermissionDetail(t, parent).name
                    : "";

                  return (
                    <CardBox
                      key={permission}
                      w="full"
                      ml={isChild ? "6" : "0"}
                      opacity={inherited ? "7" : "full"}
                      _hover={inherited ? {} : { background: "bg.emphasized" }}
                    >
                      <Checkbox.Root
                        className={hstack({ alignItems: "start", gap: "2" })}
                        value={permission}
                        checked={checked}
                        disabled={inherited}
                        cursor={inherited ? "not-allowed" : "pointer"}
                        onCheckedChange={({ checked }) =>
                          toggle(permission, checked === true)
                        }
                        data-testid={`permission-${permission}`}
                      >
                        <Box p="0.5">
                          <Checkbox.Control>
                            <Checkbox.Indicator>
                              <CheckIcon />
                            </Checkbox.Indicator>
                          </Checkbox.Control>
                        </Box>

                        <Box>
                          <Checkbox.Label>{detail.name}</Checkbox.Label>
                          <styled.p fontSize="sm" color="fg.muted">
                            {detail.description}
                          </styled.p>
                          {inherited && (
                            <styled.p fontSize="xs" color="fg.subtle">
                              {t.roles.includedIn.replace("{name}", parentName)}
                            </styled.p>
                          )}
                        </Box>

                        <Checkbox.HiddenInput />
                      </Checkbox.Root>
                    </CardBox>
                  );
                })}
              </LStack>
            ))}
          </LStack>
        );
      }}
    />
  );
}
