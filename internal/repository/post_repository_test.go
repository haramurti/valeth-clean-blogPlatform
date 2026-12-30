package repository

import (
	"strings"
	"testing"

	"valeth-clean-blogPlatform/internal/domain"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DryRun cuma nyusun SQL, nggak nyambung ke database mana pun
func TestUpdateSQL(t *testing.T) {
	db, err := gorm.Open(postgres.Open("host=127.0.0.1 port=1 user=x dbname=x"), &gorm.Config{
		DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	var sql []string
	var vars []any
	_ = db.Callback().Update().After("gorm:update").Register("catat", func(tx *gorm.DB) {
		sql, vars = append(sql, tx.Statement.SQL.String()), tx.Statement.Vars
	})
	post := domain.Post{ID: 5, Title: "a", UserID: 9, Tags: domain.StringArray{"dua kata", "null"}}
	if err := NewPostgresPostRepository(db).Update(&post); err != nil {
		t.Fatal(err)
	}
	if len(sql) != 1 || !strings.HasPrefix(sql[0], `UPDATE "posts" SET`) || !strings.Contains(sql[0], `"user_id"=`) || !strings.Contains(sql[0], `WHERE "id" =`) {
		t.Fatalf("SQL: %v %v", sql, vars)
	}
	tags, _ := post.Tags.Value()
	if tags != `{"dua kata","null"}` {
		t.Errorf("tags: %v", tags)
	}
	var back domain.StringArray
	if err := back.Scan(tags); err != nil || len(back) != 2 || back[0] != "dua kata" {
		t.Errorf("balik: %v %v", back, err)
	}
}
