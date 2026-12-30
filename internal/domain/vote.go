package domain

import "time"

// Vote adalah pendapat satu browser soal profil: 1 setuju, -1 nggak setuju
type Vote struct {
	Visitor   string `gorm:"primaryKey;size:36"` // ID acak dari cookie, bukan data orangnya
	Value     int    `gorm:"type:smallint;not null"`
	UpdatedAt time.Time
}

func (Vote) TableName() string { return "profile_votes" }

type VoteCounts struct{ Up, Down int64 }

type VoteRepository interface {
	// Set dengan nilai 0 artinya batal milih
	Set(visitor string, value int) error
	Counts() (VoteCounts, error)
}
