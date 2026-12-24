package biz

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	v1 "base-server/api/gen/go/admin/service/v1"
	"base-server/pkg/authx"
	"base-server/pkg/data/ent"
)

const (
	dataScopeAll           = "all"
	dataScopeSelfDept      = "self_dept"
	dataScopeSelfDeptChild = "self_dept_and_child"
	dataScopeSelf          = "self"
	dataScopeCustomDepts   = "custom_depts"
)

type resolvedDataScope struct {
	all     bool
	userIDs map[string]struct{}
	deptIDs map[int64]struct{}
}

func newResolvedDataScope() *resolvedDataScope {
	return &resolvedDataScope{
		userIDs: make(map[string]struct{}),
		deptIDs: make(map[int64]struct{}),
	}
}

func (scope *resolvedDataScope) allowsDept(id int64) bool {
	return scope != nil && (scope.all || id > 0 && hasInt64(scope.deptIDs, id))
}

func (scope *resolvedDataScope) allowsUser(userID string, deptID int64) bool {
	if scope == nil {
		return false
	}
	if scope.all {
		return true
	}
	userID = strings.TrimSpace(userID)
	if userID != "" {
		if _, ok := scope.userIDs[userID]; ok {
			return true
		}
	}
	return scope.allowsDept(deptID)
}

func (uc *AdminUsecase) resolveDataScope(ctx context.Context, organizationID string) (*resolvedDataScope, error) {
	organizationID = strings.TrimSpace(organizationID)
	scope := newResolvedDataScope()
	actorUserID := strings.TrimSpace(authx.UserID(ctx))
	if actorUserID == "" {
		scope.all = true
		return scope, nil
	}
	if platformRoot, err := uc.isPlatformRoot(ctx); err != nil {
		return nil, err
	} else if platformRoot {
		scope.all = true
		return scope, nil
	}

	roles, err := uc.repo.ListUserOrganizationRoles(ctx, actorUserID, organizationID)
	if err != nil {
		return nil, err
	}
	if len(roles) == 0 {
		return scope, nil
	}
	actorDeptID := int64(0)
	if binding, err := uc.repo.GetUserDeptBinding(ctx, actorUserID, organizationID); err != nil {
		if !ent.IsNotFound(err) {
			return nil, err
		}
	} else if binding != nil {
		actorDeptID = binding.DeptID
	}
	departments, err := uc.repo.GetDeptList(ctx, organizationID)
	if err != nil {
		return nil, err
	}
	for _, role := range roles {
		if role == nil {
			continue
		}
		switch normalizeDataScope(role.DataScope, role.Value) {
		case dataScopeAll:
			scope.all = true
		case dataScopeSelf:
			scope.userIDs[actorUserID] = struct{}{}
		case dataScopeSelfDept:
			if actorDeptID > 0 {
				scope.deptIDs[actorDeptID] = struct{}{}
			}
		case dataScopeSelfDeptChild:
			for _, id := range departmentSubtreeIDs([]int64{actorDeptID}, departments) {
				scope.deptIDs[id] = struct{}{}
			}
		case dataScopeCustomDepts:
			for _, id := range role.DataScopeDeptIds {
				if id > 0 {
					scope.deptIDs[id] = struct{}{}
				}
			}
		}
	}
	return scope, nil
}

func normalizeDataScope(value, roleValue string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		if roleValue == "root" || roleValue == "admin" {
			return dataScopeAll
		}
		return dataScopeSelf
	}
	switch value {
	case dataScopeAll, dataScopeSelfDept, dataScopeSelfDeptChild, dataScopeSelf, dataScopeCustomDepts:
		return value
	default:
		return ""
	}
}

func parseDeptID(value string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid department id: %s", value)
	}
	return id, nil
}

func normalizeUserIDs(userIDs []string) []string {
	seen := make(map[string]struct{}, len(userIDs))
	items := make([]string, 0, len(userIDs))
	for _, userID := range userIDs {
		userID = strings.TrimSpace(userID)
		if userID == "" {
			continue
		}
		if _, ok := seen[userID]; ok {
			continue
		}
		seen[userID] = struct{}{}
		items = append(items, userID)
	}
	sort.Strings(items)
	return items
}

func mergeHiddenOrganizationMemberIDs(requestedUserIDs, hiddenUserIDs []string) []string {
	return normalizeUserIDs(append(append([]string(nil), requestedUserIDs...), hiddenUserIDs...))
}

func hasInt64(items map[int64]struct{}, id int64) bool {
	_, ok := items[id]
	return ok
}

