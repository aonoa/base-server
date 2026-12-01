package biz

import (
	"context"
	"io"
	"testing"

	v1 "base-server/api/gen/go/auth/service/v1"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/casbin/casbin/v2/persist"
	"github.com/casbin/casbin/v2/util"
	"github.com/go-kratos/kratos/v2/log"
)

type noopAdapter struct{}

func (noopAdapter) LoadPolicy(model model.Model) error { return nil }
func (noopAdapter) SavePolicy(model model.Model) error { return nil }
func (noopAdapter) AddPolicy(sec string, ptype string, rule []string) error {
	return nil
}
func (noopAdapter) AddPolicies(sec string, ptype string, rules [][]string) error {
	return nil
}
func (noopAdapter) RemovePolicy(sec string, ptype string, rule []string) error {
	return nil
}
func (noopAdapter) RemovePolicies(sec string, ptype string, rules [][]string) error {
	return nil
}
func (noopAdapter) RemoveFilteredPolicy(sec string, ptype string, fieldIndex int, fieldValues ...string) error {
	return nil
}

var _ persist.Adapter = noopAdapter{}
var _ persist.BatchAdapter = noopAdapter{}

func newTestAuthUsecase(t *testing.T) *AuthUsecase {
	t.Helper()
	m, err := model.NewModelFromString(textModel)
	if err != nil {
		t.Fatalf("new model: %v", err)
	}
	e, err := casbin.NewSyncedEnforcer(m)
	if err != nil {
		t.Fatalf("new enforcer: %v", err)
	}
	e.AddNamedMatchingFunc("g2", "KeyMatch6", KeyMatch6)
	e.AddNamedDomainMatchingFunc("g", "KeyMatch", util.KeyMatch)
	e.SetAdapter(noopAdapter{})
	return newAuthUsecaseForTest(e)
}

func newAuthUsecaseForTest(e *casbin.SyncedEnforcer) *AuthUsecase {
	uc := &AuthUsecase{log: log.NewHelper(log.NewStdLogger(io.Discard))}
	uc.e.Store(e)
	return uc
}

func TestRegisterPermissionSnapshotRebuildsFullProjection(t *testing.T) {
	uc := newTestAuthUsecase(t)

	err := uc.RegisterPermissionSnapshot(context.Background(), &v1.RegisterPermissionSnapshotRequest{
		Revision: 1,
		Roles: []*v1.PolicyRole{
			{
				Value:          "manager",
				Status:         true,
				OrganizationId: "tenant-a",
				Resources: []*v1.PolicyRoleResource{
					{Type: "api", Value: "orders", Method: "GET"},
				},
			},
		},
		Apis: []*v1.PolicyApi{
			{Path: "/crm-api/v1/orders", Method: "GET", ResourcesGroup: "orders"},
		},
		Bindings: []*v1.PolicyUserRoleBinding{
			{UserId: "u1", RoleValue: "manager", OrganizationId: "tenant-a"},
		},
	})
	if err != nil {
		t.Fatalf("register crm snapshot: %v", err)
	}

	err = uc.RegisterPermissionSnapshot(context.Background(), &v1.RegisterPermissionSnapshotRequest{
		Revision: 1,
		Roles: []*v1.PolicyRole{
			{
				Value:          "operator",
				Status:         true,
				OrganizationId: "warehouse-a",
				Resources: []*v1.PolicyRoleResource{
					{Type: "api", Value: "shipments", Method: "GET"},
				},
			},
		},
		Apis: []*v1.PolicyApi{
			{Path: "/oms-api/v1/shipments", Method: "GET", ResourcesGroup: "shipments"},
		},
		Bindings: []*v1.PolicyUserRoleBinding{
			{UserId: "u2", RoleValue: "operator", OrganizationId: "warehouse-a"},
		},
	})
	if err != nil {
		t.Fatalf("register oms snapshot: %v", err)
	}

	res, err := uc.CheckAuthorization(context.Background(), &v1.CheckAuthorizationRequest{
		UserId:         "u1",
		Path:           "/crm-api/v1/orders",
		Method:         "GET",
		OrganizationId: "tenant-a",
	})
	if err != nil {
		t.Fatalf("crm check authorization: %v", err)
	}
	if res.Allowed {
		t.Fatalf("expected crm projection to be removed by full snapshot rebuild")
	}

	res, err = uc.CheckAuthorization(context.Background(), &v1.CheckAuthorizationRequest{
		UserId:         "u2",
		Path:           "/oms-api/v1/shipments",
		Method:         "GET",
		OrganizationId: "warehouse-a",
	})
	if err != nil {
		t.Fatalf("oms check authorization: %v", err)
	}
	if !res.Allowed {
		t.Fatalf("expected oms projection to be allowed")
	}
}

func TestRegisterPermissionSnapshotReplacesSingleSourceOnly(t *testing.T) {
	uc := newTestAuthUsecase(t)

	err := uc.RegisterPermissionSnapshot(context.Background(), &v1.RegisterPermissionSnapshotRequest{
		Revision: 1,
		Roles: []*v1.PolicyRole{
			{
				Value:          "manager",
				Status:         true,
				OrganizationId: "tenant-a",
				Resources: []*v1.PolicyRoleResource{
					{Type: "api", Value: "orders", Method: "GET"},
				},
			},
		},
		Apis: []*v1.PolicyApi{
			{Path: "/crm-api/v1/orders", Method: "GET", ResourcesGroup: "orders"},
		},
		Bindings: []*v1.PolicyUserRoleBinding{
			{UserId: "u1", RoleValue: "manager", OrganizationId: "tenant-a"},
		},
	})
	if err != nil {
		t.Fatalf("register initial crm snapshot: %v", err)
	}

	err = uc.RegisterPermissionSnapshot(context.Background(), &v1.RegisterPermissionSnapshotRequest{
		Revision: 2,
		Roles: []*v1.PolicyRole{
			{
				Value:          "auditor",
				Status:         true,
				OrganizationId: "tenant-a",
				Resources: []*v1.PolicyRoleResource{
					{Type: "api", Value: "reports", Method: "GET"},
				},
			},
		},
		Apis: []*v1.PolicyApi{
			{Path: "/crm-api/v1/reports", Method: "GET", ResourcesGroup: "reports"},
		},
		Bindings: []*v1.PolicyUserRoleBinding{
			{UserId: "u1", RoleValue: "auditor", OrganizationId: "tenant-a"},
		},
	})
	if err != nil {
		t.Fatalf("register replacement crm snapshot: %v", err)
	}

	oldRes, err := uc.CheckAuthorization(context.Background(), &v1.CheckAuthorizationRequest{
		UserId:         "u1",
		Path:           "/crm-api/v1/orders",
		Method:         "GET",
		OrganizationId: "tenant-a",
	})
	if err != nil {
		t.Fatalf("old crm check authorization: %v", err)
	}
	if oldRes.Allowed {
		t.Fatalf("expected old crm source projection to be replaced")
	}

	newRes, err := uc.CheckAuthorization(context.Background(), &v1.CheckAuthorizationRequest{
		UserId:         "u1",
		Path:           "/crm-api/v1/reports",
		Method:         "GET",
		OrganizationId: "tenant-a",
	})
	if err != nil {
		t.Fatalf("new crm check authorization: %v", err)
	}
	if !newRes.Allowed {
		t.Fatalf("expected replacement crm projection to be allowed")
	}
}
