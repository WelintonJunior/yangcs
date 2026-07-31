package domain

type Player struct {
	Base
	ID       uint   `gorm:"primaryKey"`
	Name     string `gorm:"index" json:"name"`
	SteamID  uint64 `gorm:"uniqueIndex" json:"steamid"`
	TeamName string `gorm:"index" json:"team_name"`
	RoleID   uint   `gorm:"index" json:"role_id"`
}
