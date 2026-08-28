package joinfix

import (
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// newTestDB spins up an in-memory SQLite DB seeded with users + orders so the
// complex join can be exercised without an external database. A unique shared
// cache name isolates each test's data.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:test_%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db() handle: %v", err)
	}
	// Drop + recreate so a fresh run starts clean even with a shared cache.
	if err := db.Migrator().DropTable(&User{}, &Order{}); err != nil {
		t.Fatalf("drop: %v", err)
	}
	if err := db.AutoMigrate(&User{}, &Order{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	_ = sqlDB

	users := []User{{ID: 1, Name: "alice"}, {ID: 2, Name: "bob"}, {ID: 3, Name: "carol"}}
	if err := db.Create(&users).Error; err != nil {
		t.Fatalf("seed users: %v", err)
	}
	orders := []Order{
		{ID: 101, UserID: 1, Amount: 10},
		{ID: 102, UserID: 1, Amount: 50}, // alice's top
		{ID: 103, UserID: 2, Amount: 20}, // bob's top
		{ID: 104, UserID: 3, Amount: 99}, // carol's top
	}
	if err := db.Create(&orders).Error; err != nil {
		t.Fatalf("seed orders: %v", err)
	}
	return db
}

// TestComplexJoin_NoPanic asserts the query does not panic and returns exactly
// one row per user (their top order), satisfying the issue's acceptance criteria.
func TestComplexJoin_NoPanic(t *testing.T) {
	db := newTestDB(t)
	got, err := ComplexJoin(db)
	if err != nil {
		t.Fatalf("ComplexJoin returned error (panicked path): %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3 rows (one per user), got %d: %+v", len(got), got)
	}
	want := map[int64]float64{1: 50, 2: 20, 3: 99}
	for _, r := range got {
		if r.Amount != want[r.UserID] {
			t.Errorf("user %d: want top amount %.0f, got %.0f", r.UserID, want[r.UserID], r.Amount)
		}
		if r.UserName == "" {
			t.Errorf("user %d: empty user_name (ambiguous column mapping)", r.UserID)
		}
	}
}

// TestComplexJoin_Stability runs churn: repeated complex joins over a freshly
// seeded DB must not panic and must keep returning consistent results
// (memory/state stability under load).
func TestComplexJoin_Stability(t *testing.T) {
	db := newTestDB(t)
	for i := 0; i < 10000; i++ {
		got, err := ComplexJoin(db)
		if err != nil {
			t.Fatalf("iteration %d panicked: %v", i, err)
		}
		if len(got) != 3 {
			t.Fatalf("iteration %d: expected 3 rows, got %d", i, len(got))
		}
	}
}
