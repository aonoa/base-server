package biz

import (
	"context"
	"io"
	"reflect"
	"testing"

	"base-server/pkg/data/ent"

	"github.com/go-kratos/kratos/v2/log"
)

type dataScopeTestRepo struct {
	AdminRepo
	roles       []*ent.Role
	departments []*ent.Dept
	bindings    []*ent.UserDeptMembership
	actorDept   *ent.UserDeptMembership
}

func (r *dataScopeTestRepo) GetDefaultOrganizationID(context.Context) (string, error) {
	return "default-org", nil
}

func (r *dataScopeTestRepo) GetCurrentOrganizationID(context.Context, string) (string, error) {
	return "org-a", nil
}

func (r *dataScopeTestRepo) ListUserOrganizationRoles(context.Context, string, string) ([]*ent.Role, error) {
	return r.roles, nil
}

func (r *dataScopeTestRepo) GetUserDeptBinding(context.Context, string, string) (*ent.UserDeptMembership, error) {
	return r.actorDept, nil
}

func (r *dataScopeTestRepo) GetDeptList(context.Context, string) ([]*ent.Dept, error) {
	return r.departments, nil
}

func (r *dataScopeTestRepo) ListUserDeptBindings(context.Context, string) ([]*ent.UserDeptMembership, error) {
	return r.bindings, nil
}

func TestResolveDataScopeCombinesSelfAndDepartmentScopes(t *testing.T) {
	repo := &dataScopeTestRepo{
		roles: []*ent.Role{
			{Value: "member", DataScope: dataScopeSelf},
			{Value: "manager", DataScope: dataScopeSelfDeptChild},
			{Value: "custom", DataScope: dataScopeCustomDepts, DataScopeDeptIds: []int64{30}},
		},
		actorDept: &ent.UserDeptMembership{DeptID: 10},
		departments: []*ent.Dept{
			{ID: 10},
			{ID: 11, Pid: 10},
			{ID: 20},
			{ID: 30},
		},
		bindings: []*ent.UserDeptMembership{
			{UserID: "user-child", DeptID: 11},
			{UserID: "user-custom", DeptID: 30},
			{UserID: "user-outside", DeptID: 20},
		},
	}
	uc := NewAdminUsecase(repo, log.NewStdLogger(io.Discard))

	scope, err := uc.resolveDataScope(testUserContext("actor-a"), "org-a")
	if err != nil {
		t.Fatal(err)
	}
	if scope.all {
		t.Fatal("restricted roles unexpectedly resolved to all data")
	}
	if !scope.allowsDept(10) || !scope.allowsDept(11) || !scope.allowsDept(30) || scope.allowsDept(20) {
		t.Fatalf("unexpected department scope: %#v", scope.deptIDs)
	}

	reply, err := uc.ResolveUserDataScope(testUserContext("actor-a"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := reply.UserIds, []string{"actor-a", "user-child", "user-custom"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("visible users = %#v, want %#v", got, want)
	}
}

func TestResolveDataScopeFailsClosedForUnknownOrMissingRole(t *testing.T) {
	for _, roles := range [][]*ent.Role{nil, {{Value: "member", DataScope: "invalid"}}} {
		uc := NewAdminUsecase(&dataScopeTestRepo{roles: roles}, log.NewStdLogger(io.Discard))
		scope, err := uc.resolveDataScope(testUserContext("actor-a"), "org-a")
		if err != nil {
			t.Fatal(err)
		}
		if scope.all || len(scope.userIDs) != 0 || len(scope.deptIDs) != 0 {
			t.Fatalf("unknown or missing role scope was not empty: %#v", scope)
		}
	}
}

func TestMergeHiddenOrganizationMemberIDsPreservesExistingRows(t *testing.T) {
	got := mergeHiddenOrganizationMemberIDs([]string{"visible-user", "new-user"}, []string{"hidden-user"})
	want := []string{"hidden-user", "new-user", "visible-user"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("merged members = %#v, want %#v", got, want)
	}
}
