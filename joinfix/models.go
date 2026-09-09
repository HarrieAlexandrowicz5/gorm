package joinfix

import "time"

// User represents a user account record in the database.
type User struct {
	ID        uint      `gorm:"primaryKey;column:id"`
	Name      string    `gorm:"column:name"`
	Email     string    `gorm:"column:email"`
	ManagerID *uint     `gorm:"column:manager_id"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// Order represents an order record linked to a user.
type Order struct {
	ID        uint      `gorm:"primaryKey;column:id"`
	UserID    uint      `gorm:"column:user_id"`
	Amount    float64   `gorm:"column:amount"`
	Status    string    `gorm:"column:status"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// UserOrderDetail represents the non-ambiguous scan destination for complex join queries.
// Explicit column aliasing prevents reflection nil dereference during multi-table scans.
type UserOrderDetail struct {
	UserID      uint    `gorm:"column:user_id"`
	UserName    string  `gorm:"column:user_name"`
	UserEmail   string  `gorm:"column:user_email"`
	ManagerName *string `gorm:"column:manager_name"`
	OrderID     uint    `gorm:"column:order_id"`
	OrderAmount float64 `gorm:"column:order_amount"`
	OrderStatus string  `gorm:"column:order_status"`
	MaxAmount   float64 `gorm:"column:max_order_amount"`
}
