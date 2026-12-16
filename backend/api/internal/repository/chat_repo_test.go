package repository

import (
	"context"
	"testing"

	"github.com/alpham/api/internal/repository/db"
	"github.com/alpham/api/internal/testutil"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func mkUser(t *testing.T, r *Repo, sub string) db.User {
	t.Helper()
	u, err := r.Q.UpsertUserByGoogleSub(context.Background(), db.UpsertUserByGoogleSubParams{
		GoogleSub: sub, Email: sub + "@x.com", Name: sub, Role: db.UserRoleUser})
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestChatTablesRoundTrip(t *testing.T) {
	ctx := context.Background()
	r := New(testutil.NewPostgres(t))
	a, b := mkUser(t, r, "a"), mkUser(t, r, "b")

	conv, err := r.Q.CreateConversation(ctx, db.CreateConversationParams{UserID: a.ID, Title: ""})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Q.GetConversation(ctx, db.GetConversationParams{ID: conv.ID, UserID: b.ID}); err == nil {
		t.Fatal("other user must not read the conversation")
	}
	seq, err := r.Q.NextMessageSeq(ctx, conv.ID)
	if err != nil || seq != 1 {
		t.Fatalf("seq %d %v", seq, err)
	}
	msg := db.InsertMessageParams{ConversationID: conv.ID, Seq: 1, Role: db.MessageRoleUser,
		Content: []byte(`[{"type":"text","text":"hi"}]`), Ui: []byte(`[]`), Usage: []byte(`{}`)}
	if _, err := r.Q.InsertMessage(ctx, msg); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Q.InsertMessage(ctx, msg); err == nil {
		t.Fatal("duplicate seq must be rejected")
	}

	id := pgtype.UUID{Bytes: uuid.New(), Valid: true}
	if _, err := r.Q.InsertLLMKey(ctx, db.InsertLLMKeyParams{ID: id, Provider: "anthropic", Label: "Chính",
		Ciphertext: []byte{1}, Nonce: []byte{2}, Last4: "abcd", Priority: 1, Status: db.LLMKeyStatusUntested,
		CreatedBy: a.ID}); err != nil {
		t.Fatal(err)
	}
	if err := r.Q.SetLLMKeyStatus(ctx, db.SetLLMKeyStatusParams{ID: id, Status: db.LLMKeyStatusInvalid, LastError: "401"}); err != nil {
		t.Fatal(err)
	}
	k, _ := r.Q.GetLLMKey(ctx, id)
	if k.Enabled || k.Status != db.LLMKeyStatusInvalid {
		t.Fatalf("invalid key must be disabled: %+v", k)
	}
}

func TestListConversationsPage(t *testing.T) {
	ctx := context.Background()
	r := New(testutil.NewPostgres(t))
	a := mkUser(t, r, "a")
	for _, title := range []string{"HPG quý 3", "VNM rủi ro", "HPG so sánh"} {
		if _, err := r.Q.CreateConversation(ctx, db.CreateConversationParams{UserID: a.ID, Title: title}); err != nil {
			t.Fatal(err)
		}
	}
	p1, err := r.ListConversationsPage(ctx, a.ID, false, "", "", 2)
	if err != nil || len(p1.Items) != 2 || p1.NextCursor == "" {
		t.Fatalf("page1 %d %q %v", len(p1.Items), p1.NextCursor, err)
	}
	p2, err := r.ListConversationsPage(ctx, a.ID, false, "", p1.NextCursor, 2)
	if err != nil || len(p2.Items) != 1 || p2.NextCursor != "" {
		t.Fatalf("page2 %d %q %v", len(p2.Items), p2.NextCursor, err)
	}
	q, _ := r.ListConversationsPage(ctx, a.ID, false, "hpg", "", 10)
	if len(q.Items) != 2 {
		t.Fatalf("search: %d", len(q.Items))
	}
	if _, err := r.ListConversationsPage(ctx, a.ID, false, "", "%%bad", 2); err != ErrBadCursor {
		t.Fatalf("bad cursor: %v", err)
	}
}
