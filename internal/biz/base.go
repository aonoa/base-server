package biz

import (
	pb "base-server/api/gen/go/base_api/v1"
	"base-server/internal/data/ent"
	"base-server/internal/tools"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	kerrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	jwtv5 "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
	"google.golang.org/protobuf/types/known/emptypb"
	"strconv"
	"strings"
	"time"
)

// Base is a Base model.
type Base struct {
	Hello string
}

type SiteMessageEnvelope struct {
	Message *ent.SiteMessage
	Receipt *ent.SiteMessageReceipt
}

const (
	siteMessageInboxMenuPath    = "/messages"
	siteMessageInboxMenuName    = "SiteMessageCenter"
	siteMessageManageMenuPath   = "/system/site-message"
	siteMessageManageMenuName   = "SiteMessageManage"
	siteMessageInboxComponent   = "/_core/messages/inbox"
	siteMessageManageComponent  = "/_core/messages/manage"
	siteMessageManageParentPath = "/system"
	siteMessageManageParentName = "System"
	siteMessageManageApiGroup   = "site-message-manage"

	SiteMessageActionDraft    = "draft"
	SiteMessageActionSchedule = "schedule"
	SiteMessageActionPublish  = "publish"

	SiteMessageStatusDraft     = "draft"
	SiteMessageStatusScheduled = "scheduled"
	SiteMessageStatusPublished = "published"
	SiteMessageStatusRecalled  = "recalled"
)

// BaseRepo is a Base repo.
type BaseRepo interface {
	Login(context.Context, *pb.LoginRequest) (string, error)
	FindUserByID(ctx context.Context, id *uuid.UUID) (*ent.User, error)

	GetDeptLeafsChildren(ctx context.Context, id int64) ([]*ent.Dept, error)
	GetDeptChildren(ctx context.Context, id int64) ([]*ent.Dept, error)
	GetDeptById(ctx context.Context, id int64) (*ent.Dept, error)
	GetRolesByDept(ctx context.Context, id int64) ([]*ent.Role, error)
	GetRolesFromUser(ctx context.Context, user1 *ent.User) ([]*ent.Role, error)
	GetUsersByDept(ctx context.Context, id int64) ([]*ent.User, error)

	ChangePassword(ctx context.Context, uid *uuid.UUID, passwordOld, passwordNew string) error

	GetUserList(ctx context.Context, deptId int64, req *pb.GetUserParams) ([]*ent.User, int64, error)
	AddUser(ctx context.Context, req *pb.UserListItem) (*ent.User, error)
	UpdateUser(ctx context.Context, id *uuid.UUID, req *pb.UserListItem) (*ent.User, error)
	DeleteByID(ctx context.Context, id *uuid.UUID) error

	GetAllRoleList(ctx context.Context, req *pb.RolePageParams) ([]*ent.Role, error)
	GetRole(ctx context.Context, id int64) (*ent.Role, error)
	AddRole(ctx context.Context, req *pb.RoleListItem) (*ent.Role, error)
	UpdateRole(ctx context.Context, deptId int64, req *pb.RoleListItem) (*ent.Role, error)
	UpdateRoleMenus(ctx context.Context, roleId int64, menus []int32) error
	DelRole(ctx context.Context, id int64) error

	GetMenuList(ctx context.Context) ([]*ent.Menu, error)
	CreateMenu(ctx context.Context, menu *ent.Menu) (*ent.Menu, error)
	UpdateMenu(ctx context.Context, id int64, menu *ent.Menu) (*ent.Menu, error)
	DeleteMenu(ctx context.Context, id int64) error

	GetDeptList(ctx context.Context) ([]*ent.Dept, error)
	AddDept(ctx context.Context, req *pb.DeptListItem) (*ent.Dept, error)
	UpdateDept(ctx context.Context, deptId int64, req *pb.DeptListItem) (*ent.Dept, error)
	DelDept(ctx context.Context, id int64) error

	IsUserExistsByUserName(ctx context.Context, req *pb.IsUserExistsRequest) (*ent.User, error)

	GetApiList(ctx context.Context, req *pb.GetApiPageParams) ([]*ent.ApiResources, int64, error)
	GetApi(ctx context.Context, id string) (*ent.ApiResources, error)
	AddApi(ctx context.Context, req *ent.ApiResources) (*ent.ApiResources, error)
	UpdateApi(ctx context.Context, req *ent.ApiResources) (*ent.ApiResources, error)
	DelApi(ctx context.Context, id string) error

	GetResourceList(ctx context.Context, req *pb.GetResourcePageParams) ([]*ent.Resource, int64, error)
	AddResource(ctx context.Context, req *ent.Resource) (*ent.Resource, error)
	GetResource(ctx context.Context, id string) (*ent.Resource, error)
	UpdateResource(ctx context.Context, req *ent.Resource) (*ent.Resource, error)
	DelResource(ctx context.Context, id string) error

	CreateSysLog(ctx context.Context, req *ent.SysLogRecord) error
	GetSysLogList(ctx context.Context, req *pb.GetSysLogListParams) ([]*ent.SysLogRecord, int64, error)
	GetSysLogInfo(ctx context.Context, id string) (*ent.SysLogRecord, error)

	CreateSiteMessage(ctx context.Context, senderID, senderName string, req *pb.CreateSiteMessageRequest) (*ent.SiteMessage, error)
	GetMySiteMessageList(ctx context.Context, userID string, req *pb.GetMySiteMessageListParams) ([]*SiteMessageEnvelope, int64, error)
	GetMySiteMessageUnreadCount(ctx context.Context, userID string) (int64, error)
	MarkSiteMessageRead(ctx context.Context, userID, messageID string) error
	MarkSiteMessageUnread(ctx context.Context, userID, messageID string) error
	MarkAllSiteMessagesRead(ctx context.Context, userID string) (int64, error)
	GetPublishedSiteMessageList(ctx context.Context, req *pb.GetPublishedSiteMessageListParams) ([]*ent.SiteMessage, int64, error)
	RecallSiteMessage(ctx context.Context, messageID string) error
	DeletePendingSiteMessage(ctx context.Context, messageID string) error
	PromoteDueScheduledSiteMessages(ctx context.Context) error
}

// BaseUsecase is a Base usecase.
type BaseUsecase struct {
	repo BaseRepo
	auth *AuthUsecase
	log  *log.Helper
}

// NewBaseUsecase new a Base usecase.
func NewBaseUsecase(repo BaseRepo, logger log.Logger, auth *AuthUsecase) *BaseUsecase {
	uc := &BaseUsecase{repo: repo, auth: auth, log: log.NewHelper(logger)}
	if err := uc.ensureBuiltinSiteMessageRouteData(context.Background()); err != nil {
		uc.log.Errorf("ensure builtin site message route data failed: %v", err)
	}
	if err := uc.ensureBuiltinSiteMessageManageApiPermissions(context.Background()); err != nil {
		uc.log.Errorf("ensure builtin site message manage api permissions failed: %v", err)
	}
	return uc
}

func (uc *BaseUsecase) ReLoadPolicy(ctx context.Context) error {
	return uc.auth.ReLoadPolicy()
}

func (uc *BaseUsecase) currentUserRoles(ctx context.Context) (*ent.User, []*ent.Role, error) {
	user, err := uc.GetUserInfo(ctx, tools.GetUserId(ctx))
	if err != nil {
		return nil, nil, err
	}
	roles, err := uc.GetUserRoles(ctx, user)
	if err != nil {
		return nil, nil, err
	}
	return user, roles, nil
}

func (uc *BaseUsecase) GetUserRoles(ctx context.Context, user *ent.User) ([]*ent.Role, error) {
	return uc.repo.GetRolesFromUser(ctx, user)
}

