package main

import (
	"fmt"
	"log"

	"github.com/HarrieAlexandrowicz5/gorm/joinfix"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	if err := db.AutoMigrate(&joinfix.User{}, &joinfix.Order{}); err != nil {
		log.Fatal(err)
	}
	db.Create(&[]joinfix.User{{ID: 1, Name: "alice"}, {ID: 2, Name: "bob"}})
	db.Create(&[]joinfix.Order{
		{ID: 101, UserID: 1, Amount: 10},
		{ID: 102, UserID: 1, Amount: 50},
		{ID: 103, UserID: 2, Amount: 20},
	})

	rows, err := joinfix.ComplexJoin(db)
	if err != nil {
		log.Fatalf("complex join failed: %v", err)
	}
	fmt.Println("Complex join OK, rows:")
	for _, r := range rows {
		fmt.Printf("  user=%s amount=%.0f\n", r.UserName, r.Amount)
	}
}
