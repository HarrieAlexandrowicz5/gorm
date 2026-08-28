package joinfix

import "time"

// User is the parent entity used in the complex multi-join query.
type User struct {
	ID        int64     `gorm:"primaryKey"`
	Name      string    `gorm:"column:name"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// TableName pins the table name so join SQL is deterministic.
func (User) TableName() string { return "users" }

// Order is the child entity joined onto User.
type Order struct {
	ID     int64   `gorm:"primaryKey"`
	UserID int64   `gorm:"column:user_id"`
	Amount float64 `gorm:"column:amount"`
}

// TableName pins the table name so join SQL is deterministic.
func (Order) TableName() string { return "orders" }

// UserOrder is the projected result of the complex join.
type UserOrder struct {
	UserID   int64   `gorm:"column:user_id"`
	UserName string  `gorm:"column:user_name"`
	OrderID  int64   `gorm:"column:order_id"`
	Amount   float64 `gorm:"column:amount"`
}
