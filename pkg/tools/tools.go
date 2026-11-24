package tools

import (
	"context"
	"crypto/md5"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"sort"
	"strconv"
	"strings"

	"base-server/pkg/authx"

	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"golang.org/x/crypto/bcrypt"
)

// GetUserId 从jwt中获取userID
func GetUserId(ctx context.Context) string {
	return authx.UserID(ctx)
}

// HashPassword 使用 bcrypt 生成不可逆的密码哈希。
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// IsPasswordHash 判断数据库中的密码是否已经使用 bcrypt 哈希。
func IsPasswordHash(password string) bool {
	return strings.HasPrefix(password, "$2a$") ||
		strings.HasPrefix(password, "$2b$") ||
		strings.HasPrefix(password, "$2x$") ||
		strings.HasPrefix(password, "$2y$")
}

// VerifyPassword 校验密码，同时兼容尚未迁移的历史明文密码。
func VerifyPassword(storedPassword, password string) bool {
	if IsPasswordHash(storedPassword) {
		return bcrypt.CompareHashAndPassword([]byte(storedPassword), []byte(password)) == nil
	}
	return subtle.ConstantTimeCompare([]byte(storedPassword), []byte(password)) == 1
}

// IsLegacyPlaintextPassword 判断数据库值是否是可以安全迁移的明文密码。
func IsLegacyPlaintextPassword(password string) bool {
	return !IsPasswordHash(password)
}

func DeptStrSplitToInt(dept string) (int64, error) {
	deptList := strings.Split(dept, "-")
	deptId := deptList[len(deptList)-1]
	return strconv.ParseInt(deptId, 10, 64)
}

func GetPageOffset(pageNum, pageSize int64) int64 {
	return (pageNum - 1) * pageSize
}

// MD5 计算字符串的 MD5
func MD5(text string) string {
	data := []byte(text)
	hash := md5.Sum(data)
	return hex.EncodeToString(hash[:])
}

type WalkRouteItem struct {
	URL    string
	Method string
}

func WalkHTTPRoutes(server *kratoshttp.Server) ([]WalkRouteItem, error) {
	if server == nil {
		return nil, errors.New("http server is nil")
	}
	items := make([]WalkRouteItem, 0)
	if err := server.WalkRoute(func(info kratoshttp.RouteInfo) error {
		items = append(items, WalkRouteItem{URL: info.Path, Method: info.Method})
		return nil
	}); err != nil {
		return nil, err
	}
	return items, nil
}

func SortAndUniqueWalkRoutes(items []WalkRouteItem) []WalkRouteItem {
	seen := make(map[string]struct{}, len(items))
	result := make([]WalkRouteItem, 0, len(items))
	for _, item := range items {
		key := item.Method + "\x00" + item.URL
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].URL == result[j].URL {
			return result[i].Method < result[j].Method
		}
		return result[i].URL < result[j].URL
	})
	return result
}
