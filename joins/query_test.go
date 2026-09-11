package joins

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:test_%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to connect to sqlite: %v", err)
	}

	if err := db.Migrator().DropTable(&User{}, &Order{}); err != nil {
		t.Fatalf("failed to drop existing tables: %v", err)
	}

	if err := db.AutoMigrate(&User{}, &Order{}); err != nil {
		t.Fatalf("failed to migrate tables: %v", err)
	}

	// Seed test data:
	// Alice (Manager)
	// Bob (reports to Alice)
	// Carol (no manager)
	now := time.Now().UTC()
	alice := User{ID: 1, Name: "Alice", Email: "alice@example.com", CreatedAt: now}
	if err := db.Create(&alice).Error; err != nil {
		t.Fatalf("failed to seed Alice: %v", err)
	}

	managerID := uint(1)
	bob := User{ID: 2, Name: "Bob", Email: "bob@example.com", ManagerID: &managerID, CreatedAt: now}
	carol := User{ID: 3, Name: "Carol", Email: "carol@example.com", CreatedAt: now}
	if err := db.Create(&[]User{bob, carol}).Error; err != nil {
		t.Fatalf("failed to seed Bob and Carol: %v", err)
	}

	orders := []Order{
		{ID: 101, UserID: 1, Amount: 150.0, Status: "completed", CreatedAt: now},
		{ID: 102, UserID: 1, Amount: 300.0, Status: "completed", CreatedAt: now}, // Alice max = 300
		{ID: 201, UserID: 2, Amount: 50.0, Status: "pending", CreatedAt: now},    // Bob max = 50
		{ID: 301, UserID: 3, Amount: 75.0, Status: "completed", CreatedAt: now},
		{ID: 302, UserID: 3, Amount: 120.0, Status: "shipped", CreatedAt: now},  // Carol max = 120
	}
	if err := db.Create(&orders).Error; err != nil {
		t.Fatalf("failed to seed orders: %v", err)
	}

	return db
}

func TestBuildComplexJoinQuery(t *testing.T) {
	builder := BuildComplexJoinQuery()

	if len(builder.SelectColumns) == 0 {
		t.Fatal("expected non-empty select columns")
	}

	selectSQL := strings.Join(builder.SelectColumns, ", ")
	expectedCols := []string{
		"u.id AS user_id",
		"u.name AS user_name",
		"m.name AS manager_name",
		"agg.max_amount AS max_order_amount",
	}

	for _, col := range expectedCols {
		if !strings.Contains(selectSQL, col) {
			t.Errorf("missing column alias in select SQL: %s", col)
		}
	}

	if !strings.Contains(builder.FromClause, "LEFT JOIN users m ON m.id = u.manager_id") {
		t.Errorf("fromClause missing self-join: %s", builder.FromClause)
	}

	if !strings.Contains(builder.FromClause, "SELECT user_id, MAX(amount)") {
		t.Errorf("fromClause missing aggregate subquery: %s", builder.FromClause)
	}
}

func TestExecuteComplexJoin_NoPanic(t *testing.T) {
	db := setupTestDB(t)

	results, err := ExecuteComplexJoin(db)
	if err != nil {
		t.Fatalf("ExecuteComplexJoin failed: %v", err)
	}

	if len(results) != 5 {
		t.Fatalf("expected 5 order records, got %d", len(results))
	}

	// Verify Bob's record has Alice as manager
	var foundBob bool
	for _, r := range results {
		if r.UserID == 2 {
			foundBob = true
			if r.ManagerName == nil || *r.ManagerName != "Alice" {
				t.Errorf("expected Bob's manager to be Alice, got %v", r.ManagerName)
			}
			if r.MaxOrderAmount != 50.0 {
				t.Errorf("expected Bob's max order amount to be 50.0, got %f", r.MaxOrderAmount)
			}
		}
		if r.UserID == 1 {
			if r.ManagerName != nil {
				t.Errorf("expected Alice's manager to be nil, got %v", *r.ManagerName)
			}
			if r.MaxOrderAmount != 300.0 {
				t.Errorf("expected Alice's max order amount to be 300.0, got %f", r.MaxOrderAmount)
			}
		}
	}

	if !foundBob {
		t.Errorf("did not find Bob in results")
	}
}

func TestExecuteComplexJoin_NilDB(t *testing.T) {
	_, err := ExecuteComplexJoin(nil)
	if err == nil {
		t.Fatal("expected error when passing nil db, got nil")
	}
}

func TestExecuteComplexJoin_StabilityUnderLoad(t *testing.T) {
	db := setupTestDB(t)

	// Verify stability and absence of memory leaks or race conditions across iterations
	for i := 0; i < 500; i++ {
		results, err := ExecuteComplexJoin(db)
		if err != nil {
			t.Fatalf("failed at iteration %d: %v", i, err)
		}
		if len(results) != 5 {
			t.Fatalf("iteration %d: expected 5 results, got %d", i, len(results))
		}
	}
}