func (uc *BaseUsecase) GetUserRoleInfos(ctx context.Context, user *ent.User) ([]*pb.RoleInfo, error) {
	roles, err := uc.GetUserRoles(ctx, user)
	if err != nil {
		return nil, err
	}

	roleInfos := make([]*pb.RoleInfo, 0, len(roles))
	for _, role := range roles {
		roleInfos = append(roleInfos, &pb.RoleInfo{
			RoleName: role.Name,
			Value:    role.Value,
		})
	}

	return roleInfos, nil
}

func (uc *BaseUsecase) ensureSiteMessageManageAccess(ctx context.Context) (*ent.User, error) {
	user, roles, err := uc.currentUserRoles(ctx)
	if err != nil {
		return nil, err
	}
	for _, role := range roles {
		if role.Value == "root" || role.Value == "admin" {
			return user, nil
		}
	}
	return nil, kerrors.Forbidden("FORBIDDEN", "site message manage access denied")
}

func normalizeSiteMessageAction(action string) string {
	switch action {
	case SiteMessageActionDraft:
		return SiteMessageActionDraft
	case SiteMessageActionSchedule:
		return SiteMessageActionSchedule
	default:
		return SiteMessageActionPublish
	}
}

func normalizeSiteMessageStatus(status string) string {
	switch status {
	case SiteMessageStatusDraft:
		return SiteMessageStatusDraft
	case SiteMessageStatusScheduled:
		return SiteMessageStatusScheduled
	case SiteMessageStatusPublished:
		return SiteMessageStatusPublished
	case SiteMessageStatusRecalled:
		return SiteMessageStatusRecalled
	default:
		return ""
	}
}

func parseScheduledPublishTime(value string) (time.Time, error) {
	parsed, err := time.ParseInLocation(time.DateTime, value, time.Local)
	if err != nil {
		return time.Time{}, kerrors.BadRequest("BAD_REQUEST", "scheduledPublishTime must use YYYY-MM-DD HH:mm:ss")
	}
	return parsed, nil
}

func formatSiteMessageTime(value *time.Time) string {
	if value == nil || value.IsZero() {
		return ""
	}
	return value.Format(time.DateTime)
}

func siteMessageInboxCreatedTime(message *ent.SiteMessage) string {
	if message.PublishedTime != nil && !message.PublishedTime.IsZero() {
		return message.PublishedTime.Format(time.DateTime)
	}
	return message.CreateTime.Format(time.DateTime)
}

func (uc *BaseUsecase) promoteDueScheduledSiteMessages(ctx context.Context) error {
	return uc.repo.PromoteDueScheduledSiteMessages(ctx)
}

func (uc *BaseUsecase) ensureBuiltinSiteMessageRouteData(ctx context.Context) error {
	inboxMenu, manageMenu, err := uc.ensureBuiltinSiteMessageMenus(ctx)
	if err != nil {
		return err
	}

	roles, err := uc.repo.GetAllRoleList(ctx, &pb.RolePageParams{})
	if err != nil {
		return err
	}

	for _, role := range roles {
		nextMenus := normalizeSiteMessageMenuIDs(
			role.Value,
			role.Menus,
			int32(inboxMenu.ID),
			int32(manageMenu.ID),
		)
		if equalMenuIDs(nextMenus, role.Menus) {
			continue
		}
		if err := uc.repo.UpdateRoleMenus(ctx, role.ID, nextMenus); err != nil {
			return err
		}
	}

	return nil
}

func (uc *BaseUsecase) ensureBuiltinSiteMessageMenus(ctx context.Context) (*ent.Menu, *ent.Menu, error) {
	menuList, err := uc.repo.GetMenuList(ctx)
	if err != nil {
		return nil, nil, err
	}

	inboxMenu := findMenuByPathOrName(menuList, siteMessageInboxMenuPath, siteMessageInboxMenuName)
	if inboxMenu == nil {
		inboxMenu, err = uc.repo.CreateMenu(ctx, builtinSiteMessageMenu(0, siteMessageInboxMenuPath, siteMessageInboxMenuName, "站内信", true))
		if err != nil {
			return nil, nil, err
		}
	} else if inboxMenu.Component != siteMessageInboxComponent {
		nextMenu := *inboxMenu
		nextMenu.Component = siteMessageInboxComponent
		nextMenu.ActivePath = siteMessageInboxMenuPath
		nextMenu.HideInMenu = true
		inboxMenu, err = uc.repo.UpdateMenu(ctx, inboxMenu.ID, &nextMenu)
		if err != nil {
			return nil, nil, err
		}
	}

	manageMenu := findMenuByPathOrName(menuList, siteMessageManageMenuPath, siteMessageManageMenuName)
	if manageMenu == nil {
		systemMenu := findMenuByPathOrName(menuList, siteMessageManageParentPath, siteMessageManageParentName)
		if systemMenu == nil {
			return nil, nil, fmt.Errorf("site message manage parent menu %s not found", siteMessageManageParentPath)
		}

		manageMenu, err = uc.repo.CreateMenu(ctx, builtinSiteMessageMenu(systemMenu.ID, siteMessageManageMenuPath, siteMessageManageMenuName, "站内信管理", false))
		if err != nil {
			return nil, nil, err
		}
	} else if manageMenu.Component != siteMessageManageComponent {
		nextMenu := *manageMenu
		nextMenu.Component = siteMessageManageComponent
		nextMenu.ActivePath = siteMessageManageMenuPath
		nextMenu.HideInMenu = false
		manageMenu, err = uc.repo.UpdateMenu(ctx, manageMenu.ID, &nextMenu)
		if err != nil {
			return nil, nil, err
		}
	}

	return inboxMenu, manageMenu, nil
}

func builtinSiteMessageMenu(pid int64, path, name, title string, hideInMenu bool) *ent.Menu {
	component := siteMessageInboxComponent
	if path == siteMessageManageMenuPath {
		component = siteMessageManageComponent
	}

	return &ent.Menu{
		Pid:                      pid,
		Type:                     "menu",
		Status:                   true,
		Path:                     path,
		Redirect:                 "",
		Alias:                    "",
		Name:                     name,
		Component:                component,
		Icon:                     "lucide:mail",
		Title:                    title,
		Order:                    9999,
		OpenInNewWindow:          false,
		NoBasicLayout:            false,
		MenuVisibleWithForbidden: false,
		Link:                     "",
		IframeSrc:                "",
		ActiveIcon:               "",
		ActivePath:               path,
		MaxNumOfOpenTab:          -1,
		Keepalive:                false,
		IgnoreAccess:             false,
		Authority:                "",
		AffixTab:                 false,
		AffixTabOrder:            0,
		HideInMenu:               hideInMenu,
		HideInTab:                false,
		HideInBreadcrumb:         false,
		HideChildrenInMenu:       false,
		FullPathKey:              true,
		Badge:                    "",
		BadgeType:                "normal",
		BadgeVariants:            "success",
	}
}

func findMenuByPathOrName(menuList []*ent.Menu, path, name string) *ent.Menu {
	for _, item := range menuList {
		if item.Path == path || item.Name == name {
			return item
		}
	}
	return nil
}

func (uc *BaseUsecase) normalizeSiteMessageMenuPermissions(
	ctx context.Context,
	roleValue string,
	permissions []int32,
) ([]int32, error) {
	inboxMenu, manageMenu, err := uc.ensureBuiltinSiteMessageMenus(ctx)
	if err != nil {
		return nil, err
	}
	return normalizeSiteMessageMenuIDs(roleValue, permissions, int32(inboxMenu.ID), int32(manageMenu.ID)), nil
}

func normalizeSiteMessageMenuIDs(
	roleValue string,
	permissions []int32,
	inboxMenuID, manageMenuID int32,
) []int32 {
	next := removeMenuIDs(permissions, inboxMenuID, manageMenuID)
	next = appendMenuID(next, inboxMenuID)
	if roleValue == "admin" || roleValue == "root" {
		next = appendMenuID(next, manageMenuID)
	}
	return next
}

