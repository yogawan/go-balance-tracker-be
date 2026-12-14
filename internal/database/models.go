package database

import "time"

type Transaction struct {
	ID          string    `gorm:"primaryKey;column:id" json:"id"`
	Type        string    `gorm:"type:varchar(50);column:type" json:"type"`
	Amount      string    `gorm:"type:numeric(15,2);column:amount" json:"amount"`
	Category    string    `gorm:"column:category" json:"category"`
	Description *string   `gorm:"column:description" json:"description"`
	Date        time.Time `gorm:"index;column:date" json:"date"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Transaction) TableName() string {
	return "Transaction"
}
