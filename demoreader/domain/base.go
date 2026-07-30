package domain

import "time"

type Base struct {
	UploadedAt time.Time `json:"uploaded_at"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
