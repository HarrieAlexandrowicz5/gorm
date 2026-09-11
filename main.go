package main

import (
	"fmt"
	"log"
	"time"

	"github.com/HarrieAlexandrowicz5/gorm/joins"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	fmt.Println("Initializing database with complex join relations...")

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("failed to open sqlite database: %v", err)
	}

	if err := db.AutoMigrate(&joins.User{}, &joins.Order{}); err != nil {
		log.Fatalf("failed to auto migrate: %v", err)
	}

	now := time.Now().UTC()
	alice := joins.User{ID: 1, Name: "Alice", Email: "alice@example.com", CreatedAt: now}
	db.Create(&alice)

	managerID := uint(1)
	bob := joins.User{ID: 2, Name: "Bob", Email: "bob@example.com", ManagerID: &managerID, CreatedAt: now}
	carol := joins.User{ID: 3, Name: "Carol", Email: "carol@example.com", CreatedAt: now}
	db.Create(&[]joins.User{bob, carol})

	orders := []joins.Order{
		{ID: 101, UserID: 1, Amount: 150.0, Status: "completed", CreatedAt: now},
		{ID: 102, UserID: 1, Amount: 300.0, Status: "completed", CreatedAt: now},
		{ID: 201, UserID: 2, Amount: 50.0, Status: "pending", CreatedAt: now},
		{ID: 301, UserID: 3, Amount: 75.0, Status: "completed", CreatedAt: now},
		{ID: 302, UserID: 3, Amount: 120.0, Status: "shipped", CreatedAt: now},
	}
	db.Create(&orders)

	results, err := joins.ExecuteComplexJoin(db)
	if err != nil {
		log.Fatalf("complex join failed: %v", err)
	}

	fmt.Printf("Successfully scanned %d records via complex join without panic:\n", len(results))
	for _, r := range results {
		mgr := "none"
		if r.ManagerName != nil {
			mgr = *r.ManagerName
		}
		fmt.Printf("  User #%d (%s, Mgr: %s) -> Order #%d: $%.2f (Status: %s, Max: $%.2f)\n",
			r.UserID, r.UserName, mgr, r.OrderID, r.OrderAmount, r.OrderStatus, r.MaxOrderAmount)
	}
}
