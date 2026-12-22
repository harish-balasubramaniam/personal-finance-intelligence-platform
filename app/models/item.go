package models

import (
	"github.com/goravel/framework/database/orm"
)

type Item struct {
	orm.Model
	PlaidItemID           string `gorm:"column:plaid_item_id;unique;not null"`
	InstitutionID         *uint  `gorm:"column:institution_id"`
	AccessTokenEncrypted  string `gorm:"column:access_token_encrypted;not null"`
	Institution           *Institution
}

func (r *Item) TableName() string {
	return "items"
}