func removeMenuIDs(menuIDs []int32, removeIDs ...int32) []int32 {
	removeSet := make(map[int32]struct{}, len(removeIDs))
	for _, removeID := range removeIDs {
		removeSet[removeID] = struct{}{}
	}

	next := make([]int32, 0, len(menuIDs))
	for _, menuID := range menuIDs {
		if _, exists := removeSet[menuID]; exists {
			continue
		}
		next = append(next, menuID)
	}
	return next
}

func equalMenuIDs(left, right []int32) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func appendMenuID(menuIDs []int32, menuID int32) []int32 {
	for _, item := range menuIDs {
		if item == menuID {
			return menuIDs
		}
	}
	next := make([]int32, 0, len(menuIDs)+1)
	next = append(next, menuIDs...)
	next = append(next, menuID)
	return next
}

func (uc *BaseUsecase) ensureBuiltinSiteMessageManageApiPermissions(ctx context.Context) error {
	roleList, err := uc.repo.GetAllRoleList(ctx, &pb.RolePageParams{})
	if err != nil {
		return err
	}

	resourceID, err := uc.ensureSiteMessageManageApiResource(ctx)
	if err != nil {
		return err
	}

	needsReload := false
	for _, role := range roleList {
		shouldHave := role.Value == "admin" || role.Value == "root"
		hasGroup := false
		if role.Edges.Resource != nil {
			for _, item := range role.Edges.Resource {
				if item.Type == "api" && item.Value == siteMessageManageApiGroup {
					hasGroup = true
					break
				}
			}
		}
		if shouldHave == hasGroup {
			continue
		}

		nextResourceIDs := make([]string, 0)
		if role.Edges.Resource != nil {
			for _, item := range role.Edges.Resource {
				if item.Type == "api" && item.Value == siteMessageManageApiGroup {
					continue
				}
				nextResourceIDs = append(nextResourceIDs, item.ID)
			}
		}
		if shouldHave {
			nextResourceIDs = append(nextResourceIDs, resourceID)
		}

		req := &pb.RoleListItem{
			Id:             strconv.FormatInt(role.ID, 10),
			Name:           role.Name,
			Value:          role.Value,
			Status:         boolToRoleStatus(role.Status),
			Remark:         role.Desc,
			Permissions:    role.Menus,
			ApiPermissions: nextResourceIDs,
		}
		if err := uc.UpdateRole(ctx, req); err != nil {
			return err
		}
		needsReload = true
	}

	if needsReload {
		return uc.auth.ReLoadPolicy()
	}
	return nil
}

func (uc *BaseUsecase) ensureSiteMessageManageApiResource(ctx context.Context) (string, error) {
	reply, _, err := uc.repo.GetResourceList(ctx, &pb.GetResourcePageParams{
		CurrentPage: 1,
		PageSize:    200,
		Type:        "api",
		Value:       siteMessageManageApiGroup,
		Method:      "(GET|POST|DELETE)",
	})
	if err != nil {
		return "", err
	}
	if len(reply) > 0 {
		return reply[0].ID, nil
	}

	item, err := uc.repo.AddResource(ctx, &ent.Resource{
		Name:        "站内信管理接口",
		Type:        "api",
		Value:       siteMessageManageApiGroup,
		Method:      "(GET|POST|DELETE)",
		Description: "站内信管理页面相关接口权限",
	})
	if err != nil {
		return "", err
	}
	return item.ID, nil
}

func boolToRoleStatus(value bool) int32 {
	if value {
		return 1
	}
	return 0
}

// Login 登陆，存在返回Id
func (uc *BaseUsecase) Login(ctx context.Context, req *pb.LoginRequest) (string, error) {
	return uc.repo.Login(ctx, req)
}

// GenerateToken 生成Token
func (uc *BaseUsecase) GenerateToken(ctx context.Context, uid, key string, session ...string) (*pb.LoginReply, error) {
	now := time.Now()

	sessionId := tools.MD5(uuid.NewString())

	if session != nil && len(session) > 0 {
		sessionId = session[0]
	}

	// 生成accessToken
	claims := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, jwtv5.MapClaims{
		"user_id":    uid,
		"sub":        uid,
		"aud":        "login",
		"exp":        now.Add(30 * time.Minute).Unix(), // 过期时间（30分钟后过期）
		"nbf":        now.Unix(),                       // 生效时间
		"iat":        now.Unix(),                       // 颁发时间
		"session_id": sessionId,
	})
	accessToken, err := claims.SignedString([]byte(key))
	if err != nil {
		return nil, errors.New("")
	}

	claims.SignedString([]byte(key))

	// 生成refreshToken，提前5分钟生效
	claims = jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, jwtv5.MapClaims{
		"user_id": uid,
		"sub":     uid,
		"aud":     "refresh",
		"exp":     now.Add(60 * time.Minute).Unix(), // 过期时间（60分钟后过期）
		"nbf":     now.Add(25 * time.Minute).Unix(), // 生效时间（accessToken过期前5分钟才能生效）
		"iat":     now.Unix(),                       // 颁发时间
		// 这里需要配合缓存，暂时没写
		"jti":        uuid.New().String(), // 唯一标识符，主要用来作为一次性 token，从而回避重放（replay）攻击
		"session_id": sessionId,
	})
	refreshToken, err := claims.SignedString([]byte(key))
	if err != nil {
		return nil, errors.New("")
	}

	return &pb.LoginReply{
		UserId:       uid,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		SessionID:    sessionId,
	}, nil
}

// GetUserInfo 获取用户信息
func (uc *BaseUsecase) GetUserInfo(ctx context.Context, uuidString string) (*ent.User, error) {
	uid, err := uuid.Parse(uuidString)
	if err != nil {
		fmt.Println(err)
		uc.log.Debug("string to uuid err")
		return nil, err
	}
	return uc.repo.FindUserByID(ctx, &uid)
}

func (uc *BaseUsecase) CreateMenuTree(menuList []*ent.Menu) []*pb.SysMenuListItem {
	items := make([]*pb.SysMenuListItem, 0)
	for _, menu := range menuList {
		if menu.Pid == 0 {
			items = append(items, entMenuToMenu(menu))
			continue
		}

		//key := uc.BuildMenuTree(&reqs.MenuList, menu)
		key := uc.BuildMenuTree1(&items, menu)
		if !key {
			// 如果菜单不属于任何父级，则将其加入顶层列表
			items = append(items, entMenuToMenu(menu))
		}
	}
	return items
}

// CreateRouteMenuTree 创建菜单树
func (uc *BaseUsecase) CreateRouteMenuTree(ctx context.Context) (*pb.GetSysMenuListReply, error) {
	res := &pb.GetSysMenuListReply{Items: []*pb.SysMenuListItem{}}
	menuList, err := uc.repo.GetMenuList(ctx)
	if err != nil {
		return nil, err
	}

	var menus []int32

	uid := tools.GetUserId(ctx)
	user, err := uc.GetUserInfo(ctx, uid)
	if err != nil {
		return nil, err
	}

	// 获取用户本身所在域的角色
	roles, err := uc.repo.GetRolesFromUser(ctx, user)
	if err != nil {
		return nil, err
	}
	// 取并集
	for _, role := range roles {
		// 单独判断root角色权限
		if role.Value == "root" {
			for _, menu := range menuList {
				menus = append(menus, int32(menu.ID))
			}
			break
		}
		menus = append(menus, role.Menus...)
	}

	items := make([]*ent.Menu, 0)

	for _, menu := range menuList {
		if !menu.Status {
			continue
		}
		for _, item := range menus {
			if int64(item) == menu.ID {
				items = append(items, menu)

				//for _, menu := range menuList {
				//	if menu.Pid == 0 {
				//		res.Items = append(res.Items, menuToRoute(menu))
				//		continue
				//	}
				//
				//	key := uc.BuildMenuTree(&res.Items, menu)
				//	//key := uc.BuildMenuTree1(&items, menu)
				//	if !key {
				//		// 如果菜单不属于任何父级，则将其加入顶层列表
				//		res.Items = append(res.Items, menuToRoute(menu))
				//	}
				//}

			}
		}
	}

	res.Items = uc.CreateMenuTree(items)
	normalizeRelativeActivePaths(res.Items, "")

	return res, err
}

