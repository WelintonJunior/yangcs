package domain

type Maps struct {
	ID           uint `gorm:"uniqueIndex, primaryKey"`
	MatchID      uint
	Score1       int    `json:"score1"`
	Score2       int    `json:"score2"`
	WinnerID     uint   `json:"winner_id"`
	Winner       *Team  `gorm:"foreignKey:WinnerID" json:"-"`
	MapIndex     int    `json:"map_index"`
	MapName      string `gorm:"index" json:"map_name"`
	RoundsPlayed int    `json:"rounds_played"`
	WinnerSide   string `json:"winner_side"`

	WinnerName string `gorm:"-"`
}
