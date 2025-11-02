package models

import (
	"gorm.io/gorm"
)

type BaseModel struct {
	ID        uint           `gorm:"primaryKey,auto_increment"`
	CreatedAt int64          `gorm:"autoCreateTime:milli"`
	UpdatedAt int64          `gorm:"autoUpdateTime:milli"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
