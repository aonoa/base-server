package service

import (
	"context"

	v1 "base-server/api/gen/go/admin/service/v1"
	"base-server/app/admin/service/internal/biz"
	"base-server/pkg/authx"
	"base-server/pkg/tools"

	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/google/wire"
	"google.golang.org/protobuf/types/known/emptypb"
)

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(NewAdminService)

type AdminService struct {
	v1.UnimplementedAdminServiceServer

	uc         *biz.AdminUsecase
	RestServer *kratoshttp.Server
}

func NewAdminService(uc *biz.AdminUsecase) *AdminService {
	return &AdminService{uc: uc}
}

func (s *AdminService) GetAuthRoleCatalog(ctx context.Context, req *emptypb.Empty) (*v1.GetAuthRoleCatalogReply, error) {
	return s.uc.GetAuthRoleCatalog(ctx)
}

func (s *AdminService) GetAuthApiCatalog(ctx context.Context, req *emptypb.Empty) (*v1.GetAuthApiCatalogReply, error) {
	return s.uc.GetAuthApiCatalog(ctx)
}

func (s *AdminService) GetAuthRole(ctx context.Context, req *v1.GetAuthRoleRequest) (*v1.AuthRoleItem, error) {
	return s.uc.GetAuthRole(ctx, req)
}

func (s *AdminService) ResolveRoleValues(ctx context.Context, req *v1.ResolveRoleValuesRequest) (*v1.ResolveRoleValuesReply, error) {
	return s.uc.ResolveRoleValues(ctx, req)
}

func (s *AdminService) GetUserRoleBinding(ctx context.Context, req *v1.GetUserRoleBindingRequest) (*v1.UserRoleBindingItem, error) {
	return s.uc.GetUserRoleBinding(ctx, req)
}

func (s *AdminService) ListOrganizationMemberUserIds(ctx context.Context, req *v1.ListOrganizationMemberUserIdsRequest) (*v1.ListOrganizationMemberUserIdsReply, error) {
	return s.uc.ListOrganizationMemberUserIds(ctx, req)
}

func (s *AdminService) ResolveUserDataScope(ctx context.Context, req *emptypb.Empty) (*v1.UserDataScopeReply, error) {
	return s.uc.ResolveUserDataScope(ctx)
}

func (s *AdminService) ListUserRoleBindings(ctx context.Context, req *emptypb.Empty) (*v1.ListUserRoleBindingsReply, error) {
	return s.uc.ListUserRoleBindings(ctx)
}

func (s *AdminService) UpsertUserRoleBinding(ctx context.Context, req *v1.UserRoleBindingItem) (*v1.UserRoleBindingItem, error) {
	return s.uc.UpsertUserRoleBinding(ctx, req)
}

func (s *AdminService) DeleteUserRoleBinding(ctx context.Context, req *v1.DeleteUserRoleBindingRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.DeleteUserRoleBinding(ctx, req)
}

func (s *AdminService) GetUserDeptBinding(ctx context.Context, req *v1.GetUserDeptBindingRequest) (*v1.UserDeptBindingItem, error) {
	return s.uc.GetUserDeptBinding(ctx, req)
}

func (s *AdminService) UpsertUserDeptBinding(ctx context.Context, req *v1.UserDeptBindingItem) (*v1.UserDeptBindingItem, error) {
	return s.uc.UpsertUserDeptBinding(ctx, req)
}

func (s *AdminService) DeleteUserDeptBinding(ctx context.Context, req *v1.DeleteUserDeptBindingRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.DeleteUserDeptBinding(ctx, req)
}

func (s *AdminService) GetOrganizationList(ctx context.Context, req *v1.GetOrganizationListParams) (*v1.GetOrganizationListReply, error) {
	return s.uc.GetOrganizationList(ctx, req)
}

func (s *AdminService) AddOrganization(ctx context.Context, req *v1.OrganizationItem) (*v1.OrganizationItem, error) {
	return s.uc.AddOrganization(ctx, req)
}

func (s *AdminService) UpdateOrganization(ctx context.Context, req *v1.OrganizationItem) (*v1.OrganizationItem, error) {
	return s.uc.UpdateOrganization(ctx, req)
}

func (s *AdminService) DelOrganization(ctx context.Context, req *v1.DeleteOrganization) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.DelOrganization(ctx, req.Id)
}

func (s *AdminService) GetOrganizationMembers(ctx context.Context, req *v1.GetOrganizationMembersRequest) (*v1.GetOrganizationMembersReply, error) {
	return s.uc.GetOrganizationMembers(ctx, req)
}