// normalizeRelativeActivePaths 将历史菜单中保存的相对 activePath 解析为前端路由的绝对路径。
// 例如 /demos 下的菜单保存 activePath=antd 时，返回给前端的路由应使用 /demos/antd，
// 否则侧边栏会拿相对路径与完整菜单路径比较，导致菜单无法高亮。
func normalizeRelativeActivePaths(items []*pb.SysMenuListItem, parentPath string) {
	for _, item := range items {
		if item == nil {
			continue
		}

		path := joinRoutePath(parentPath, item.GetPath())
		if item.Meta != nil && item.Meta.ActivePath != nil {
			activePath := *item.Meta.ActivePath
			if activePath != "" && !strings.HasPrefix(activePath, "/") {
				item.Meta.ActivePath = &path
			}
		}

		normalizeRelativeActivePaths(item.Children, path)
	}
}

func joinRoutePath(parentPath, path string) string {
	if path == "" {
		return parentPath
	}
	if strings.HasPrefix(path, "/") {
		return path
	}
	if parentPath == "" {
		return "/" + path
	}
	return strings.TrimRight(parentPath, "/") + "/" + strings.TrimLeft(path, "/")
}

// BuildMenuTree1 构造菜单树
func (uc *BaseUsecase) BuildMenuTree1(menuList *[]*pb.SysMenuListItem, menu *ent.Menu) bool {
	for _, item := range *menuList {
		if item.Children != nil {
			key := uc.BuildMenuTree1(&item.Children, menu)
			if key {
				return key
			}
		}
		if item.Id == menu.Pid {
			if item.Children == nil {
				item.Children = []*pb.SysMenuListItem{}
			}
			item.Children = append(item.Children, entMenuToMenu(menu))
			return true
		}
	}
	return false
}

func entMenuToMenu(menu *ent.Menu) *pb.SysMenuListItem {
	RouteItem := pb.SysMenuListItem{Meta: &pb.Meta{}}
	copier.Copy(&RouteItem, menu)
	RouteItem.Id = menu.ID
	RouteItem.Pid = menu.Pid
	//RouteItem.Status = func(status bool) int64 {
	//	if status {
	//		tmp := int64(1)
	//		return tmp
	//	} else {
	//		tmp := int64(0)
	//		return tmp
	//	}
	//}(menu.Status)

	tmpStatus := int32(0)
	if menu.Status {
		tmpStatus = 1
	}
	RouteItem.Status = &tmpStatus

	maxNumOfOpenTab := int64(menu.MaxNumOfOpenTab)

	RouteItem.Meta.Title = menu.Title
	RouteItem.Meta.Icon = menu.Icon
	RouteItem.Meta.Order = int64(menu.Order)
	RouteItem.Meta.Link = &menu.Link
	RouteItem.Meta.IframeSrc = &menu.IframeSrc
	RouteItem.Meta.IgnoreAccess = menu.IgnoreAccess
	RouteItem.Meta.KeepAlive = &menu.Keepalive
	RouteItem.Meta.ActivePath = &menu.ActivePath
	RouteItem.Meta.MaxNumOfOpenTab = &maxNumOfOpenTab
	RouteItem.Meta.HideInMenu = &menu.HideInMenu
	RouteItem.Meta.HideInTab = &menu.HideInTab
	RouteItem.Meta.HideInBreadcrumb = &menu.HideInBreadcrumb
	RouteItem.Meta.HideChildrenInMenu = &menu.HideChildrenInMenu

	RouteItem.Meta.Authority = strings.Split(menu.Authority, ",")

	return &RouteItem
}

func menuToEntMenu(menu *pb.SysMenuListItem) *ent.Menu {

	ptrToStr := func(ptr *string) string {
		if ptr == nil {
			return ""
		} else {
			return *ptr
		}
	}
	ptrToBool := func(ptr *bool) bool {
		if ptr == nil {
			return false
		} else {
			return *ptr
		}
	}
	ptrToInt := func(ptr *int64) int64 {
		if ptr == nil {
			return 0
		} else {
			return *ptr
		}
	}

	RouteItem := ent.Menu{}
	copier.Copy(&RouteItem, menu)
	RouteItem.ID = menu.Id
	RouteItem.Pid = menu.Pid
	RouteItem.Status = func(status *int32) bool {
		if *status == 1 {
			return true
		} else {
			return false
		}
	}(menu.Status)

	RouteItem.Title = menu.Meta.Title
	RouteItem.Icon = menu.Meta.Icon
	RouteItem.Order = int32(menu.Meta.Order)
	RouteItem.Link = ptrToStr(menu.Meta.Link)
	RouteItem.IframeSrc = ptrToStr(menu.Meta.IframeSrc)
	RouteItem.IgnoreAccess = menu.Meta.IgnoreAccess
	RouteItem.Keepalive = ptrToBool(menu.Meta.KeepAlive)
	RouteItem.ActivePath = ptrToStr(menu.Meta.ActivePath)
	RouteItem.MaxNumOfOpenTab = int16(ptrToInt(menu.Meta.MaxNumOfOpenTab))
	RouteItem.HideInMenu = ptrToBool(menu.Meta.HideInMenu)
	RouteItem.HideInTab = ptrToBool(menu.Meta.HideInTab)
	RouteItem.HideInBreadcrumb = ptrToBool(menu.Meta.HideInBreadcrumb)
	RouteItem.HideChildrenInMenu = ptrToBool(menu.Meta.HideChildrenInMenu)

	RouteItem.Authority = strings.Join(menu.Meta.Authority, ",")

	return &RouteItem
}

// BuildMenuTree 构造菜单树
func (uc *BaseUsecase) BuildMenuTree(menuList *[]*pb.RouteItem, menu *ent.Menu) bool {
	for _, item := range *menuList {
		if item.Children != nil {
			key := uc.BuildMenuTree(&item.Children, menu)
			if key {
				return key
			}
		}
		if item.Id == menu.Pid {
			if item.Children == nil {
				item.Children = []*pb.RouteItem{}
			}
			item.Children = append(item.Children, menuToRoute(menu))
			return true
		}
	}
	return false
}

func menuToRoute(menu *ent.Menu) *pb.RouteItem {
	RouteItem := pb.RouteItem{Meta: &pb.RouteMeta{}}
	copier.Copy(&RouteItem, menu)
	RouteItem.Id = menu.ID
	RouteItem.Pid = menu.Pid

	RouteItem.Meta.Title = menu.Title
	RouteItem.Meta.Icon = menu.Icon
	RouteItem.Meta.Order = int64(menu.Order)
	RouteItem.Meta.Link = menu.Link
	RouteItem.Meta.IframeSrc = menu.IframeSrc
	RouteItem.Meta.IgnoreAccess = menu.IgnoreAccess
	RouteItem.Meta.KeepAlive = menu.Keepalive
	RouteItem.Meta.ActivePath = menu.ActivePath
	RouteItem.Meta.MaxNumOfOpenTab = int64(menu.MaxNumOfOpenTab)
	RouteItem.Meta.HideInMenu = menu.HideInMenu
	RouteItem.Meta.HideInTab = menu.HideInTab
	RouteItem.Meta.HideInBreadcrumb = menu.HideInBreadcrumb
	RouteItem.Meta.HideChildrenInMenu = menu.HideChildrenInMenu

	RouteItem.Meta.Authority = strings.Split(menu.Authority, ",")

	return &RouteItem
}

//////////////////////////////////////////////////////////////////

// CreateDeptTree 创建部门
func (uc *BaseUsecase) CreateDeptTree(ctx context.Context) (*pb.GetDeptListReply, error) {
	reqs := &pb.GetDeptListReply{Items: []*pb.DeptListItem{}}
	var deptList []*ent.Dept

	deptList, err := uc.repo.GetDeptList(ctx)
	if err != nil {
		return nil, err
	}
	reqs.Total = int64(len(deptList))

	var deptForest []*Node
	for _, dept := range deptList {
		if dept.ID == 0 {
			continue
		}
		uc.BuildDeptTree(&deptForest, dept, true)
	}
	reqs.Items = ToDeptTree(deptForest, "")

	return reqs, err
}

