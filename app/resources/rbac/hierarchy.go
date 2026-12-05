package rbac

// Mirrored in web/src/lib/permission/hierarchy.ts.
var parents = map[Permission]Permission{
	PermissionManageAnnouncements:  PermissionManageSettings,
	PermissionManageDrive:          PermissionManageSettings,
	PermissionManageMarketSettings: PermissionManageSettings,
	PermissionManageExamSettings:   PermissionManageSettings,
	PermissionCreateAccessPass:     PermissionManageAccess,
}

var children = func() map[Permission][]Permission {
	c := map[Permission][]Permission{}
	for child, parent := range parents {
		c[parent] = append(c[parent], child)
	}
	return c
}()

func Parent(p Permission) (Permission, bool) {
	parent, ok := parents[p]
	return parent, ok
}

func Children(p Permission) []Permission {
	return children[p]
}
