package joins

import (
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// ErrNilDB indicates a nil database instance was provided.
var ErrNilDB = errors.New("database instance cannot be nil")

// ComplexJoinQueryBuilder defines projection and joins clauses for multi-table queries.
type ComplexJoinQueryBuilder struct {
	SelectColumns []string
	FromClause    string
}

// BuildComplexJoinQuery builds explicit projections and joined FROM clause.
// It incorporates:
// 1. Primary table join (users -> orders)
// 2. Self-referential join (users -> manager users)
// 3. Derived table / subquery join (users -> max order per user)
//
// By using explicit projections and non-ambiguous aliases, it prevents reflection
// nil dereference panics during row scanning in complex join scenarios.
func BuildComplexJoinQuery() ComplexJoinQueryBuilder {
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

	subQuery := "(SELECT user_id, MAX(amount) AS max_amount FROM orders GROUP BY user_id)"

	fromClause := fmt.Sprintf(
		"users u "+
			"INNER JOIN orders o ON o.user_id = u.id "+
			"LEFT JOIN users m ON m.id = u.manager_id "+
			"INNER JOIN %s agg ON agg.user_id = u.id",
		subQuery,
	)

	return ComplexJoinQueryBuilder{
		SelectColumns: columns,
		FromClause:    fromClause,
	}
}

// ExecuteComplexJoin runs the multi-join query against the provided GORM database,
// safely mapping the results into the UserOrderDetail destination slice.
func ExecuteComplexJoin(db *gorm.DB) ([]UserOrderDetail, error) {
	if db == nil {
		return nil, ErrNilDB
	}

	builder := BuildComplexJoinQuery()
	selectClause := strings.Join(builder.SelectColumns, ", ")

	var results []UserOrderDetail
	err := db.Table(builder.FromClause).
		Select(selectClause).
		Order("u.id ASC, o.id ASC").
		Find(&results).Error

	if err != nil {
		return nil, err
	}

	return results, nil
}
