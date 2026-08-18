package store_test

import (
	"context"
	"testing"

	"termduty/internal/store"
)

func TestAuditListReportsCorruptDetail(t *testing.T) {
	st, _ := newTestStore(t)
	_, err := st.DB().ExecContext(context.Background(), `INSERT INTO audit
		(id,actor,role,action,target_type,target_id,detail,at)
		VALUES ('audit-corrupt','ops','ops','batch.disable','collector','c1','{"action":','2026-08-18T12:00:00Z')`)
	if err != nil { t.Fatalf("insert: %v", err) }
	_, _, err = st.Audit().List(context.Background(), store.AuditFilter{})
	if err == nil { t.Fatal("listing corrupt audit detail should return an error") }
}