func departmentSubtreeIDs(rootIDs []int64, departments []*ent.Dept) []int64 {
	children := make(map[int64][]int64, len(departments))
	known := make(map[int64]struct{}, len(departments))
	for _, item := range departments {
		if item == nil {
			continue
		}
		known[item.ID] = struct{}{}
		if item.Pid > 0 {
			children[item.Pid] = append(children[item.Pid], item.ID)
		}
	}
	queue := make([]int64, 0, len(rootIDs))
	seen := make(map[int64]struct{}, len(rootIDs))
	for _, id := range rootIDs {
		if id <= 0 {
			continue
		}
		if _, ok := known[id]; !ok {
			continue
		}
		queue = append(queue, id)
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		queue = append(queue, children[id]...)
	}
	ids := make([]int64, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func deptIDFromBinding(binding *ent.UserDeptMembership) int64 {
	if binding == nil {
		return 0
	}
	return binding.DeptID
}

func containsInt64(items []int64, target int64) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func (uc *AdminUsecase) userInDataScope(ctx context.Context, scope *resolvedDataScope, userID, organizationID string) (bool, error) {
	if scope == nil || scope.all {
		return true, nil
	}
	binding, err := uc.repo.GetUserDeptBinding(ctx, strings.TrimSpace(userID), strings.TrimSpace(organizationID))
	if err != nil && !ent.IsNotFound(err) {
		return false, err
	}
	return scope.allowsUser(userID, deptIDFromBinding(binding)), nil
}

func (uc *AdminUsecase) filterUserIDsByDataScope(ctx context.Context, userIDs []string, organizationID string, scope *resolvedDataScope) ([]string, error) {
	if scope == nil || scope.all {
		return normalizeUserIDs(userIDs), nil
	}
	filtered := make([]string, 0, len(userIDs))
	for _, userID := range normalizeUserIDs(userIDs) {
		allowed, err := uc.userInDataScope(ctx, scope, userID, organizationID)
		if err != nil {
			return nil, err
		}
		if allowed {
			filtered = append(filtered, userID)
		}
	}
	return filtered, nil
}

func (uc *AdminUsecase) validateUserInDataScope(ctx context.Context, organizationID, userID string) error {
	scope, err := uc.resolveDataScope(ctx, organizationID)
	if err != nil {
		return err
	}
	allowed, err := uc.userInDataScope(ctx, scope, userID, organizationID)
	if err != nil {
		return err
	}
	if !allowed {
		return fmt.Errorf("user is outside data scope")
	}
	return nil
}

func (uc *AdminUsecase) validateDepartmentInDataScope(ctx context.Context, organizationID string, deptID int64) error {
	scope, err := uc.resolveDataScope(ctx, organizationID)
	if err != nil {
		return err
	}
	if !scope.allowsDept(deptID) {
		return fmt.Errorf("department is outside data scope")
	}
	return nil
}

func (uc *AdminUsecase) validateDepartmentSubtreeInDataScope(ctx context.Context, organizationID string, deptID int64) error {
	scope, err := uc.resolveDataScope(ctx, organizationID)
	if err != nil {
		return err
	}
	if scope.all {
		return nil
	}
	departments, err := uc.repo.GetDeptList(ctx, organizationID)
	if err != nil {
		return err
	}
	ids := departmentSubtreeIDs([]int64{deptID}, departments)
	if len(ids) == 0 {
		return fmt.Errorf("department is outside data scope")
	}
	for _, id := range ids {
		if !scope.allowsDept(id) {
			return fmt.Errorf("department subtree is outside data scope")
		}
	}
	return nil
}

func (uc *AdminUsecase) validateDepartmentUsersInDataScope(ctx context.Context, organizationID string, deptID int64) error {
	scope, err := uc.resolveDataScope(ctx, organizationID)
	if err != nil || scope.all {
		return err
	}
	departments, err := uc.repo.GetDeptList(ctx, organizationID)
	if err != nil {
		return err
	}
	subtreeIDs := departmentSubtreeIDs([]int64{deptID}, departments)
	if len(subtreeIDs) == 0 {
		return fmt.Errorf("department is outside data scope")
	}
	deptSet := make(map[int64]struct{}, len(subtreeIDs))
	for _, id := range subtreeIDs {
		deptSet[id] = struct{}{}
	}
	bindings, err := uc.repo.ListUserDeptBindings(ctx, organizationID)
	if err != nil {
		return err
	}
	for _, binding := range bindings {
		if binding == nil || !hasInt64(deptSet, deptIDFromBinding(binding)) {
			continue
		}
		if !scope.allowsUser(binding.UserID, deptIDFromBinding(binding)) {
			return fmt.Errorf("department subtree contains users outside data scope")
		}
	}
	return nil
}

func (uc *AdminUsecase) filterOrganizationMembers(ctx context.Context, organizationID string, items []*v1.OrganizationMemberItem) ([]*v1.OrganizationMemberItem, error) {
	scope, err := uc.resolveDataScope(ctx, organizationID)
	if err != nil {
		return nil, err
	}
	if scope.all {
		return items, nil
	}
	filtered := make([]*v1.OrganizationMemberItem, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		allowed, err := uc.userInDataScope(ctx, scope, item.UserId, organizationID)
		if err != nil {
			return nil, err
		}
		if allowed {
			filtered = append(filtered, item)
		}
	}
	return filtered, nil
}

func (uc *AdminUsecase) validateRoleMembersInDataScope(ctx context.Context, roleID int64, organizationID string) error {
	scope, err := uc.resolveDataScope(ctx, organizationID)
	if err != nil || scope.all {
		return err
	}
	bindings, err := uc.repo.ListUserRoleBindings(ctx)
	if err != nil {
		return err
	}
	for _, binding := range bindings {
		if binding == nil || binding.RoleID != roleID || binding.OrganizationID != organizationID {
			continue
		}
		allowed, err := uc.userInDataScope(ctx, scope, binding.UserID, organizationID)
		if err != nil {
			return err
		}
		if !allowed {
			return fmt.Errorf("role has members outside data scope")
		}
	}
	return nil
}
