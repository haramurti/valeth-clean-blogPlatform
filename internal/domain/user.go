package domain

import (
	"time"
)

type User struct {
	ID       uint    `json:"id" gorm:"primaryKey"`
	GoogleID *string `json:"-" gorm:"unique;default:null"` // Jangan pernah keluar lewat API
	Email    string  `json:"-" gorm:"uniqueIndex"`         // Email harus unik, jangan keluar lewat API
	Name     string  `json:"name"`
	Avatar   string  `json:"avatar"` // URL foto profil Google

	Bio string `json:"-" gorm:"type:text;not null;default:''"`
	// Grid disimpen sebagai JSON, kuncinya dari gridSlots
	Grid     map[string]GridCell `json:"-" gorm:"type:text;serializer:json"`
	Password string              `json:"-"`

	// Verified nyalain centang biru di sebelah nama. Diisi server buat pemilik blog, nggak disimpen.
	Verified bool `json:"-" gorm:"-"`

	CreatedAt time.Time `json:"created_at"`

	//buat bookmars

	Bookmarks []Post `json:"bookmarks" gorm:"many2many:user_bookmarks;"`

	// Relasi: Satu User bisa punya banyak Post
	// 'omitempty' biar kalau di-json-kan user gak bawa gerbong postingan kalau gak diminta
	Posts []Post `json:"posts,omitempty" gorm:"foreignKey:UserID"`
}

// Kontrak kerja buat ngurus User di Database nanti
type UserRepository interface {
	FindByGoogleID(googleID string) (User, error)
	Create(user *User) error
	GetByID(id int) (User, error)
	Update(user *User) error
	GetByEmail(email string) (*User, error) // kamis 22 baru ini

	Store(user *User) error // kamis 22 baru ini

	ToggleBookmark(userID int, postID int) error
	GetBookmarks(userID int) ([]Post, error)
}

// Kontrak kerja buat Logic User (Business Logic)
type UserUseCase interface {
	CheckGoogleLogin(string) (User, error)
	RegisterUser(user *User) error
	GetProfile(id int) (User, error)
	UpdateUser(user *User) error

	RegisterManual(user *User) error                   //baru ini kamis 22
	LoginManual(email, password string) (*User, error) //baru ini kamis 22

	//baru buat bookmark
	ToggleBookmark(userID int, postID int) error
	GetBookmarks(userID int) ([]Post, error)
}
