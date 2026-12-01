package biz

import (
	"strconv"
	"sync"
	"testing"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/go-kratos/kratos/v2/log"
)

func newMemoryAuthUsecase(t *testing.T) *AuthUsecase {
	t.Helper()
	m, err := model.NewModelFromString(textModel)
	if err != nil {
		t.Fatal(err)
	}
	e, err := casbin.NewSyncedEnforcer(m)
	if err != nil {
		t.Fatal(err)
	}
	return &AuthUsecase{e: e, log: log.NewHelper(log.DefaultLogger)}
}

func TestAddPoliciesIsIdempotent(t *testing.T) {
	uc := newMemoryAuthUsecase(t)
	rules := [][]string{{"role:clinical", "api:default", "(GET|POST)"}}

	uc.AddPolicies("api", rules)
	uc.AddPolicies("api", rules)
	uc.AddPolicies("api", rules)

	got, err := uc.e.GetNamedPolicy(PolicyUserToApi)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("expected one policy, got %v", got)
	}
}

// TestConcurrentEnforceWithRoleWrites 回归 casbin 并发读写问题。
// 中间件并发 Enforce 与管理端写角色共用同一个 enforcer，
// 普通 Enforcer 无锁会破坏 role manager 的 sync.Map，导致随机 403。
func TestConcurrentEnforceWithRoleWrites(t *testing.T) {
	uc := newMemoryAuthUsecase(t)
	const users = 20
	for i := 0; i < users; i++ {
		uc.SyncUserRoles(userID(i), []string{"r"})
	}
	if _, err := uc.e.AddNamedPolicy(PolicyUserToApi, "role:r", "api:default", "GET"); err != nil {
		t.Fatal(err)
	}
	if _, err := uc.e.AddNamedGroupingPolicy(ApiToGroup, "/basic-api/x", "api:default"); err != nil {
		t.Fatal(err)
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				for i := 0; i < users; i++ {
					if ok, err := uc.e.Enforce(RoleToApiEnforceContext, userID(i), "/basic-api/x", "GET"); err != nil || !ok {
						t.Errorf("enforce failed for %s: ok=%v err=%v", userID(i), ok, err)
						return
					}
				}
			}
		}()
	}

	for n := 0; n < 500; n++ {
		uc.SyncUserRoles(userID(n%users), []string{"r"})
	}
	close(stop)
	wg.Wait()

	for i := 0; i < users; i++ {
		if ok, err := uc.e.Enforce(RoleToApiEnforceContext, userID(i), "/basic-api/x", "GET"); err != nil || !ok {
			t.Fatalf("user %s lost role after concurrent writes: ok=%v err=%v", userID(i), ok, err)
		}
	}
}

func TestSyncUserRolesKeepsExistingAndDropsStale(t *testing.T) {
	uc := newMemoryAuthUsecase(t)
	uc.AddUserRoles("u1", []string{"clinical", "stale"})

	uc.SyncUserRoles("u1", []string{"clinical", "insurance"})

	rules, err := uc.e.GetFilteredNamedGroupingPolicy(UserToRole, 0, "u1")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, rule := range rules {
		got[rule[1]] = true
	}
	if len(rules) != 2 || !got["role:clinical"] || !got["role:insurance"] {
		t.Fatalf("unexpected roles: %v", rules)
	}
}

func TestSyncRolePoliciesAlignsAddAndRemove(t *testing.T) {
	uc := newMemoryAuthUsecase(t)
	if _, err := uc.e.AddNamedPolicy(PolicyUserToApi, "role:clinical", "api:stale", "GET"); err != nil {
		t.Fatal(err)
	}

	uc.SyncRolePolicies("clinical", map[string][][]string{
		"api": {{"role:clinical", "api:default", "GET"}},
	})

	got, err := uc.e.GetFilteredNamedPolicy(PolicyUserToApi, 0, "role:clinical")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0][1] != "api:default" || got[0][2] != "GET" {
		t.Fatalf("unexpected policies: %v", got)
	}
}

func TestRemoveOrphanUserRolesDropsDeletedUsers(t *testing.T) {
	uc := newMemoryAuthUsecase(t)
	uc.AddUserRoles("live", []string{"clinical"})
	uc.AddUserRoles("ghost", []string{"clinical"})
	if _, err := uc.e.AddNamedGroupingPolicy(UserToRole, "role:admin", "role:root"); err != nil {
		t.Fatal(err)
	}

	uc.removeOrphanUserRoles(map[string]struct{}{"live": {}})

	rules, err := uc.e.GetNamedGroupingPolicy(UserToRole)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 2 {
		t.Fatalf("unexpected roles: %v", rules)
	}
	got := map[string]bool{}
	for _, rule := range rules {
		got[rule[0]+"|"+rule[1]] = true
	}
	if !got["live|role:clinical"] || !got["role:admin|role:root"] {
		t.Fatalf("unexpected roles: %v", rules)
	}
}

func userID(i int) string {
	return "user-" + strconv.Itoa(i)
}
