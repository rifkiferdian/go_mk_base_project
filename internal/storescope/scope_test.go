package storescope

import (
	"context"
	"testing"
)

func TestScopeFailsClosedAndChecksIDs(t *testing.T) {
	for _, ctx := range []context.Context{context.Background(), With(context.Background(), Scope{}), With(context.Background(), Scope{IDs: []uint64{0}})} {
		if SQL(ctx, "s.id") != "1=0" || Allows(ctx, 1) {
			t.Fatal("missing or empty scope allowed access")
		}
	}
	ctx := With(context.Background(), Scope{IDs: []uint64{1, 7}})
	if SQL(ctx, "a.store_id") != "a.store_id IN (1,7)" || !Allows(ctx, 7) || Allows(ctx, 2) {
		t.Fatal("store boundary failed")
	}
	ctx = With(context.Background(), Scope{All: true})
	if SQL(ctx, "a.store_id") != "1=1" || !Allows(ctx, 2) || EmployeeSQL(ctx, "e.id") != "1=1" {
		t.Fatal("superadmin scope failed")
	}
}
