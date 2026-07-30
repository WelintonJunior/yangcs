package domain

type Player struct {
	Base
	ID      uint   `gorm:"primaryKey"`
	Name    string `gorm:"index" json:"name"`
	SteamID string `gorm:"uniqueIndex" json:"steamid"`
	TeamID  uint   `gorm:"index" json:"team_id"`
	RoleID  uint   `gorm:"index" json:"role_id"`
}
