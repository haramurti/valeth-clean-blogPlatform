package repository

import (
	"valeth-clean-blogPlatform/internal/domain"

	"gorm.io/gorm"
)

type postgresMessageRepository struct {
	Conn *gorm.DB
}

func NewPostgresMessageRepository(conn *gorm.DB) domain.MessageRepository {
	return &postgresMessageRepository{conn}
}

func (r *postgresMessageRepository) Create(m *domain.Message) error {
	return r.Conn.Create(m).Error
}

func (r *postgresMessageRepository) FetchAll() ([]domain.Message, error) {
	var messages []domain.Message
	err := r.Conn.Order("created_at desc").Find(&messages).Error
	return messages, err
}

func (r *postgresMessageRepository) Count() (int64, error) {
	var count int64
	err := r.Conn.Model(&domain.Message{}).Count(&count).Error
	return count, err
}

func (r *postgresMessageRepository) Delete(id int) error {
	return r.Conn.Delete(&domain.Message{}, id).Error
}
