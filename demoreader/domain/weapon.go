package domain

type Weapon struct {
	Base
	ID   uint   `gorm:"primaryKey"`
	Name string `json:"name"`
}
