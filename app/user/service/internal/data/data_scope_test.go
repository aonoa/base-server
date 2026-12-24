package data

import (
	"context"
	"fmt"
	"testing"

	v1 "base-server/api/gen/go/user/service/v1"
	"base-server/pkg/data/ent/enttest"
	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

func TestGetUserListAppliesDataScopeBeforePagingAndCounting(t *testing.T) {
	client := enttest.Open(t, "sqlite3", fmt.Sprintf("file:user-data-scope-%s?mode=memory&cache=shared&_fk=1", uuid.NewString()))
	t.Cleanup(func() { _ = client.Close() })
	ctx := context.Background()
	createUser := func(username string) uuid.UUID {
		t.Helper()
		item, err := client.User.Create().
			SetUsername(username).
			SetPassword("secret").
			SetNickname(username).
			SetStatus(1).
			SetAvatar("").
			SetDesc("").
			SetExtension("{}").
			Save(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return item.ID
	}
	allowedID := createUser("allowed")
	createUser("hidden")
	repo := &userRepo{data: &Data{db: client}}

	items, total, err := repo.GetUserList(ctx, &v1.GetUserParams{CurrentPage: 1, PageSize: 10}, []string{allowedID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != allowedID {
		t.Fatalf("scoped users = %v, total %d; want only %s", len(items), total, allowedID)
	}

	items, total, err = repo.GetUserList(ctx, &v1.GetUserParams{CurrentPage: 1, PageSize: 10}, []string{})
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 || len(items) != 0 {
		t.Fatalf("empty scope returned %d items, total %d", len(items), total)
	}
}
