package repository

import (
	"valeth-clean-blogPlatform/internal/domain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type postgresDayRepository struct {
	Conn *gorm.DB
}

func NewPostgresDayRepository(conn *gorm.DB) domain.DayRepository {
	return &postgresDayRepository{conn}
}

func (r *postgresDayRepository) All() (days []domain.Day, err error) {
	err = r.Conn.Order("date").Find(&days).Error
	return days, err
}

func (r *postgresDayRepository) Save(day *domain.Day) error {
	return r.Conn.Clauses(clause.OnConflict{UpdateAll: true}).Create(day).Error
}

func (r *postgresDayRepository) Delete(date string) error {
	return r.Conn.Where("date = ?", date).Delete(&domain.Day{}).Error
}
