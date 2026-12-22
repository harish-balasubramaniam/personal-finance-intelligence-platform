package models

import (
	"github.com/goravel/framework/database/orm"
)

type SyncCursor struct {
	orm.Model
	ItemID uint   `gorm:"column:item_id;unique;not null"`
	Cursor string `gorm:"column:cursor;not null"`
	Item   *Item
}

func (r *SyncCursor) TableName() string {
	return "sync_cursors"
}