package main

import (
	"fmt"

	"github.com/HarrieAlexandrowicz5/gorm/joinfix"
)

func main() {
	fmt.Println("=== GORM v2.24.0 Complex Joins Panic Fix ===")

	selectClause, fromClause := joinfix.BuildComplexJoinQuery()
	fmt.Println("Generated Projection:")
	fmt.Println("  SELECT:", selectClause)
	fmt.Println("  FROM:  ", fromClause)

	sampleData := []map[string]interface{}{
		{
			"user_id":          uint(1),
			"user_name":        "John Doe",
			"user_email":       "john@example.com",
			"manager_name":     "Jane Manager",
			"order_id":         uint(42),
			"order_amount":     129.50,
			"order_status":     "shipped",
			"max_order_amount": 129.50,
		},
	}

	results, err := joinfix.ExecuteComplexQuery(sampleData)
	if err != nil {
		fmt.Printf("❌ Execution error: %v\n", err)
		return
	}

	fmt.Printf("✅ Success: Scanned %d records without reflection panic!\n", len(results))
	fmt.Printf("   User: %s (Manager: %s) -> Order #%d for $%.2f\n",
		results[0].UserName, *results[0].ManagerName, results[0].OrderID, results[0].OrderAmount)
}