func (s *AdminService) SaveOrganizationMembers(ctx context.Context, req *v1.SaveOrganizationMembersRequest) (*v1.GetOrganizationMembersReply, error) {
	return s.uc.SaveOrganizationMembers(ctx, req)
}

func (s *AdminService) AddOrganizationMember(ctx context.Context, req *v1.AddOrganizationMemberRequest) (*v1.OrganizationMemberItem, error) {
	return s.uc.AddOrganizationMember(ctx, req)
}

func (s *AdminService) GetOrganizationPermissionScope(ctx context.Context, req *v1.GetOrganizationPermissionScopeRequest) (*v1.OrganizationPermissionScopeReply, error) {
	return s.uc.GetOrganizationPermissionScope(ctx, req)
}

func (s *AdminService) SaveOrganizationPermissionScope(ctx context.Context, req *v1.SaveOrganizationPermissionScopeRequest) (*v1.OrganizationPermissionScopeReply, error) {
	return s.uc.SaveOrganizationPermissionScope(ctx, req)
}

func (s *AdminService) GetCurrentPermissionCatalog(ctx context.Context, req *emptypb.Empty) (*v1.OrganizationPermissionCatalogReply, error) {
	return s.uc.GetCurrentPermissionCatalog(ctx)
}

func (s *AdminService) GetOrganizationPermissionCatalog(ctx context.Context, req *v1.GetOrganizationPermissionCatalogRequest) (*v1.OrganizationPermissionCatalogReply, error) {
	return s.uc.GetOrganizationPermissionCatalog(ctx, req)
}

func (s *AdminService) GetMyOrganizations(ctx context.Context, req *emptypb.Empty) (*v1.GetMyOrganizationsReply, error) {
	return s.uc.GetMyOrganizations(ctx, authx.UserID(ctx))
}

func (s *AdminService) SwitchCurrentOrganization(ctx context.Context, req *v1.SwitchCurrentOrganizationRequest) (*v1.CurrentOrganizationReply, error) {
	return s.uc.SwitchCurrentOrganization(ctx, authx.UserID(ctx), req)
}

func (s *AdminService) GetRoleList(ctx context.Context, req *v1.RolePageParams) (*v1.GetRoleListByPageReply, error) {
	return s.uc.GetRoleList(ctx, req)
}

func (s *AdminService) AddRole(ctx context.Context, req *v1.RoleListItem) (*v1.RoleListItem, error) {
	return s.uc.AddRole(ctx, req)
}

func (s *AdminService) UpdateRole(ctx context.Context, req *v1.RoleListItem) (*v1.RoleListItem, error) {
	return s.uc.UpdateRole(ctx, req)
}

func (s *AdminService) DelRole(ctx context.Context, req *v1.DeleteRole) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.DelRole(ctx, req.Id)
}

func (s *AdminService) GetApiList(ctx context.Context, req *v1.GetApiPageParams) (*v1.GetApiListByPageReply, error) {
	return s.uc.GetApiList(ctx, req)
}

func (s *AdminService) AddApi(ctx context.Context, req *v1.ApiListItem) (*v1.ApiListItem, error) {
	return s.uc.AddApi(ctx, req)
}

func (s *AdminService) UpdateApi(ctx context.Context, req *v1.ApiListItem) (*v1.ApiListItem, error) {
	return s.uc.UpdateApi(ctx, req)
}

func (s *AdminService) DelApi(ctx context.Context, req *v1.DeleteApi) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.DelApi(ctx, req.Id)
}

func (s *AdminService) GetResourceList(ctx context.Context, req *v1.GetResourcePageParams) (*v1.GetResourceListByPageReply, error) {
	return s.uc.GetResourceList(ctx, req)
}

func (s *AdminService) AddResource(ctx context.Context, req *v1.ResourceListItem) (*v1.ResourceListItem, error) {
	return s.uc.AddResource(ctx, req)
}

func (s *AdminService) UpdateResource(ctx context.Context, req *v1.ResourceListItem) (*v1.ResourceListItem, error) {
	return s.uc.UpdateResource(ctx, req)
}

func (s *AdminService) DelResource(ctx context.Context, req *v1.DeleteResource) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.DelResource(ctx, req.Id)
}

func (s *AdminService) GetDeptList(ctx context.Context, req *v1.GetDeptListParams) (*v1.GetDeptListReply, error) {
	return s.uc.GetDeptList(ctx, req)
}

