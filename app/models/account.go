package models

import (
	"github.com/goravel/framework/database/orm"
)

type Account struct {
	orm.Model
	ItemID           uint    `gorm:"column:item_id;not null"`
	PlaidAccountID   string  `gorm:"column:plaid_account_id;unique;not null"`
	Name             string  `gorm:"column:name;not null"`
	OfficialName     *string `gorm:"column:official_name"`
	Type             string  `gorm:"column:type;not null"`
	Subtype          *string `gorm:"column:subtype"`
	Mask             *string `gorm:"column:mask"`
	IsoCurrencyCode  *string `gorm:"column:iso_currency_code"`
	Item             *Item
}

func (r *Account) TableName() string {
	return "accounts"
}