package models

import (
	"time"

	"github.com/google/uuid"
)

type CardChecklist struct {
	InternalID int64     `json:"internal_id" gorm:"primaryKey;autoIncrement;column:internal_id"`
	PublicID   uuid.UUID `json:"public_id" gorm:"type:uuid;column:public_id"`
	CardID     int64     `json:"card_internal_id" gorm:"column:card_internal_id"`
	Title      string    `json:"title" gorm:"column:title"`
	IsDone     bool      `json:"is_done" gorm:"column:is_done"`
	Position   int       `json:"position" gorm:"column:position"`
	CreatedAt  time.Time `json:"created_at" gorm:"column:created_at"`
}

func (CardChecklist) TableName() string {
	return "card_checklists"
}
