package config

import (
	"fmt"
	"os"
	"valeth-clean-blogPlatform/internal/domain"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewDatabase() (*gorm.DB, error) {

	dsn := os.Getenv("DB_DSN")
	if dsn == " " {
		fmt.Println("error : empty dsn env")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	err = db.AutoMigrate(&domain.User{}, &domain.Post{}, &domain.Comment{}, &domain.Message{}, &domain.Vote{}, &domain.Reaction{}, &domain.Day{})
	if err != nil {
		return nil, fmt.Errorf("failed to migrate database: %v", err)
	}
	// Supabase buka tabel public lewat API-nya. RLS nutup jalur itu, server ini tetap bisa baca karena pemilik tabelnya.
	for _, table := range []string{"visitor_messages", "profile_votes", "post_reactions", "journal_days"} {
		if err := db.Exec("ALTER TABLE " + table + " ENABLE ROW LEVEL SECURITY").Error; err != nil {
			return nil, fmt.Errorf("gagal ngunci tabel %s: %w", table, err)
		}
	}

	return db, nil
}
