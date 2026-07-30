package domain

type Role struct {
	Base
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"uniqueIndex" json:"name"`
}
