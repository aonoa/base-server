package data

import (
	"context"
	dbsql "database/sql"
	"encoding/json"
	"strings"

	"ariga.io/entcache"
	adminv1 "base-server/api/gen/go/admin/service/v1"
	v1 "base-server/api/gen/go/user/service/v1"
	"base-server/app/user/service/internal/biz"
	"base-server/app/user/service/internal/conf"
	"base-server/pkg/authx"
	"base-server/pkg/data/ent"
	"base-server/pkg/data/ent/migrate"
	"base-server/pkg/data/ent/user"
	"base-server/pkg/tools"
	"entgo.io/ent/dialect"
	sql "entgo.io/ent/dialect/sql"
	schema "entgo.io/ent/dialect/sql/schema"
	kratoserrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/google/wire"
	_ "github.com/jackc/pgx/v5/stdlib"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewUserRepo)

// Data .
type Data struct {
	db          *ent.Client
	adminConn   *grpc.ClientConn
	adminClient adminv1.AdminServiceClient
}

// NewData .
func NewData(c *conf.Data, services *conf.Services, logger log.Logger) (*Data, func(), error) {
	helper := log.NewHelper(logger)
	db, err := dbsql.Open(c.Database.Driver, c.Database.Source)
	if err != nil {
		return nil, nil, err
	}
	drv := sql.OpenDB(toEntDialect(c.Database.Driver), db)
	sqlDrv := dialect.DebugWithContext(drv, func(ctx context.Context, args ...interface{}) {
		helper.WithContext(ctx).Info(args...)
	})
	client := ent.NewClient(ent.Driver(sqlDrv))
	if err := migrate.Create(context.Background(), migrate.NewSchema(sqlDrv), userTables(), schema.WithForeignKeys(false)); err != nil {
		return nil, nil, err
	}
	adminConn, err := grpc.NewClient(services.Admin.GrpcEndpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		_ = client.Close()
		return nil, nil, err
	}
	d := &Data{db: client, adminConn: adminConn, adminClient: adminv1.NewAdminServiceClient(adminConn)}
	if err := migrateLegacyUserPasswords(context.Background(), client, helper); err != nil {
		helper.Errorf("failed migrating legacy user passwords: %v", err)
	}
	cleanup := func() {
		helper.Info("closing the data resources")
		_ = d.db.Close()
		if d.adminConn != nil {
			_ = d.adminConn.Close()
		}
	}
	return d, cleanup, nil
}

// migrateLegacyUserPasswords 将历史上以明文保存的用户密码一次性迁移为 bcrypt 哈希。
func migrateLegacyUserPasswords(ctx context.Context, client *ent.Client, logger *log.Helper) error {
	accounts, err := client.User.Query().
		Select(user.FieldID, user.FieldPassword).
		All(ctx)
	if err != nil {
		return err
	}
	migrated := 0
	for _, account := range accounts {
		if !tools.IsLegacyPlaintextPassword(account.Password) {
			continue
		}
		passwordHash, hashErr := tools.HashPassword(account.Password)
		if hashErr != nil {
			return hashErr
		}
		if updateErr := client.User.UpdateOneID(account.ID).
			SetPassword(passwordHash).
			Exec(entcache.Evict(ctx)); updateErr != nil {
			return updateErr
		}
		migrated++
	}
	if migrated > 0 && logger != nil {
		logger.Infof("migrated %d legacy user passwords to bcrypt", migrated)
	}
	return nil
}

type userRepo struct {
	data *Data
	log  *log.Helper
}

func userTables() []*schema.Table {
	return []*schema.Table{
		migrate.SysUserTable,
	}
}

func NewUserRepo(data *Data, logger log.Logger) biz.UserRepo {
	return &userRepo{data: data, log: log.NewHelper(logger)}
}

func (r *userRepo) FindUserByID(ctx context.Context, id *uuid.UUID) (*ent.User, error) {
	return r.data.db.User.Query().Where(user.IDEQ(*id)).First(ctx)
}

func getUserListQuery(params *v1.GetUserParams, isPage bool) func(s *sql.Selector) {
	return func(s *sql.Selector) {
		if params.Username != "" {
			s.Where(sql.EQ(user.FieldUsername, params.Username))
		}
		if params.Nickname != "" {
			s.Where(sql.EQ(user.FieldNickname, params.Nickname))
		}
		if params.Status == 1 {
			s.Where(sql.EQ(user.FieldStatus, params.Status))
		} else if params.Status == 2 {
			s.Where(sql.EQ(user.FieldStatus, 0))
		}
		if isPage {
			if params.PageSize != 0 {
				s.Limit(int(params.PageSize))
			}
			if params.CurrentPage != 0 {
				s.Offset(int(tools.GetPageOffset(params.CurrentPage, params.PageSize)))
			}
		}
	}
}

