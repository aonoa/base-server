package biz

import (
	"context"
	"fmt"
	"sync"
	"testing"

	v1 "base-server/api/gen/go/auth/service/v1"

	"github.com/casbin/casbin/v2/model"
)

func TestConcurrentAuthorizationWithSnapshotRebuild(t *testing.T) {
	uc := newTestAuthUsecase(t)
	apply := func(path, group string) {
		t.Helper()
		if err := uc.RegisterPermissionSnapshot(context.Background(), &v1.RegisterPermissionSnapshotRequest{
			Roles: []*v1.PolicyRole{{
				Value:          "manager",
				Status:         true,
				OrganizationId: "tenant-a",
				Resources:      []*v1.PolicyRoleResource{{Type: "api", Value: group, Method: "GET"}},
			}},
			Apis:     []*v1.PolicyApi{{Path: path, Method: "GET", ResourcesGroup: group}},
			Bindings: []*v1.PolicyUserRoleBinding{{UserId: "u1", RoleValue: "manager", OrganizationId: "tenant-a"}},
		}); err != nil {
			t.Fatalf("register snapshot: %v", err)
		}
	}
	apply("/crm-api/v1/orders", "orders")

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				res, err := uc.CheckAuthorization(context.Background(), &v1.CheckAuthorizationRequest{
					UserId:         "u1",
					Path:           "/crm-api/v1/orders",
					Method:         "GET",
					OrganizationId: "tenant-a",
				})
				if err != nil {
					t.Errorf("check authorization: %v", err)
					return
				}
				if !res.Allowed {
					t.Errorf("authorization lost during snapshot rebuild")
					return
				}
			}
		}()
	}
	for i := 0; i < 200; i++ {
		apply("/crm-api/v1/orders", "orders")
	}
	close(stop)
	wg.Wait()
}

func TestRegisterPermissionSnapshotIsAtomicOnFailure(t *testing.T) {
	uc := newTestAuthUsecase(t)
	if err := uc.RegisterPermissionSnapshot(context.Background(), &v1.RegisterPermissionSnapshotRequest{
		Roles: []*v1.PolicyRole{{
			Value:          "manager",
			Status:         true,
			OrganizationId: "tenant-a",
			Resources:      []*v1.PolicyRoleResource{{Type: "api", Value: "orders", Method: "GET"}},
		}},
		Apis:     []*v1.PolicyApi{{Path: "/crm-api/v1/orders", Method: "GET", ResourcesGroup: "orders"}},
		Bindings: []*v1.PolicyUserRoleBinding{{UserId: "u1", RoleValue: "manager", OrganizationId: "tenant-a"}},
	}); err != nil {
		t.Fatalf("register initial snapshot: %v", err)
	}

	before := uc.enforcer()
	uc.enforcer().SetAdapter(failingAdapter{})
	if err := uc.RegisterPermissionSnapshot(context.Background(), &v1.RegisterPermissionSnapshotRequest{
		Apis: []*v1.PolicyApi{{Path: "/oms-api/v1/shipments", Method: "GET", ResourcesGroup: "shipments"}},
	}); err == nil {
		t.Fatalf("expected failing adapter to reject snapshot")
	}
	if uc.enforcer() != before {
		t.Fatalf("failed snapshot must not replace the running enforcer")
	}
	assertAllowed(t, uc, "u1", "/crm-api/v1/orders", "tenant-a")
}

func TestSyncUserRolesKeepsExistingAndDropsStale(t *testing.T) {
	uc := newTestAuthUsecase(t)
	uc.SyncDomainUserRoles("u1", "tenant-a", []string{"clinical", "stale"})
	uc.SyncDomainUserRoles("u1", "tenant-a", []string{"clinical", "insurance"})

	enforceAllowed, err := uc.enforcer().Enforce(RoleToApiEnforceContext, "u1", "tenant-a", "/crm-api/v1/orders", "GET")
	if err != nil {
		t.Fatal(err)
	}
	if enforceAllowed {
		t.Fatalf("unexpected permission before policies exist")
	}
	rules, err := uc.enforcer().GetFilteredNamedGroupingPolicy(UserToRole, 0, "u1")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, rule := range rules {
		got[rule[1]] = true
	}
	if len(rules) != 2 || !got["clinical"] || !got["insurance"] {
		t.Fatalf("unexpected roles: %v", rules)
	}
}

func TestAddPoliciesIsIdempotent(t *testing.T) {
	uc := newTestAuthUsecase(t)
	rules := [][]string{
		{"admin", DefaultOrganizationID, "api:default", "GET"},
		{"admin", DefaultOrganizationID, "api:default", "GET"},
	}
	uc.AddPolicies("api", rules)
	uc.AddPolicies("api", rules)

	got, err := uc.enforcer().GetNamedPolicy(PolicyUserToApi)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("expected one deduplicated policy, got %v", got)
	}
}

func assertAllowed(t *testing.T, uc *AuthUsecase, user, path, org string) {
	t.Helper()
	res, err := uc.CheckAuthorization(context.Background(), &v1.CheckAuthorizationRequest{
		UserId:         user,
		Path:           path,
		Method:         "GET",
		OrganizationId: org,
	})
	if err != nil {
		t.Fatalf("check authorization: %v", err)
	}
	if !res.Allowed {
		t.Fatalf("expected %s to access %s", user, path)
	}
}

type failingAdapter struct{ noopAdapter }

func (failingAdapter) SavePolicy(model.Model) error { return fmt.Errorf("save failed") }
