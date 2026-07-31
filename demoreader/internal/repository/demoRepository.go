package repository

import (
	"github.com/WelintonJunior/yangcs/domain"
	"gorm.io/gorm"
)

type DemoRepository interface {
	FindAll(filter DemoFilter) ([]domain.Demo, error)
}

type demoRepository struct {
	db *gorm.DB
}

func NewDemoRepository(db *gorm.DB) DemoRepository {
	return &demoRepository{db: db}
}

type DemoFilter struct {
	Downloaded *bool
	Parsed     *bool
	Deleted    *bool
	MatchID    *uint
	FileName   *string
}

func (r *demoRepository) FindAll(filter DemoFilter) ([]domain.Demo, error) {
	var demos []domain.Demo

	query := r.db.Model(&domain.Demo{})

	if filter.Downloaded != nil {
		query = query.Where("downloaded = ?", *filter.Downloaded)
	}

	if filter.Parsed != nil {
		query = query.Where("parsed = ?", *filter.Parsed)
	}

	if filter.Deleted != nil {
		query = query.Where("deleted = ?", *filter.Deleted)
	}

	if filter.MatchID != nil {
		query = query.Where("match_id = ?", *filter.MatchID)
	}

	if filter.FileName != nil {
		query = query.Where("file_name = ?", *filter.FileName)
	}

	if err := query.Find(&demos).Error; err != nil {
		return nil, err
	}

	return demos, nil
}
