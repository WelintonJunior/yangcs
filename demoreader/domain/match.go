package domain

import "time"

type Match struct {
	ID           uint      `gorm:"primaryKey"`
	MatchID      int       `gorm:"uniqueIndex" json:"match_id"`
	Event        string    `gorm:"index" json:"event"`
	Team1ID      uint      `json:"team1_id"`
	Team1        *Team     `gorm:"foreignKey:Team1ID" json:"-"`
	Team2ID      uint      `json:"team2_id"`
	Team2        *Team     `gorm:"foreignKey:Team2ID" json:"-"`
	WinnerID     *uint     `json:"winner_id"`
	Winner       *Team     `gorm:"foreignKey:WinnerID" json:"-"`
	Format       string    `json:"format"`
	Stars        int       `json:"stars"`
	MatchDate    time.Time `gorm:"index" json:"match_date"`
	PatchVersion string    `json:"patch_version"`
	MatchURL     string    `json:"match_url"`

	Team1Name  string `gorm:"-"`
	Team2Name  string `gorm:"-"`
	WinnerName string `gorm:"-"`
}
