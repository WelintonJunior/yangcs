package domain

type Kill struct {
	Base
	ID            uint   `gorm:"primaryKey"`
	KillID        int    `json:"kill_id"`
	MatchID       uint   `gorm:"index;not null" json:"match_id"`
	RoundID       uint   `gorm:"index;not null" json:"round_id"`
	Tick          int    `json:"tick"`
	KillerID      uint   `gorm:"index" json:"killer_id"`
	VictimID      uint   `gorm:"index" json:"victim_id"`
	Weapon        string `gorm:"index" json:"weapon"`
	Headshot      bool   `json:"headshot"`
	Wallbang      bool   `json:"wallbang"`
	ThroughSmoke  bool   `json:"through_smoke"`
	AssistedFlash bool   `json:"assisted_flash"`
	Trade         bool   `json:"trade"`
}
