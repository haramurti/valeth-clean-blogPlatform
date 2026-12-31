package http

import (
	"log"
	"os"
	"sync"
	"time"

	"valeth-clean-blogPlatform/internal/domain"
	"valeth-clean-blogPlatform/internal/utils"

	"github.com/gofiber/fiber/v2"
)

const profileCacheTime = time.Minute

// OwnerProfile nyimpen profil pemilik blog sebentar di memori, soalnya dipakai di semua halaman
type OwnerProfile struct {
	users    domain.UserUseCase
	mu       sync.Mutex
	user     domain.User
	loadedAt time.Time
}

func NewOwnerProfile(users domain.UserUseCase) *OwnerProfile {
	return &OwnerProfile{users: users}
}

// Get balikin profil terakhir yang diketahui kalau database lagi bermasalah
func (o *OwnerProfile) Get() domain.User {
	if o == nil {
		return domain.User{}
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if time.Since(o.loadedAt) < profileCacheTime {
		return o.user
	}
	user, err := o.users.GetProfile(utils.AdminID())
	user.Verified = true
	if err != nil {
		log.Println("Gagal ambil profil:", err)
		return o.user
	}
	o.user, o.loadedAt = user, time.Now()
	return user
}

// Update baca ulang dari database dulu, biar kolom lain nggak ketimpa data lama
func (o *OwnerProfile) Update(change func(*domain.User)) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	user, err := o.users.GetProfile(utils.AdminID())
	if err != nil {
		return err
	}
	change(&user)
	if err := o.users.UpdateUser(&user); err != nil {
		return err
	}
	user.Verified = true
	o.user, o.loadedAt = user, time.Now()
	return nil
}

// Middleware nyediain .Profile dan .IsOwner buat semua template
// ownerLogo cuma tampil buat pemilik blog dan nggak ikut ke git
var ownerLogo = "./private/logo.png"

func (o *OwnerProfile) Middleware(c *fiber.Ctx) error {
	userID, err := utils.ParseToken(c.Cookies(sessionCookie))
	isOwner := err == nil && utils.IsAdmin(int(userID))
	hasLogo := false
	if isOwner {
		_, err := os.Stat(ownerLogo)
		hasLogo = err == nil
	}
	if err := c.Bind(fiber.Map{"Profile": o.Get(), "IsOwner": isOwner, "OwnerLogo": hasLogo}); err != nil {
		return err
	}
	return c.Next()
}

// AuthorOf: tulisan pemilik blog selalu pakai profil terbarunya, dari akun mana pun
func (o *OwnerProfile) AuthorOf(p domain.Post) domain.User {
	if utils.IsOwner(int(p.UserID)) {
		if owner := o.Get(); owner.ID != 0 {
			return owner
		}
		p.User.Verified = true
	}
	return p.User
}
