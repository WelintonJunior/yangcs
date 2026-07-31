package domain

type Demo struct {
	Base
	ID           uint    `gorm:"primaryKey"`
	DemoID       int     `gorm:"uniqueIndex" json:"demo_id"`
	MatchID      uint    `gorm:"index" json:"match_id"`
	FileName     string  `json:"file_name"`
	MetaFileName string  `json:"meta_file_name"`
	HLTVDemoID   int     `json:"hltv_demo_id"`
	Format       string  `json:"format"`
	Event        string  `json:"event"`
	Downloaded   bool    `gorm:"default:false"`
	Parsed       bool    `gorm:"default:false"`
	Deleted      bool    `gorm:"default:false"`
	ParseSeconds float64 `json:"parse_seconds"`
	DemoBytes    int64   `json:"demo_bytes"`
}
