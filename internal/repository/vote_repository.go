package repository

import (
	"valeth-clean-blogPlatform/internal/domain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type postgresVoteRepository struct {
	Conn *gorm.DB
}

func NewPostgresVoteRepository(conn *gorm.DB) domain.VoteRepository {
	return &postgresVoteRepository{conn}
}

func (r *postgresVoteRepository) Set(visitor string, value int) error {
	if value == 0 {
		return r.Conn.Where("visitor = ?", visitor).Delete(&domain.Vote{}).Error
	}
	return r.Conn.Clauses(clause.OnConflict{UpdateAll: true}).Create(&domain.Vote{Visitor: visitor, Value: value}).Error
}

func (r *postgresVoteRepository) Counts() (domain.VoteCounts, error) {
	var counts domain.VoteCounts
	err := r.Conn.Model(&domain.Vote{}).
		Select("COUNT(*) FILTER (WHERE value > 0) AS up, COUNT(*) FILTER (WHERE value < 0) AS down").
		Scan(&counts).Error
	return counts, err
}
