package models

type Post struct {
	BaseModel
	Title    string    `gorm:"not null"`
	Content  string    `gorm:"type:text"`
	UserID   uint      `gorm:"not null"`
	User     User      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Comments []Comment `gorm:"foreignKey:PostID"`
}
