package domain

type Round struct {
	Base
	ID         uint   `gorm:"primaryKey"`
	MatchID    uint   `gorm:"index;not null" json:"match_id"`
	Number     int    `json:"round_num"`
	Start      int    `json:"start"`
	FreezeEnd  int    `json:"freeze_end"`
	Winner     string `json:"winner"`
	WinnerSide string `json:"winner_side"`
	Reason     string `json:"reason"`
	CTMoney    int    `json:"ct_money"`
	TMoney     int    `json:"t_money"`
	Bomb       int    `json:"bomb"`
}
