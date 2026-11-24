package biz

import (
	"context"
	"io"
	"testing"

	"base-server/pkg/data/ent"
	"base-server/pkg/tools"

	"github.com/go-kratos/kratos/v2/log"
)

type walkRouteSyncRepo struct {
	AdminRepo
	keys       map[string]struct{}
	registries []*ent.ServiceRegistry
}

func (r *walkRouteSyncRepo) ListAPIResourceKeys(context.Context) (map[string]struct{}, error) {
	return r.keys, nil
}

func (r *walkRouteSyncRepo) ListServiceRegistries(context.Context) ([]*ent.ServiceRegistry, error) {
	return r.registries, nil
}

func (r *walkRouteSyncRepo) ListAuthWalkRoutes(context.Context) ([]tools.WalkRouteItem, error) {
	return nil, nil
}

func (r *walkRouteSyncRepo) ListUserWalkRoutes(context.Context) ([]tools.WalkRouteItem, error) {
	return nil, nil
}

func (r *walkRouteSyncRepo) ListCommonWalkRoutes(context.Context) ([]tools.WalkRouteItem, error) {
	return nil, nil
}

func TestListUnregisteredWalkRoutesNormalizesAndFilters(t *testing.T) {
	repo := &walkRouteSyncRepo{
		keys: map[string]struct{}{
			apiResourceKey("/admin-api/v1/apis/{id}", "put"): {},
		},
		registries: []*ent.ServiceRegistry{
			{ServiceCode: "admin", ServiceName: "平台管理服务", HTTPPrefix: "/admin-api", Status: true},
			{ServiceCode: "user", ServiceName: "用户中心服务", HTTPPrefix: "/user-api", Status: true},
		},
	}
	uc := NewAdminUsecase(repo, log.NewStdLogger(io.Discard))
	routes := []tools.WalkRouteItem{
		{URL: "/admin-api/v1/apis/:id", Method: "PUT"},
		{URL: "/admin-api/v1/apis/:id", Method: "DELETE"},
		{URL: "/debug/watcher", Method: "GET"},
		{URL: "/user-api/v1/users/:id/password", Method: "post"},
		{URL: "/user-api/v1/users/:id/password", Method: "POST"},
	}
	reply, err := uc.ListUnregisteredWalkRoutes(context.Background(), routes...)
	if err != nil {
		t.Fatalf("ListUnregisteredWalkRoutes() error = %v", err)
	}
	if reply.Total != 2 {
		t.Fatalf("Total = %d, want 2", reply.Total)
	}
	first := reply.Items[0]
	if first.Path != "/admin-api/v1/apis/{id}" || first.Method != "DELETE" {
		t.Fatalf("first item = %s %s, want DELETE /admin-api/v1/apis/{id}", first.Method, first.Path)
	}
	if first.Module != "admin" || first.ModuleDescription != "平台管理服务" {
		t.Fatalf("first module = %s %s", first.Module, first.ModuleDescription)
	}
	if first.ResourcesGroup != "" {
		t.Fatalf("ResourcesGroup = %q, want empty", first.ResourcesGroup)
	}
	second := reply.Items[1]
	if second.Path != "/user-api/v1/users/{id}/password" || second.Method != "POST" {
		t.Fatalf("second item = %s %s", second.Method, second.Path)
	}
	if second.Module != "user" || second.ModuleDescription != "用户中心服务" {
		t.Fatalf("second module = %s %s", second.Module, second.ModuleDescription)
	}
}
