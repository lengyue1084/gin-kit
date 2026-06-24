package model

import (
	"github.com/lengyue1084/gin-kit/internal/pkg/gormtype"
	"gorm.io/gorm"
)

type BaseModel struct {
	ID        uint                `gorm:"primaryKey" json:"id"`
	CreatedAt *gormtype.LocalTime `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt *gormtype.LocalTime `gorm:"column:updated_at" json:"updatedAt"`
	DeletedAt gorm.DeletedAt      `gorm:"column:deleted_at;index:idx_deleted_at" json:"deletedAt"`
}

func Models() []interface{} {
	return []interface{}{
		&Example{},
		&Knowledge{},
		&KnowledgeConfig{},
		&Document{},
		&Slice{},
		&DocumentReview{},
		&PhotoSlice{},
		&User{},
		&Bot{},
		&Conversation{},
		&Message{},
		&Workflow{},
		&WorkflowLog{},
	}
}
