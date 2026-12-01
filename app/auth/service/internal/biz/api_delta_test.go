package biz

import (
	"context"
	"testing"

	v1 "base-server/api/gen/go/auth/service/v1"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/casbin/casbin/v2/util"
)

func TestApplyApiDeltaUpdatesGroupingPolicyOnPathChange(t *testing.T) {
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

	uc := newAuthUsecaseForTest(e)

	uc.AddApiToGroup("/auth-api/v1/resources", "data")
	if ok, err := uc.enforcer().HasNamedGroupingPolicy(ApiToGroup, "/auth-api/v1/resources", "data"); err != nil || !ok {
		t.Fatalf("expected old grouping policy to exist, ok=%v err=%v", ok, err)
	}

	err = uc.ApplyApiDelta(context.Background(), &v1.ApplyApiDeltaRequest{
		Revision: 1,
		Before: &v1.PolicyApi{
			Path:           "/auth-api/v1/resources",
			Method:         "GET",
			ResourcesGroup: "data",
		},
		After: &v1.PolicyApi{
			Path:           "/admin-api/v1/resources",
			Method:         "GET",
			ResourcesGroup: "data",
		},
	})
	if err != nil {
		t.Fatalf("apply api delta: %v", err)
	}

	if ok, err := uc.enforcer().HasNamedGroupingPolicy(ApiToGroup, "/auth-api/v1/resources", "data"); err != nil || ok {
		t.Fatalf("expected old grouping policy to be removed, ok=%v err=%v", ok, err)
	}
	if ok, err := uc.enforcer().HasNamedGroupingPolicy(ApiToGroup, "/admin-api/v1/resources", "data"); err != nil || !ok {
		t.Fatalf("expected new grouping policy to exist, ok=%v err=%v", ok, err)
	}
}