type Node struct {
	Id       int64
	Pid      int64
	Value    interface{}
	Children []*Node
}

func deptToNode(value *ent.Dept) (node *Node) {
	return &Node{
		Id:       value.ID,
		Pid:      value.Pid,
		Value:    value,
		Children: nil,
	}
}

// BuildDeptTree 构造部门树
func (uc *BaseUsecase) BuildDeptTree(forest *[]*Node, dept *ent.Dept, top bool) bool {
	//if !dept.Status {
	//	return
	//}
	if dept.Pid == 0 {
		*forest = append(*forest, deptToNode(dept))
		return true
	}

	for _, item := range *forest {
		if item.Id == dept.Pid {
			if item.Children == nil {
				item.Children = []*Node{}
			}
			item.Children = append(item.Children, deptToNode(dept))
			return true
		}

		if item.Children != nil {
			key := uc.BuildDeptTree(&item.Children, dept, false)
			if key {
				return true
			}
		}
	}

	if top {
		// 如果部门不属于任何父级，则将其加入顶层列表
		*forest = append(*forest, deptToNode(dept))
		return true
	}
	return false
}

func ToDeptTree(forest []*Node, strPid string) []*pb.DeptListItem {
	var items []*pb.DeptListItem
	for _, item := range forest {
		//id := func() string {
		//	if strPid == "" {
		//		return strconv.FormatInt(item.Id, 10)
		//	} else {
		//		return strPid + "-" + strconv.FormatInt(item.Id, 10)
		//	}
		//}()
		id := strconv.FormatInt(item.Id, 10)
		items = append(items, &pb.DeptListItem{
			Id:      id,
			Pid:     strPid,
			Name:    item.Value.(*ent.Dept).Name,
			OrderNo: item.Value.(*ent.Dept).Sort,
			Remark:  item.Value.(*ent.Dept).Desc,
			Status: func() int32 {
				if item.Value.(*ent.Dept).Status {
					return 1
				} else {
					return 0
				}
			}(),
			CreateTime: item.Value.(*ent.Dept).CreateTime.Format(time.DateTime),
			Children: func() []*pb.DeptListItem {
				if item.Children == nil {
					return nil
				} else {
					// var deptList []*pb.DeptListItem
					return ToDeptTree(item.Children, id)
					// return deptList
				}
			}(),
		})
	}

	return items
}

// AddDept 添加部门
func (uc *BaseUsecase) AddDept(ctx context.Context, req *pb.DeptListItem) error {
	dept, err := uc.repo.AddDept(ctx, req)
	if err != nil {
		return err
	}

	// #添加了新的域
	if dept.Dom == 1 {
	}

	return nil
}

// DelDept 删除部门
func (uc *BaseUsecase) DelDept(ctx context.Context, deptId string) error {
	// 转移用户所属部门，转移用户所属域（删除域）
	id, err := tools.DeptStrSplitToInt(deptId)
	if err != nil {
		return err
	}

	dept, err := uc.repo.GetDeptById(ctx, id)
	if err != nil {
		return err
	}

	var childrenList []*ent.Dept
LOOP:
	childrenList, err = uc.repo.GetDeptLeafsChildren(ctx, id)
	if err != nil {
		return err
	}
	if len(childrenList) > 0 {
		for _, children := range childrenList {
			err := uc.DelDeptLink(ctx, children)
			if err != nil {
				return err
			}
			uc.repo.DelDept(ctx, children.ID)
		}
		goto LOOP
	}

	uc.DelDeptLink(ctx, dept)
	return uc.repo.DelDept(ctx, id)
}

// DelDeptLink 删除部门关联
func (uc *BaseUsecase) DelDeptLink(ctx context.Context, dept *ent.Dept) error {

	//deptId := dept.ID
	//// 刪除部门下的角色
	//roles, err := uc.repo.GetRolesByDept(ctx, deptId)
	//if err != nil {
	//	return err
	//}
	//for _, role := range roles {
	//	err := uc.DelRole(ctx, strconv.FormatInt(role.ID, 10))
	//	if err != nil {
	//		return err
	//	}
	//}
	//
	//// 转移部门下的用户(如果在域的部门下，转移到域，如果在域，转移到默认域)
	//users, err := uc.repo.GetUsersByDept(ctx, deptId)
	//if err != nil {
	//	return err
	//}
	//for _, user := range users {
	//	// 如果在域的部门下，转移到域，如果在域，转移到默认域
	//	if dept.Dom == 1 {
	//		// 转移到其他域，没有的话就转移到默认域
	//		depts, err := user.QueryDept().All(ctx)
	//		if err != nil {
	//			return err
	//		}
	//		for _, dept := range depts {
	//			if dept.ID != user.Dom && dept.Dom != user.Dom {
	//				if dept.Dom > 1 {
	//					user.Dom = dept.Dom
	//				} else if dept.Dom == 1 {
	//					user.Dom = dept.ID
	//				} else if dept.Dom == 0 {
	//					user.Dom = 0
	//				}
	//				break
	//			}
	//		}
	//		if user.Dom == dept.ID {
	//			user.Dom = 0
	//		}
	//	}
	//	// 部门关系转移
	//	if dept.Dom > 1 {
	//		user.Update().AddDeptIDs(user.Dom).Save(ctx)
	//	} else if dept.Dom == 1 {
	//		// #删除部门权限
	//		uc.auth.DelDom(strconv.FormatInt(dept.ID, 10))
	//		if user.Dom != 0 {
	//			user.Update().SetDom(user.Dom).AddDeptIDs(user.Dom).Save(ctx)
	//		} else {
	//			user.Update().AddDeptIDs(user.Dom).Save(ctx)
	//		}
	//	}
	//}
	return nil
}

// UpdateDept 更新部门
func (uc *BaseUsecase) UpdateDept(ctx context.Context, req *pb.DeptListItem) error {
	// #修改上级部门，权限变化
	deptId, err := tools.DeptStrSplitToInt(req.Id)
	if err != nil {
		return err
	}
	_, err = uc.repo.UpdateDept(ctx, deptId, req)
	if err != nil {
		return err
	}
	return nil
}

///////////////////////////////////////////////////////////// 系统角色管理

// GetAllRoleList 获取角色列表
func (uc *BaseUsecase) GetAllRoleList(ctx context.Context, req *pb.RolePageParams) (*pb.GetRoleListByPageReply, error) {
	// 获取某个域的角色
	res := &pb.GetRoleListByPageReply{Items: []*pb.RoleListItem{}}

	// # 权限验证

	roleList, err := uc.repo.GetAllRoleList(ctx, req)
	if err != nil {
		return nil, err
	}
	res.Total = int64(len(roleList))
	for i, item := range roleList {
		id := strconv.FormatInt(item.ID, 10)
		res.Items = append(res.Items, &pb.RoleListItem{
			Id:    id,
			Name:  item.Name,
			Value: item.Value,
			Status: func() int32 {
				if item.Status {
					return 1
				} else {
					return 0
				}
			}(),
			OrderNo:     strconv.Itoa(i),
			CreateTime:  item.CreateTime.Format(time.DateTime),
			Remark:      item.Desc,
			Permissions: item.Menus,
			ApiPermissions: func(item *ent.Role) []string {
				tmp := make([]string, 0)
				if item.Edges.Resource != nil {
					for _, resource := range item.Edges.Resource {
						if resource.Type == "api" {
							tmp = append(tmp, resource.ID)
						}
					}
				}
				return tmp
			}(item),
		})
	}

	return res, nil
}

