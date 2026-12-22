package models

import (
	"github.com/goravel/framework/database/orm"
)

type Institution struct {
	orm.Model
	PlaidInstitutionID string `gorm:"column:plaid_institution_id;unique;not null"`
	Name               string `gorm:"column:name;not null"`
}

func (r *Institution) TableName() string {
	return "institutions"
}