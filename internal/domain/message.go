package domain

import "time"

// Message adalah pesan pengunjung buat penulis. Cuma bisa dibaca lewat /admin.
type Message struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"not null"`
	Content   string `gorm:"type:text;not null"`
	CreatedAt time.Time
}

func (Message) TableName() string { return "visitor_messages" }

type MessageRepository interface {
	Create(m *Message) error
	FetchAll() ([]Message, error)
	Count() (int64, error)
	Delete(id int) error
}