// AddRole 添加角色
func (uc *BaseUsecase) AddRole(ctx context.Context, req *pb.RoleListItem) error {
	permissions, err := uc.normalizeSiteMessageMenuPermissions(ctx, req.Value, req.Permissions)
	if err != nil {
		return err
	}
	req.Permissions = permissions

	role, err := uc.repo.AddRole(ctx, req)
	if err != nil {
		return err
	}

	rulesMap, err := uc.roleCasbinRules(ctx, role)
	if err != nil {
		return err
	}
	uc.auth.SyncRolePolicies(role.Value, rulesMap)

	return nil
}

// roleCasbinRules 汇总角色关联的 API 接口和资源组，生成 Casbin 授权规则。
func (uc *BaseUsecase) roleCasbinRules(ctx context.Context, role *ent.Role) (map[string][][]string, error) {
	rulesMap := map[string][][]string{}
	seen := map[string]struct{}{}
	addRule := func(typeStr, value, method string) {
		key := typeStr + "\x00" + value + "\x00" + method
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		rulesMap[typeStr] = append(rulesMap[typeStr], []string{
			"role:" + role.Value,
			typeStr + ":" + value,
			method,
		})
	}
	apis, err := role.QueryAPI().All(ctx)
	if err != nil {
		return nil, err
	}
	for _, api := range apis {
		addRule("api", api.ResourcesGroup, api.Method)
	}
	resources, err := role.QueryResource().All(ctx)
	if err != nil {
		return nil, err
	}
	for _, resource := range resources {
		addRule(resource.Type, resource.Value, resource.Method)
	}
	return rulesMap, nil
}

// DelRole 删除角色
func (uc *BaseUsecase) DelRole(ctx context.Context, roleId string) error {
	id, _ := strconv.ParseInt(roleId, 10, 32)

	role, err := uc.repo.GetRole(ctx, id)
	if err != nil {
		return err
	}

	err = uc.repo.DelRole(ctx, id)
	if err != nil {
		return err
	}

	// 更新casbin权限
	uc.auth.DelRole(role.Value)

	return nil
}

// UpdateRole 更新角色
func (uc *BaseUsecase) UpdateRole(ctx context.Context, req *pb.RoleListItem) error {
	permissions, err := uc.normalizeSiteMessageMenuPermissions(ctx, req.Value, req.Permissions)
	if err != nil {
		return err
	}
	req.Permissions = permissions

	roleId, err := strconv.ParseInt(req.Id, 10, 32)
	if err != nil {
		return err
	}

	oldRole, err := uc.repo.GetRole(ctx, roleId)
	if err != nil {
		return err
	}
	//oldAllResource, err := oldRole.QueryResource().All(ctx)
	//if err != nil {
	//	return err
	//}

	newRole, err := uc.repo.UpdateRole(ctx, roleId, req)
	if err != nil {
		return err
	}

	// 更新casbin权限：角色值变化时先迁移 g/p/p2 中的旧角色名
	if oldRole.Value != newRole.Value {
		uc.auth.UpdateRole(oldRole.Value, newRole.Value)
	}

	// 按新角色关联的资源差量对齐，避免先删后加造成的权限空窗
	rulesMap, err := uc.roleCasbinRules(ctx, newRole)
	if err != nil {
		return err
	}
	uc.auth.SyncRolePolicies(newRole.Value, rulesMap)

	return nil
}

///////////////////////////////////////////////////////////// 系统菜单管理

// GetSysMenuList 获取菜单（非路由树）(系统菜单管理)
func (uc *BaseUsecase) GetSysMenuList(ctx context.Context) (*pb.GetSysMenuListReply, error) {
	res := &pb.GetSysMenuListReply{
		Items: make([]*pb.SysMenuListItem, 0),
	}
	menuList, err := uc.repo.GetMenuList(ctx)
	if err != nil {
		return nil, err
	}
	res.Items = uc.CreateMenuTree(menuList)
	return res, nil
}

func ToMenuTree(forest []*pb.SysMenuListItem) []*pb.SysMenuListItem {
	var items []*pb.SysMenuListItem
	for _, item := range forest {
		items = append(items, &pb.SysMenuListItem{
			Id:        item.Id,
			Component: item.Component,
			//Status: func() int64 {
			//	if item.Meta.HideInMenu {
			//		return 1
			//	} else {
			//		return 0
			//	}
			//}(),
			Status:   item.Status,
			AuthCode: "",
			Name:     item.Name,
			Path:     item.Path,
			Pid:      item.Pid,
			Redirect: nil,
			Type:     item.Type,
			Meta: &pb.Meta{
				Order:              item.Meta.Order,
				Icon:               item.Meta.Icon,
				Title:              item.Meta.Title,
				ActiveIcon:         nil,
				ActivePath:         item.Meta.ActivePath,
				AffixTab:           nil,
				AffixTabOrder:      nil,
				Badge:              nil,
				BadgeType:          nil,
				BadgeVariants:      nil,
				HideChildrenInMenu: nil,
				HideInBreadcrumb:   nil,
				HideInMenu:         nil,
				HideInTab:          nil,
				IframeSrc:          nil,
				Link:               nil,
				KeepAlive:          nil,
				MaxNumOfOpenTab:    nil,
				NoBasicLayout:      nil,
				OpenInNewWindow:    nil,
			},
			Children: func() []*pb.SysMenuListItem {
				if item.Children == nil {
					return nil
				} else {
					return ToMenuTree(item.Children)
				}
			}(),
			CreateTime: "",
		})
	}

	return items
}

func (uc *BaseUsecase) IsMenuNameExists(ctx context.Context, req *pb.IsMenuNameExistsRequest) (bool, error) {
	menuList, err := uc.repo.GetMenuList(ctx)
	if err != nil {
		return false, err
	}
	for _, menu := range menuList {
		if req.Name == menu.Name && menu.ID != req.Id {
			return true, nil
		}
	}
	return false, nil
}
func (uc *BaseUsecase) IsMenuPathExists(ctx context.Context, req *pb.IsMenuPathExistsRequest) (bool, error) {
	menuList, err := uc.repo.GetMenuList(ctx)
	if err != nil {
		return false, err
	}
	for _, menu := range menuList {
		if req.Path == menu.Path && menu.ID != req.Id {
			return true, nil
		}
	}
	return false, nil
}
func (uc *BaseUsecase) CreateMenu(ctx context.Context, req *pb.SysMenuListItem) (*emptypb.Empty, error) {
	menu := menuToEntMenu(req)
	_, err := uc.repo.CreateMenu(ctx, menu)
	return nil, err
}
func (uc *BaseUsecase) UpdateMenu(ctx context.Context, req *pb.SysMenuListItem) (*emptypb.Empty, error) {
	_, err := uc.repo.UpdateMenu(ctx, req.Id, menuToEntMenu(req))
	return nil, err
}
func (uc *BaseUsecase) DeleteMenu(ctx context.Context, req *pb.DeleteMenuRequest) (*emptypb.Empty, error) {
	err := uc.repo.DeleteMenu(ctx, req.Id)
	return nil, err
}

///////////////////////////////////////////////////////////// 系统用户管理

// GetUserList 获取账户列表 (系统用户管理)
func (uc *BaseUsecase) GetUserList(ctx context.Context, req *pb.GetUserParams) (*pb.GetUserListReply, error) {
	deptId, _ := tools.DeptStrSplitToInt(req.DeptId)

	userList, count, err := uc.repo.GetUserList(ctx, deptId, req)
	if err != nil {
		return nil, err
	}
	return &pb.GetUserListReply{
		Total: count,
		Items: func() []*pb.UserListItem {
			var items []*pb.UserListItem
			for _, user := range userList {
				var extension pb.UserExtension
				// 解析JSON字符串并填充结构体
				email := ""
				err := json.Unmarshal([]byte(user.Extension), &extension)
				if err != nil {
					fmt.Println("解析错误：", err)
				}
				email = extension.Email

				role := 0
				if user.Edges.Roles != nil {
					if len(user.Edges.Roles) > 0 {
						role = int(user.Edges.Roles[0].ID)
					}
				}

				items = append(items, &pb.UserListItem{
					Id:         user.ID.String(),
					Username:   user.Username,
					Avatar:     user.Avatar,
					Email:      email,
					Nickname:   user.Nickname,
					Remark:     user.Desc,
					Status:     int32(user.Status),
					Role:       int64(role),
					CreateTime: user.CreateTime.Format(time.DateTime),
				})
			}
			return items
		}(),
	}, nil
}