func (r *userRepo) GetUserList(ctx context.Context, req *v1.GetUserParams, allowedUserIDs []string) ([]*ent.User, int64, error) {
	ids, err := parseAllowedUserIDs(allowedUserIDs)
	if err != nil {
		return nil, 0, err
	}
	query := r.data.db.User.Query()
	if allowedUserIDs != nil {
		if len(ids) == 0 {
			return []*ent.User{}, 0, nil
		}
		query.Where(user.IDIn(ids...))
	}
	query.Modify(getUserListQuery(req, true))
	res, err := query.All(ctx)
	if err != nil {
		return nil, 0, err
	}
	queryCount := r.data.db.User.Query()
	if allowedUserIDs != nil {
		queryCount.Where(user.IDIn(ids...))
	}
	count, err := queryCount.Modify(getUserListQuery(req, false)).Count(ctx)
	return res, int64(count), err
}

func parseAllowedUserIDs(userIDs []string) ([]uuid.UUID, error) {
	if userIDs == nil {
		return nil, nil
	}
	ids := make([]uuid.UUID, 0, len(userIDs))
	for _, userID := range userIDs {
		id, err := uuid.Parse(userID)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (r *userRepo) GetUserDataScope(ctx context.Context) (*adminv1.UserDataScopeReply, error) {
	ctx = authx.ForwardAuthorizationContext(ctx)
	return r.data.adminClient.ResolveUserDataScope(ctx, &emptypb.Empty{})
}

func (r *userRepo) AddUser(ctx context.Context, req *v1.UserListItem) (*ent.User, error) {
	passwordHash, err := tools.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	payload, _ := json.Marshal(struct {
		Email string `json:"email"`
	}{Email: req.Email})
	cmd := r.data.db.User.Create().
		SetUsername(req.Username).
		SetAvatar(defaultAvatar(req.Avatar)).
		SetPassword(passwordHash).
		SetNickname(req.Nickname).
		SetStatus(int8(req.Status)).
		SetDesc(req.Remark).
		SetExtension(string(payload))
	return cmd.Save(ctx)
}

func (r *userRepo) UpdateUser(ctx context.Context, id *uuid.UUID, req *v1.UserListItem) (*ent.User, error) {
	defer r.data.db.User.Query().All(entcache.Evict(ctx))
	cmd := r.data.db.User.UpdateOneID(*id).
		SetUsername(req.Username).
		SetNickname(req.Nickname).
		SetAvatar(defaultAvatar(req.Avatar)).
		SetStatus(int8(req.Status)).
		SetDesc(req.Remark)
	if req.Password != "" {
		passwordHash, err := tools.HashPassword(req.Password)
		if err != nil {
			return nil, err
		}
		cmd.SetPassword(passwordHash)
	}
	return cmd.Save(ctx)
}

func (r *userRepo) DeleteByID(ctx context.Context, id *uuid.UUID) error {
	defer r.data.db.User.Query().All(entcache.NewContext(ctx))
	return r.data.db.User.DeleteOneID(*id).Exec(entcache.Evict(ctx))
}

func (r *userRepo) IsUserExistsByUserName(ctx context.Context, req *v1.IsUserExistsRequest) (*ent.User, error) {
	data, err := r.data.db.User.Query().Unique(false).Where(user.UsernameEQ(req.Username)).First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return data, err
}

func (r *userRepo) ChangePassword(ctx context.Context, uid *uuid.UUID, passwordOld, passwordNew string) error {
	password, err := r.data.db.User.Query().Where(user.IDEQ(*uid)).Select(user.FieldPassword).String(ctx)
	if err != nil {
		return err
	}
	if !tools.VerifyPassword(password, passwordOld) {
		return kratoserrors.New(500, "password_err", "password err")
	}
	passwordHash, err := tools.HashPassword(passwordNew)
	if err != nil {
		return err
	}
	_, err = r.data.db.User.UpdateOneID(*uid).SetPassword(passwordHash).Save(entcache.Evict(ctx))
	return err
}

func (r *userRepo) ValidateUserAuth(ctx context.Context, username, password string) (*ent.User, error) {
	account, err := r.data.db.User.Query().
		Unique(false).
		Where(user.UsernameEQ(username)).
		First(ctx)
	if err != nil {
		return nil, err
	}
	if !tools.VerifyPassword(account.Password, password) {
		return nil, kratoserrors.New(500, "password_err", "password err")
	}

	// 历史明文密码在登录成功后自动升级为 bcrypt 哈希。
	if !tools.IsPasswordHash(account.Password) {
		passwordHash, hashErr := tools.HashPassword(password)
		if hashErr != nil {
			r.log.Errorf("hash legacy password failed, user_id=%s: %v", account.ID, hashErr)
		} else if _, updateErr := r.data.db.User.UpdateOneID(account.ID).
			SetPassword(passwordHash).
			Save(entcache.Evict(ctx)); updateErr != nil {
			r.log.Errorf("upgrade legacy password failed, user_id=%s: %v", account.ID, updateErr)
		}
	}
	return account, nil
}

func defaultAvatar(avatar string) string {
	if avatar != "" {
		return avatar
	}
	return "https://cdn.jsdelivr.net/gh/BaiMo-zyc/baimo.images@master/img/user-mini.png"
}

func toEntDialect(driver string) string {
	switch strings.ToLower(driver) {
	case "mysql":
		return dialect.MySQL
	case "sqlite", "sqlite3":
		return dialect.SQLite
	default:
		return dialect.Postgres
	}
}
