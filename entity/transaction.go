package entity

import "time"

type Transaction struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"column:user_id;not null;index" json:"user_id"`
	Type      string    `gorm:"column:type;not null" json:"type"`
	Amount    float64   `gorm:"column:amount;type:decimal(15,2)" json:"amount"`
	Gram      float64   `gorm:"column:gram;type:decimal(10,4)" json:"gram"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

func (Transaction) TableName() string {
	return "transactions"
}
