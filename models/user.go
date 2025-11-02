package models

type User struct {
	BaseModel
	Username string    `gorm:"type:varchar(255);uniqueIndex;not null"`
	Password string    `gorm:"not null" json:"-"`
	Email    string    `gorm:"type:varchar(255);uniqueIndex;not null"`
	Posts    []Post    `gorm:"foreignkey:UserID"`
	Comments []Comment `gorm:"foreignkey:UserID"`
}
