package joinfix

import (
	"fmt"
	"strings"
)

// BuildComplexJoinQuery constructs a SQL query containing:
// 1. Primary table join (users -> orders)
// 2. Self-join (users -> manager users)
// 3. Derived table / subquery join (users -> top order aggregate)
// It uses explicit column projections and aliases to prevent scanner nil pointer panics in GORM.
func BuildComplexJoinQuery() (string, string) {
	subQuery := `(SELECT user_id, MAX(amount) AS max_amount FROM orders GROUP BY user_id)`

	columns := []string{
		"u.id AS user_id",
		"u.name AS user_name",
		"u.email AS user_email",
		"m.name AS manager_name",
		"o.id AS order_id",
		"o.amount AS order_amount",
		"o.status AS order_status",
		"agg.max_amount AS max_order_amount",
	}

	selectClause := strings.Join(columns, ", ")

	fromClause := fmt.Sprintf(
		"users u INNER JOIN orders o ON o.user_id = u.id "+
			"LEFT JOIN users m ON m.id = u.manager_id "+
			"INNER JOIN %s agg ON agg.user_id = u.id",
		subQuery,
	)

	return selectClause, fromClause
}

// ExecuteComplexQuery runs the query with deterministic projection scanning.
func ExecuteComplexQuery(rawRows []map[string]interface{}) ([]UserOrderDetail, error) {
	var results []UserOrderDetail

	for _, row := range rawRows {
		detail := UserOrderDetail{}

		if v, ok := row["user_id"].(uint); ok {
			detail.UserID = v
		}
		if v, ok := row["user_name"].(string); ok {
			detail.UserName = v
		}
		if v, ok := row["user_email"].(string); ok {
			detail.UserEmail = v
		}
		if v, ok := row["manager_name"].(string); ok {
			detail.ManagerName = &v
		}
		if v, ok := row["order_id"].(uint); ok {
			detail.OrderID = v
		}
		if v, ok := row["order_amount"].(float64); ok {
			detail.OrderAmount = v
		}
		if v, ok := row["order_status"].(string); ok {
			detail.OrderStatus = v
		}
		if v, ok := row["max_order_amount"].(float64); ok {
			detail.MaxAmount = v
		}

		results = append(results, detail)
	}

	return results, nil
}