func (s *AdminService) AddDept(ctx context.Context, req *v1.DeptListItem) (*v1.DeptListItem, error) {
	return s.uc.AddDept(ctx, req)
}

func (s *AdminService) UpdateDept(ctx context.Context, req *v1.DeptListItem) (*v1.DeptListItem, error) {
	return s.uc.UpdateDept(ctx, req)
}

func (s *AdminService) DelDept(ctx context.Context, req *v1.DeleteDept) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.DelDept(ctx, req.Id)
}

func (s *AdminService) GetCurrentUserMenus(ctx context.Context, req *emptypb.Empty) (*v1.GetCurrentUserMenusReply, error) {
	return s.uc.GetCurrentUserMenus(ctx, authx.UserID(ctx))
}

func (s *AdminService) GetSysMenuList(ctx context.Context, req *v1.MenuParams) (*v1.GetSysMenuListReply, error) {
	return s.uc.GetSysMenuList(ctx)
}

func (s *AdminService) ListMenus(ctx context.Context, req *emptypb.Empty) (*v1.ListMenusReply, error) {
	return s.uc.ListMenus(ctx)
}

func (s *AdminService) GetWalkRoute(ctx context.Context, req *emptypb.Empty) (*v1.GetWalkRouteReply, error) {
	selfItems, err := tools.WalkHTTPRoutes(s.RestServer)
	if err != nil {
		return nil, err
	}
	return s.uc.GetWalkRoute(ctx, selfItems...)
}

func (s *AdminService) ListUnregisteredWalkRoutes(ctx context.Context, req *emptypb.Empty) (*v1.ListUnregisteredWalkRoutesReply, error) {
	selfItems, err := tools.WalkHTTPRoutes(s.RestServer)
	if err != nil {
		return nil, err
	}
	return s.uc.ListUnregisteredWalkRoutes(ctx, selfItems...)
}

func (s *AdminService) GetSelfWalkRoute(ctx context.Context, req *emptypb.Empty) (*v1.GetWalkRouteReply, error) {
	items, err := tools.WalkHTTPRoutes(s.RestServer)
	if err != nil {
		return nil, err
	}
	items, err = s.uc.ListSelfWalkRoute(ctx, items)
	if err != nil {
		return nil, err
	}
	return s.uc.BuildWalkRouteReply(items), nil
}

func (s *AdminService) IsMenuNameExists(ctx context.Context, req *v1.IsMenuNameExistsRequest) (*v1.IsMenuNameExistsReply, error) {
	ok, err := s.uc.IsMenuNameExists(ctx, req)
	if err != nil {
		return nil, err
	}
	return &v1.IsMenuNameExistsReply{Data: ok}, nil
}

func (s *AdminService) IsMenuPathExists(ctx context.Context, req *v1.IsMenuPathExistsRequest) (*v1.IsMenuPathExistsReply, error) {
	ok, err := s.uc.IsMenuPathExists(ctx, req)
	if err != nil {
		return nil, err
	}
	return &v1.IsMenuPathExistsReply{Data: ok}, nil
}

func (s *AdminService) CreateMenu(ctx context.Context, req *v1.SysMenuListItem) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.CreateMenu(ctx, req)
}

func (s *AdminService) UpdateMenu(ctx context.Context, req *v1.SysMenuListItem) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.UpdateMenu(ctx, req)
}

func (s *AdminService) DeleteMenu(ctx context.Context, req *v1.DeleteMenuRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.DeleteMenu(ctx, req)
}

func (s *AdminService) GetServiceRegistryList(ctx context.Context, req *emptypb.Empty) (*v1.GetServiceRegistryListReply, error) {
	return s.uc.GetServiceRegistryList(ctx)
}

func (s *AdminService) GetProjectionSourceStatusList(ctx context.Context, req *emptypb.Empty) (*v1.GetProjectionSourceStatusListReply, error) {
	return s.uc.GetProjectionSourceStatusList(ctx)
}

func (s *AdminService) CreateSysLog(ctx context.Context, req *v1.CreateSysLogRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.CreateSysLog(ctx, req)
}

func (s *AdminService) GetSysLogList(ctx context.Context, req *v1.GetSysLogListParams) (*v1.GetSysLogListReply, error) {
	return s.uc.GetSysLogList(ctx, req)
}

func (s *AdminService) GetSysLogInfo(ctx context.Context, req *v1.GetSysLogInfoParams) (*v1.GetSysLogInfoReply, error) {
	return s.uc.GetSysLogInfo(ctx, req.Id)
}
