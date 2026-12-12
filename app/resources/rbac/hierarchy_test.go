package rbac

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParentGrantsChildren(t *testing.T) {
	a := assert.New(t)

	list := NewList(PermissionManageSettings)

	a.True(list.HasAll(
		PermissionManageAnnouncements,
		PermissionManageDrive,
		PermissionManageMarketSettings,
		PermissionManageExamSettings,
	))
	a.NoError(list.Authorise(context.Background(), nil, PermissionManageDrive))
	a.False(list.HasAny(PermissionManageAccess, PermissionManageAccessMembers, PermissionViewAuditLog))
	a.Equal(PermissionList{PermissionManageSettings}, list.List())
}

func TestChildDoesNotGrantParent(t *testing.T) {
	a := assert.New(t)

	list := NewList(PermissionManageMarketSettings)

	a.True(list.HasAny(PermissionManageMarketSettings))
	a.False(list.HasAny(PermissionManageSettings, PermissionManageDrive, PermissionManageExamSettings))
	a.Error(list.Authorise(context.Background(), nil, PermissionManageSettings))
}

func TestAccessPassHierarchy(t *testing.T) {
	a := assert.New(t)

	a.True(NewList(PermissionManageAccess).HasAny(PermissionManageAccessMembers))
	a.False(NewList(PermissionManageAccessMembers).HasAny(PermissionManageAccess))
}

func TestHierarchyIsFlat(t *testing.T) {
	a := assert.New(t)

	for child, parent := range parents {
		_, parentHasParent := parents[parent]
		a.False(parentHasParent, "%s is both a parent and a child", parent)
		a.NotEqual(child, parent)

		p, ok := Parent(child)
		a.True(ok)
		a.Equal(parent, p)
		a.Contains(Children(parent), child)
	}
}

func TestRetiredPermissionsAreIgnored(t *testing.T) {
	a := assert.New(t)

	list, err := NewPermissions([]string{"CREATE_ACCESS_PASS", PermissionManageAccessMembers.String()})
	a.NoError(err)
	a.Equal(PermissionList{PermissionManageAccessMembers}, list.List())
}
