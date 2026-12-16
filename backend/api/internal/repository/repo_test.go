package repository

import (
	"context"
	"testing"

	"github.com/alpham/api/internal/repository/db"
	"github.com/alpham/api/internal/testutil"
)

func TestUpsertKeepsAdminAndUpdatesProfile(t *testing.T) {
	r := New(testutil.NewPostgres(t))
	ctx := context.Background()
	u, err := r.Q.UpsertUserByGoogleSub(ctx, db.UpsertUserByGoogleSubParams{
		GoogleSub: "g1", Email: "a@x.com", Name: "A", AvatarUrl: "", Role: db.UserRoleAdmin})
	if err != nil || u.Role != db.UserRoleAdmin {
		t.Fatalf("first upsert: %v %v", err, u.Role)
	}
	// Lần đăng nhập sau email không còn trong ADMIN_EMAILS → role truyền vào là user, nhưng vẫn giữ admin.
	u2, err := r.Q.UpsertUserByGoogleSub(ctx, db.UpsertUserByGoogleSubParams{
		GoogleSub: "g1", Email: "a@x.com", Name: "A2", AvatarUrl: "", Role: db.UserRoleUser})
	if err != nil || u2.ID != u.ID || u2.Role != db.UserRoleAdmin || u2.Name != "A2" {
		t.Fatalf("second upsert: %v %+v", err, u2)
	}
}

func TestListUsersCursor(t *testing.T) {
	r := New(testutil.NewPostgres(t))
	ctx := context.Background()
	for _, s := range []string{"g1", "g2", "g3"} {
		if _, err := r.Q.UpsertUserByGoogleSub(ctx, db.UpsertUserByGoogleSubParams{
			GoogleSub: s, Email: s + "@x.com", Role: db.UserRoleUser}); err != nil {
			t.Fatal(err)
		}
	}
	page1, err := r.ListUsersPage(ctx, "", 2)
	if err != nil || len(page1.Items) != 2 || page1.NextCursor == "" {
		t.Fatalf("page1: %v %+v", err, page1)
	}
	page2, err := r.ListUsersPage(ctx, page1.NextCursor, 2)
	if err != nil || len(page2.Items) != 1 || page2.NextCursor != "" {
		t.Fatalf("page2: %v %+v", err, page2)
	}
}
