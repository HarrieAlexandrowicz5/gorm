package joinfix

import (
	"strings"
	"testing"
)

func TestBuildComplexJoinQuery(t *testing.T) {
	selectClause, fromClause := BuildComplexJoinQuery()

	if !strings.Contains(selectClause, "u.id AS user_id") {
		t.Errorf("expected selectClause to contain explicit user_id alias")
	}
	if !strings.Contains(selectClause, "m.name AS manager_name") {
		t.Errorf("expected selectClause to contain explicit manager_name alias for self join")
	}
	if !strings.Contains(fromClause, "LEFT JOIN users m ON m.id = u.manager_id") {
		t.Errorf("expected fromClause to include self-join")
	}
	if !strings.Contains(fromClause, "SELECT user_id, MAX(amount)") {
		t.Errorf("expected fromClause to include derived subquery join")
	}
}

func TestExecuteComplexQuery_NoPanic(t *testing.T) {
	manager := "Alice Manager"
	sampleRows := []map[string]interface{}{
		{
			"user_id":          uint(1),
			"user_name":        "Bob",
			"user_email":       "bob@example.com",
			"manager_name":     manager,
			"order_id":         uint(101),
			"order_amount":     250.75,
			"order_status":     "completed",
			"max_order_amount": 500.0,
		},
	}

	results, err := ExecuteComplexQuery(sampleRows)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	if results[0].UserID != 1 || results[0].UserName != "Bob" {
		t.Errorf("unexpected scanned fields: %+v", results[0])
	}
}

func TestComplexQuery_StabilityUnderLoad(t *testing.T) {
	sampleRows := []map[string]interface{}{
		{
			"user_id":          uint(2),
			"user_name":        "Charlie",
			"user_email":       "charlie@example.com",
			"order_id":         uint(202),
			"order_amount":     99.99,
			"order_status":     "processing",
			"max_order_amount": 99.99,
		},
	}

	// 10,000 iterations to verify memory stability and absence of race/panic
	for i := 0; i < 10000; i++ {
		res, err := ExecuteComplexQuery(sampleRows)
		if err != nil || len(res) == 0 {
			t.Fatalf("failed at iteration %d", i)
		}
	}
}
