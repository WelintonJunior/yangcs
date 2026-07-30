package domain

type PlayerRoundStats struct {
	Base
	ID            uint    `gorm:"primaryKey"`
	PlayerID      uint    `gorm:"index;not null" json:"player_id"`
	RoundID       uint    `gorm:"index;not null" json:"round_id"`
	MatchID       uint    `gorm:"index;not null" json:"match_id"`
	Kills         int     `json:"kills"`
	Deaths        int     `json:"deaths"`
	Assists       int     `json:"assists"`
	Damage        int     `json:"damage"`
	Money         int     `json:"money"`
	UtilityDamage int     `json:"utility_damage"`
	Flashes       int     `json:"flashes"`
	ADR           float64 `json:"adr"`
	KAST          float64 `json:"kast"`
}
