package chat

import (
	"context"
	"testing"
)

func TestRegistrySingleStreamAndCancel(t *testing.T) {
	r := NewRegistry()
	ctx, release, ok := r.Start(context.Background(), "c1")
	if !ok {
		t.Fatal("first start")
	}
	if _, _, ok := r.Start(context.Background(), "c1"); ok {
		t.Fatal("second start must be refused")
	}
	if !r.Cancel("c1") || ctx.Err() == nil {
		t.Fatal("cancel must cancel ctx")
	}
	release()
	if _, rel, ok := r.Start(context.Background(), "c1"); !ok {
		t.Fatal("start after release")
	} else {
		rel()
	}
	if r.Cancel("nope") {
		t.Fatal("cancel unknown")
	}
}