// AddUser 新增用户
func (uc *BaseUsecase) AddUser(ctx context.Context, req *pb.UserListItem) (*pb.UserListItem, error) {
	// 往数据库添加用户
	user, err := uc.repo.AddUser(ctx, req)
	if err != nil {
		return nil, err
	}

	roleList, err := user.QueryRoles().All(ctx)
	if err != nil {
		return nil, err
	}
	// 更新 casbin 权限：新用户没有历史规则，差量对齐同样适用；未分配角色时兜底 default。
	var roles []string
	for _, role := range roleList {
		roles = append(roles, role.Value)
	}
	if len(roles) == 0 {
		roles = append(roles, "default")
	}
	uc.auth.SyncUserRoles(user.ID.String(), roles)

	return &pb.UserListItem{
		Id:         user.ID.String(),
		Username:   user.Username,
		Email:      user.Extension,
		Nickname:   user.Nickname,
		Remark:     user.Desc,
		Status:     int32(user.Status),
		CreateTime: user.CreateTime.Format(time.DateTime),
	}, nil
}

// UpdateUser 更新用户
func (uc *BaseUsecase) UpdateUser(ctx context.Context, req *pb.UserListItem) error {
	uid, _ := uuid.Parse(req.Id)
	user, err := uc.repo.UpdateUser(ctx, &uid, req)
	if err != nil {
		return err
	}
	roleList, err := user.QueryRoles().All(ctx)
	if err != nil {
		return err
	}
	// 差量对齐 casbin 角色关系：只补缺失、只删多余，避免用户零角色窗口。
	var roles []string
	for _, role := range roleList {
		roles = append(roles, role.Value)
	}
	if len(roles) == 0 {
		roles = append(roles, "default")
	}
	uc.auth.SyncUserRoles(uid.String(), roles)
	return nil
}

// DelUser 删除用户
func (uc *BaseUsecase) DelUser(ctx context.Context, uuidString string) error {
	uid, err := uuid.Parse(uuidString)
	if err != nil {
		uc.log.Debug("string to uid err")
		return err
	}

	err = uc.repo.DeleteByID(ctx, &uid)
	if err != nil {
		return err
	}
	// 删除用户
	uc.auth.DelUser(uuidString)
	return nil
}

// IsUserExist 检查用户是否存在，存在返回Id
func (uc *BaseUsecase) IsUserExist(ctx context.Context, req *pb.IsUserExistsRequest) (bool, error) {
	user, err := uc.repo.IsUserExistsByUserName(ctx, req)
	if err != nil {
		return true, err
	}
	if user != nil {
		if req.Id != user.ID.String() {
			return true, nil
		}
	}
	return false, nil
}

/////////////////////////////////////////////////////////////

// ChangePassword 修改密码
func (uc *BaseUsecase) ChangePassword(ctx context.Context, uuidString, passwordOld, passwordNew string) error {
	uid, err := uuid.Parse(uuidString)
	if err != nil {
		uc.log.Debug("string to uuid err")
		return err
	}
	return uc.repo.ChangePassword(ctx, &uid, passwordOld, passwordNew)
}

//// GetDom 获取当前用户所在的域
//func (uc *BaseUsecase) GetDom(ctx context.Context) int64 {
//	user, err := uc.GetUserInfo(ctx, tools.GetUserId(ctx))
//	if err != nil {
//		return 0
//	}
//	return user.Dom
//}

////////////////////////////////////////////////////////////////////

func (uc *BaseUsecase) GetApiList(ctx context.Context, req *pb.GetApiPageParams) (*pb.GetApiListByPageReply, error) {
	res := &pb.GetApiListByPageReply{
		Items: []*pb.ApiListItem{},
	}
	list, count, err := uc.repo.GetApiList(ctx, req)
	if err != nil {
		return nil, err
	}
	for _, api := range list {
		tmp := &pb.ApiListItem{}
		copier.Copy(tmp, api)

		res.Items = append(res.Items, tmp)
	}
	res.Total = count
	return res, nil
}

func (uc *BaseUsecase) AddApi(ctx context.Context, req *pb.ApiListItem) (*pb.ApiListItem, error) {
	api := &ent.ApiResources{}
	copier.Copy(api, req)
	entApi, err := uc.repo.AddApi(ctx, api)
	if err != nil {
		return nil, err
	}

	// 更新casbin权限
	uc.auth.AddApiToGroup(entApi.Path, entApi.ResourcesGroup)
	return nil, nil
}

