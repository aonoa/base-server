package biz

import (
	"context"
	"testing"

	adminv1 "base-server/api/gen/go/admin/service/v1"
)

type dataScopeRepo struct {
	UserRepo
	scope *adminv1.UserDataScopeReply
}

func (r *dataScopeRepo) GetUserDataScope(context.Context) (*adminv1.UserDataScopeReply, error) {
	return r.scope, nil
}

func TestEnsureDepartmentInDataScope(t *testing.T) {
	uc := NewUserUsecase(&dataScopeRepo{scope: &adminv1.UserDataScopeReply{
		DeptIds: []int64{10, 11},
	}})
	if err := uc.ensureDepartmentInDataScope(context.Background(), "11"); err != nil {
		t.Fatalf("in-scope department rejected: %v", err)
	}
	for _, deptID := range []string{"", "12"} {
		if err := uc.ensureDepartmentInDataScope(context.Background(), deptID); err == nil {
			t.Errorf("out-of-scope department %q was allowed", deptID)
		}
	}
}

func TestEnsureUserInDataScope(t *testing.T) {
	uc := NewUserUsecase(&dataScopeRepo{scope: &adminv1.UserDataScopeReply{
		UserIds: []string{"self", "department-user"},
	}})
	if err := uc.ensureUserInDataScope(context.Background(), "department-user"); err != nil {
		t.Fatalf("in-scope user rejected: %v", err)
	}
	if err := uc.ensureUserInDataScope(context.Background(), "outside-user"); err == nil {
		t.Fatal("out-of-scope user was allowed")
	}
}
