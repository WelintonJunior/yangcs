package domain

type Team struct {
	Base
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"uniqueIndex" json:"name"`
}
