import { Identifier, Permission, Role } from "@/api/openapi-schema";

const DefaultRoleGuestID = "0000000000000000000g";
const DefaultRoleMemberID = "000000000000000000m0";
const DefaultRoleAdminID = "00000000000000000a00";

export function isDefaultRole(role: { id: Identifier }) {
  switch (role.id) {
    case DefaultRoleGuestID:
    case DefaultRoleMemberID:
    case DefaultRoleAdminID:
      return true;

    default:
      return false;
  }
}

export function isGuestRole(role: { id: Identifier }) {
  return role.id === DefaultRoleGuestID;
}

export function isMemberRole(role: { id: Identifier }) {
  return role.id === DefaultRoleMemberID;
}

export function isAdminRole(role: { id: Identifier }) {
  return role.id === DefaultRoleAdminID;
}

// Tells you if a default role has been edited with custom permissions.
export function isStoredDefaultRole(role: Role) {
  if (!isDefaultRole(role)) {
    return false;
  }

  // NOTE: Massive hack because we don't expose when a default role is edited.
  return role.createdAt !== "0001-01-01T00:00:00Z";
}

export function isEditableDefaultRole(role: Role) {
  switch (role.id) {
    case DefaultRoleMemberID:
    case DefaultRoleGuestID:
    case DefaultRoleAdminID:
      return true;

    default:
      return false;
  }
}

export const readPermissions = [
  Permission.READ_PUBLISHED_THREADS,
  Permission.READ_PUBLISHED_LIBRARY,
  Permission.LIST_PROFILES,
  Permission.READ_PROFILE,
  Permission.LIST_COLLECTIONS,
  Permission.READ_COLLECTION,
];