func (uc *BaseUsecase) UpdateApi(ctx context.Context, req *pb.ApiListItem) (*pb.ApiListItem, error) {
	oldApi, err := uc.repo.GetApi(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	api := &ent.ApiResources{}
	copier.Copy(api, req)
	newApi, err := uc.repo.UpdateApi(ctx, api)
	if err != nil {
		return nil, err
	}

	// 更新casbin权限
	uc.auth.UpdateApiToGroup([]string{oldApi.Path, oldApi.ResourcesGroup}, []string{newApi.Path, newApi.ResourcesGroup})

	return &pb.ApiListItem{}, nil
}

func (uc *BaseUsecase) DelApi(ctx context.Context, req *pb.DeleteApi) error {
	api, err := uc.repo.GetApi(ctx, req.Id)
	if err != nil {
		return err
	}
	err = uc.repo.DelApi(ctx, req.Id)
	if err != nil {
		return err
	}

	// 更新casbin权限
	uc.auth.DelApiToGroup(api.Path, api.ResourcesGroup)

	return nil
}

func (uc *BaseUsecase) GetResourceList(ctx context.Context, req *pb.GetResourcePageParams) (*pb.GetResourceListByPageReply, error) {
	res := &pb.GetResourceListByPageReply{
		Items: []*pb.ResourceListItem{},
	}
	list, count, err := uc.repo.GetResourceList(ctx, req)
	if err != nil {
		return nil, err
	}
	for _, api := range list {
		tmp := &pb.ResourceListItem{}
		copier.Copy(tmp, api)

		res.Items = append(res.Items, tmp)
	}
	res.Total = count
	return res, nil
}

func (uc *BaseUsecase) AddResource(ctx context.Context, req *pb.ResourceListItem) (*pb.ResourceListItem, error) {
	api := &ent.Resource{}
	copier.Copy(api, req)
	_, err := uc.repo.AddResource(ctx, api)
	if err != nil {
		return nil, err
	}

	// 添加资源，资源无所属关系，不需要修改casbin权限
	return nil, nil
}

func (uc *BaseUsecase) UpdateResource(ctx context.Context, req *pb.ResourceListItem) (*pb.ResourceListItem, error) {
	data := &ent.Resource{}
	copier.Copy(data, req)
	_, err := uc.repo.UpdateResource(ctx, data)
	if err != nil {
		return nil, err
	}

	//uc.auth.UpdateDataPolicy([]string{}, []string{})

	return &pb.ResourceListItem{}, nil
}

func (uc *BaseUsecase) DelResource(ctx context.Context, req *pb.DeleteResource) error {
	data, err := uc.repo.GetResource(ctx, req.Id)
	if err != nil {
		return err
	}

	err = uc.repo.DelResource(ctx, req.Id)
	if err != nil {
		return err
	}

	// 更新casbin权限
	uc.auth.DelDataPolicy(data.Type, data.Value, data.Method)
	return nil
}

func (uc *BaseUsecase) GetSysLogList(ctx context.Context, req *pb.GetSysLogListParams) (*pb.GetSysLogListReply, error) {
	res := &pb.GetSysLogListReply{
		Items: make([]*pb.SysLogItem, 0),
	}
	list, count, err := uc.repo.GetSysLogList(ctx, req)
	if err != nil {
		return nil, err
	}
	res.Total = count
	for _, info := range list {
		tmp := &pb.SysLogItem{}
		copier.Copy(tmp, info)
		tmp.RequestTime = info.RequestTime.Format(time.DateTime)

		res.Items = append(res.Items, tmp)
	}
	return res, nil
}

func (uc *BaseUsecase) GetSysLogInfo(ctx context.Context, req *pb.GetSysLogInfoParams) (*pb.GetSysLogInfoReply, error) {
	res := &pb.GetSysLogInfoReply{}
	info, err := uc.repo.GetSysLogInfo(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	copier.Copy(res, info)
	res.RequestTime = info.RequestTime.Format(time.DateTime)
	res.CreateTime = info.CreateTime.Format(time.DateTime)
	return res, nil
}

func (uc *BaseUsecase) GetMySiteMessageList(ctx context.Context, req *pb.GetMySiteMessageListParams) (*pb.GetMySiteMessageListReply, error) {
	if err := uc.promoteDueScheduledSiteMessages(ctx); err != nil {
		return nil, err
	}
	items, total, err := uc.repo.GetMySiteMessageList(ctx, tools.GetUserId(ctx), req)
	if err != nil {
		return nil, err
	}
	reply := &pb.GetMySiteMessageListReply{
		Items: make([]*pb.SiteMessageItem, 0, len(items)),
		Total: total,
	}
	for _, item := range items {
		readTime := ""
		if !item.Receipt.ReadTime.IsZero() {
			readTime = item.Receipt.ReadTime.Format(time.DateTime)
		}
		reply.Items = append(reply.Items, &pb.SiteMessageItem{
			Id:          item.Message.ID,
			Title:       item.Message.Title,
			Content:     item.Message.Content,
			Category:    item.Message.Category,
			IsRead:      item.Receipt.IsRead,
			Link:        item.Message.Link,
			SenderId:    item.Message.SenderID,
			SenderName:  item.Message.SenderName,
			CreatedTime: siteMessageInboxCreatedTime(item.Message),
			ReadTime:    readTime,
		})
	}
	return reply, nil
}

func (uc *BaseUsecase) GetMySiteMessageUnreadCount(ctx context.Context) (*pb.GetMySiteMessageUnreadCountReply, error) {
	if err := uc.promoteDueScheduledSiteMessages(ctx); err != nil {
		return nil, err
	}
	count, err := uc.repo.GetMySiteMessageUnreadCount(ctx, tools.GetUserId(ctx))
	if err != nil {
		return nil, err
	}
	return &pb.GetMySiteMessageUnreadCountReply{UnreadCount: count}, nil
}

func (uc *BaseUsecase) MarkSiteMessageRead(ctx context.Context, req *pb.MarkSiteMessageReadRequest) error {
	if req.MessageId == "" {
		return kerrors.BadRequest("BAD_REQUEST", "messageId is required")
	}
	return uc.repo.MarkSiteMessageRead(ctx, tools.GetUserId(ctx), req.MessageId)
}

func (uc *BaseUsecase) MarkSiteMessageUnread(ctx context.Context, req *pb.MarkSiteMessageReadRequest) error {
	if req.MessageId == "" {
		return kerrors.BadRequest("BAD_REQUEST", "messageId is required")
	}
	return uc.repo.MarkSiteMessageUnread(ctx, tools.GetUserId(ctx), req.MessageId)
}

func (uc *BaseUsecase) MarkAllSiteMessagesRead(ctx context.Context) (*pb.MarkAllSiteMessagesReadReply, error) {
	count, err := uc.repo.MarkAllSiteMessagesRead(ctx, tools.GetUserId(ctx))
	if err != nil {
		return nil, err
	}
	return &pb.MarkAllSiteMessagesReadReply{UpdatedCount: count}, nil
}

func (uc *BaseUsecase) GetPublishedSiteMessageList(ctx context.Context, req *pb.GetPublishedSiteMessageListParams) (*pb.GetPublishedSiteMessageListReply, error) {
	_, err := uc.ensureSiteMessageManageAccess(ctx)
	if err != nil {
		return nil, err
	}
	if err := uc.promoteDueScheduledSiteMessages(ctx); err != nil {
		return nil, err
	}
	req.Status = normalizeSiteMessageStatus(req.Status)
	items, total, err := uc.repo.GetPublishedSiteMessageList(ctx, req)
	if err != nil {
		return nil, err
	}
	reply := &pb.GetPublishedSiteMessageListReply{
		Items: make([]*pb.PublishedSiteMessageItem, 0, len(items)),
		Total: total,
	}
	for _, item := range items {
		reply.Items = append(reply.Items, &pb.PublishedSiteMessageItem{
			Id:                   item.ID,
			Title:                item.Title,
			Content:              item.Content,
			Category:             item.Category,
			ReceiverCount:        item.ReceiverCount,
			Link:                 item.Link,
			SenderId:             item.SenderID,
			SenderName:           item.SenderName,
			CreatedTime:          item.CreateTime.Format(time.DateTime),
			Status:               item.Status,
			ScheduledPublishTime: formatSiteMessageTime(item.ScheduledPublishTime),
			PublishedTime:        formatSiteMessageTime(item.PublishedTime),
			RecalledTime:         formatSiteMessageTime(item.RecalledTime),
			UpdatedTime:          item.UpdateTime.Format(time.DateTime),
		})
	}
	return reply, nil
}

func (uc *BaseUsecase) CreateSiteMessage(ctx context.Context, req *pb.CreateSiteMessageRequest) (*pb.CreateSiteMessageReply, error) {
	user, err := uc.ensureSiteMessageManageAccess(ctx)
	if err != nil {
		return nil, err
	}
	req.Action = normalizeSiteMessageAction(req.Action)
	if req.Category == "" {
		req.Category = "system"
	}

	if strings.TrimSpace(req.Title) == "" {
		return nil, kerrors.BadRequest("BAD_REQUEST", "title is required")
	}
	if strings.TrimSpace(req.Content) == "" {
		return nil, kerrors.BadRequest("BAD_REQUEST", "content is required")
	}
	if req.Action == SiteMessageActionSchedule {
		if strings.TrimSpace(req.ScheduledPublishTime) == "" {
			return nil, kerrors.BadRequest("BAD_REQUEST", "scheduledPublishTime is required")
		}
		scheduledTime, err := parseScheduledPublishTime(req.ScheduledPublishTime)
		if err != nil {
			return nil, err
		}
		if !scheduledTime.After(time.Now()) {
			return nil, kerrors.BadRequest("BAD_REQUEST", "scheduledPublishTime must be in the future")
		}
	}

	senderName := user.Nickname
	if senderName == "" {
		senderName = user.Username
	}
	message, err := uc.repo.CreateSiteMessage(ctx, user.ID.String(), senderName, req)
	if err != nil {
		return nil, err
	}
	return &pb.CreateSiteMessageReply{
		Id:                   message.ID,
		ReceiverCount:        message.ReceiverCount,
		Status:               message.Status,
		ScheduledPublishTime: formatSiteMessageTime(message.ScheduledPublishTime),
		PublishedTime:        formatSiteMessageTime(message.PublishedTime),
	}, nil
}

func (uc *BaseUsecase) RecallSiteMessage(ctx context.Context, req *pb.RecallSiteMessageRequest) error {
	_, err := uc.ensureSiteMessageManageAccess(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(req.Id) == "" {
		return kerrors.BadRequest("BAD_REQUEST", "id is required")
	}
	return uc.repo.RecallSiteMessage(ctx, req.Id)
}

func (uc *BaseUsecase) DeletePendingSiteMessage(ctx context.Context, req *pb.DeletePendingSiteMessageRequest) error {
	_, err := uc.ensureSiteMessageManageAccess(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(req.Id) == "" {
		return kerrors.BadRequest("BAD_REQUEST", "id is required")
	}
	return uc.repo.DeletePendingSiteMessage(ctx, req.Id)
}
