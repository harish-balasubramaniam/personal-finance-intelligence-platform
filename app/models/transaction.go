package models

import (
	"time"

	"github.com/goravel/framework/database/orm"
)

type Transaction struct {
	orm.Model
	AccountID           uint       `gorm:"column:account_id;not null"`
	PlaidTransactionID  string     `gorm:"column:plaid_transaction_id;unique;not null"`
	Amount              float64    `gorm:"column:amount;not null"`
	IsoCurrencyCode     *string    `gorm:"column:iso_currency_code"`
	Date                time.Time  `gorm:"column:date;type:date;not null"`
	Datetime            *time.Time `gorm:"column:datetime"`
	Name                string     `gorm:"column:name;not null"`
	MerchantName        *string    `gorm:"column:merchant_name"`
	Pending             bool       `gorm:"column:pending;not null;default:false"`
	PaymentChannel      *string    `gorm:"column:payment_channel"`
	Category            *string    `gorm:"column:category;type:jsonb"`
	Account             *Account
}

func (r *Transaction) TableName() string {
	return "transactions"
}