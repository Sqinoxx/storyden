import { Permission } from "@/api/openapi-schema";

// Mirrored in app/resources/rbac/hierarchy.go.
export const PermissionParent: Partial<Record<Permission, Permission>> = {
  [Permission.MANAGE_ANNOUNCEMENTS]: Permission.MANAGE_SETTINGS,
  [Permission.MANAGE_DRIVE]: Permission.MANAGE_SETTINGS,
  [Permission.MANAGE_MARKET_SETTINGS]: Permission.MANAGE_SETTINGS,
  [Permission.MANAGE_EXAM_SETTINGS]: Permission.MANAGE_SETTINGS,
  [Permission.MANAGE_ACCESS_MEMBERS]: Permission.MANAGE_ACCESS,
};

export function permissionChildren(permission: Permission): Permission[] {
  return (Object.keys(PermissionParent) as Permission[]).filter(
    (child) => PermissionParent[child] === permission,
  );
}

export function expandPermissions(
  permissions: Iterable<Permission>,
): Set<Permission> {
  const expanded = new Set<Permission>();
  for (const p of permissions) {
    expanded.add(p);
    for (const child of permissionChildren(p)) {
      expanded.add(child);
    }
  }
  return expanded;
}

export type PermissionGroupKey =
  | "posts"
  | "organisation"
  | "library"
  | "members"
  | "collections"
  | "community"
  | "access"
  | "moderation"
  | "administration"
  | "integrations"
  | "full";

export type PermissionGroup = {
  key: PermissionGroupKey;
  permissions: Permission[];
};

export const PermissionGroups: PermissionGroup[] = [
  {
    key: "posts",
    permissions: [
      Permission.READ_PUBLISHED_THREADS,
      Permission.CREATE_POST,
      Permission.CREATE_REACTION,
      Permission.POST_IN_ANY_CATEGORY,
      Permission.PIN_POSTS,
      Permission.MANAGE_POSTS,
    ],
  },
  {
    key: "organisation",
    permissions: [
      Permission.CREATE_TAGS,
      Permission.MANAGE_TAGS,
      Permission.MANAGE_CATEGORIES,
    ],
  },
  {
    key: "library",
    permissions: [
      Permission.READ_PUBLISHED_LIBRARY,
      Permission.SUBMIT_LIBRARY_NODE,
      Permission.SUBMIT_LIBRARY_NODE_CHANGES,
      Permission.MANAGE_LIBRARY,
    ],
  },
  {
    key: "members",
    permissions: [
      Permission.LIST_PROFILES,
      Permission.READ_PROFILE,
      Permission.UPLOAD_ASSET,
      Permission.CREATE_INVITATION,
    ],
  },
  {
    key: "collections",
    permissions: [
      Permission.LIST_COLLECTIONS,
      Permission.READ_COLLECTION,
      Permission.CREATE_COLLECTION,
      Permission.COLLECTION_SUBMIT,
      Permission.MANAGE_COLLECTIONS,
    ],
  },
  {
    key: "community",
    permissions: [
      Permission.MANAGE_LISTINGS,
      Permission.MANAGE_EXAM_PROTOCOLS,
      Permission.MANAGE_EVENTS,
    ],
  },
  {
    key: "access",
    permissions: [Permission.MANAGE_ACCESS, Permission.MANAGE_ACCESS_MEMBERS],
  },
  {
    key: "moderation",
    permissions: [
      Permission.MANAGE_REPORTS,
      Permission.MANAGE_WARNINGS,
      Permission.MANAGE_SUSPENSIONS,
      Permission.VIEW_MODERATION_NOTES,
      Permission.MANAGE_MODERATION_NOTES,
      Permission.VIEW_ACCOUNTS,
      Permission.MANAGE_ACCOUNTS,
      Permission.MANAGE_ROLES,
    ],
  },
  {
    key: "administration",
    permissions: [
      Permission.MANAGE_SETTINGS,
      Permission.MANAGE_ANNOUNCEMENTS,
      Permission.MANAGE_DRIVE,
      Permission.MANAGE_MARKET_SETTINGS,
      Permission.MANAGE_EXAM_SETTINGS,
      Permission.VIEW_STATISTICS,
      Permission.VIEW_AUDIT_LOG,
      Permission.MANAGE_FEEDBACK,
    ],
  },
  {
    key: "integrations",
    permissions: [
      Permission.USE_ROBOTS,
      Permission.MANAGE_ROBOTS,
      Permission.USE_PERSONAL_ACCESS_KEYS,
      Permission.USE_OAUTH_CLIENTS,
    ],
  },
  {
    key: "full",
    permissions: [Permission.ADMINISTRATOR],
  },
];

export const AdminAreaPermissions: Permission[] = [
  Permission.MANAGE_SETTINGS,
  Permission.MANAGE_ANNOUNCEMENTS,
  Permission.MANAGE_DRIVE,
  Permission.MANAGE_MARKET_SETTINGS,
  Permission.MANAGE_EXAM_SETTINGS,
  Permission.VIEW_STATISTICS,
  Permission.VIEW_AUDIT_LOG,
  Permission.MANAGE_FEEDBACK,
];
