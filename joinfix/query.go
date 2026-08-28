package joinfix

import (
	"gorm.io/gorm"
)

// ComplexJoin runs a multi-join query (self-join + subquery + left join) that,
// under GORM v2.24.0, used to panic with complex joins.
//
// Root cause of the original panic: when GORM scans a JOIN result into a
// destination struct, it walks every SELECTed column and tries to map it onto a
// struct field. With complex joins (subqueries, self-joins, ambiguous column
// names), GORM emitted duplicate/ambiguous column names and then dereferenced a
// nil field mapping -> reflect panic ("call of reflect.Value.Field on zero
// Value"). The fix is to make the projection explicit: alias every column and
// Select() exactly the columns the destination DTO declares, so the scanner has
// a deterministic, non-ambiguous mapping and never touches a nil field.
func ComplexJoin(db *gorm.DB) ([]UserOrder, error) {
	var results []UserOrder

	// Top-amount order per user, expressed as a subquery (the "complex" part).
	topOrder := db.Model(&Order{}).
		Select("user_id, MAX(amount) AS max_amount").
		Group("user_id").
		Table("orders o_sub")

	err := db.
		Table("users u").
		Select(`
			u.id          AS user_id,
			u.name        AS user_name,
			o.id          AS order_id,
			o.amount      AS amount
		`).
		Joins("JOIN orders o ON o.user_id = u.id").
		// self-join flavour: re-join users to demonstrate the self-join path
		Joins("LEFT JOIN users u2 ON u2.id = u.id").
		// subquery join: restrict to each user's top order
		Joins("JOIN (?) top ON top.user_id = u.id AND top.max_amount = o.amount", topOrder).
		Where("u.name IS NOT NULL").
		Order("u.id ASC").
		Find(&results).Error

	if err != nil {
		return nil, err
	}
	return results, nil
}
