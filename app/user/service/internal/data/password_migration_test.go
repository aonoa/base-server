package data

import (
	"context"
	"testing"

	"base-server/pkg/data/ent/enttest"
	"base-server/pkg/data/ent/user"
	"base-server/pkg/tools"

	_ "github.com/mattn/go-sqlite3"
)

func TestMigrateLegacyUserPasswords(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:password-migration?mode=memory&cache=shared&_fk=1")
	defer client.Close()
	ctx := context.Background()

	plain, err := client.User.Create().
		SetUsername("plain").
		SetPassword("plain-secret").
		SetStatus(1).
		SetAvatar("").
		SetDesc("").
		SetExtension("{}").
		Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	hashedPassword, err := tools.HashPassword("hashed-secret")
	if err != nil {
		t.Fatal(err)
	}
	hashed, err := client.User.Create().
		SetUsername("hashed").
		SetPassword(hashedPassword).
		SetStatus(1).
		SetAvatar("").
		SetDesc("").
		SetExtension("{}").
		Save(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if err := migrateLegacyUserPasswords(ctx, client, nil); err != nil {
		t.Fatal(err)
	}

	plainAfter, err := client.User.Query().Where(user.IDEQ(plain.ID)).Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !tools.IsPasswordHash(plainAfter.Password) || !tools.VerifyPassword(plainAfter.Password, "plain-secret") {
		t.Fatalf("plaintext password was not migrated: %s", plainAfter.Password)
	}

	hashedAfter, err := client.User.Query().Where(user.IDEQ(hashed.ID)).Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if hashedAfter.Password != hashedPassword {
		t.Fatal("existing bcrypt hash must not be rehashed")
	}
}
