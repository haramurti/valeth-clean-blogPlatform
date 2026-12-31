package domain

import (
	"slices"
	"strings"
	"time"
)

// Bagian berat, kebiasaan, dan ibadah nggak pernah tampil ke pengunjung
const (
	DayPrivate = 0
	DayPublic  = 2 // mood dan hal baiknya aja
)

// Day adalah jurnal satu hari
type Day struct {
	Date       string `gorm:"primaryKey;size:10"`     // 2026-12-31, waktu WIB
	Mood       int    `gorm:"type:smallint;not null"` // 1 buruk sampai 5 keren, 0 belum dipilih
	Story      string `gorm:"not null;default:''"`    // cerita bebas
	Feelings   string `gorm:"not null;default:''"`    // kunci dari daftar pilihan, pisah koma
	Habits     string `gorm:"not null;default:''"`
	Good1      string `gorm:"not null;default:''"`
	Good2      string `gorm:"not null;default:''"`
	Good3      string `gorm:"not null;default:''"`
	GoodWhy    string `gorm:"not null;default:''"`
	Heavy      string `gorm:"not null;default:''"`
	Control    string `gorm:"not null;default:''"`
	Tomorrow   string `gorm:"not null;default:''"`
	Visibility int    `gorm:"type:smallint;not null;default:0"`
	UpdatedAt  time.Time
}

func (Day) TableName() string { return "journal_days" }

func (d Day) Has(key string) bool {
	return slices.Contains(strings.Split(d.Feelings+","+d.Habits, ","), key)
}

// Empty true kalau kertasnya masih kosong
func (d Day) Empty() bool {
	return d == Day{Date: d.Date, Visibility: d.Visibility, UpdatedAt: d.UpdatedAt}
}

// Good balikin hal baik yang diisi aja
func (d Day) Good() []string {
	return slices.DeleteFunc([]string{d.Good1, d.Good2, d.Good3}, func(s string) bool { return s == "" })
}

type DayRepository interface {
	// All urut dari tanggal paling lama
	All() ([]Day, error)
	Save(day *Day) error
	Delete(date string) error
}
