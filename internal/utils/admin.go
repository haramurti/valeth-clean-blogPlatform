package utils

import (
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const minPasswordLength = 12

// AdminID adalah ID akun pemilik blog dari env ADMIN_USER_ID. Hasilnya 0 kalau belum diisi.
func AdminID() int {
	id, err := strconv.Atoi(os.Getenv("ADMIN_USER_ID"))
	if err != nil || id < 0 {
		return 0
	}
	return id
}

func IsAdmin(userID int) bool {
	return userID > 0 && userID == AdminID()
}

// IsOwner true buat akun admin dan akun lama milik orang yang sama (OWNER_ALT_USER_IDS, pisah koma).
// Cuma ngaruh ke nama penulis yang tampil, bukan ke izin masuk.
func IsOwner(userID int) bool {
	if IsAdmin(userID) {
		return true
	}
	for _, raw := range strings.Split(os.Getenv("OWNER_ALT_USER_IDS"), ",") {
		if id, err := strconv.Atoi(strings.TrimSpace(raw)); err == nil && id > 0 && id == userID {
			return true
		}
	}
	return false
}

// CheckAdminConfig dipanggil pas startup biar salah setting langsung ketahuan
func CheckAdminConfig() error {
	if AdminID() == 0 {
		return fmt.Errorf("ADMIN_USER_ID wajib diisi dengan ID akun pemilik blog")
	}
	if len(os.Getenv("ADMIN_PASSWORD")) < minPasswordLength {
		return fmt.Errorf("ADMIN_PASSWORD wajib diisi, minimal %d karakter", minPasswordLength)
	}
	return nil
}

// CheckAdminPassword nolak semuanya kalau setting admin belum bener
func CheckAdminPassword(input string) bool {
	if CheckAdminConfig() != nil {
		return false
	}
	// Di-hash dulu biar lama ngeceknya nggak ngebocorin panjang kata sandi
	got, want := sha256.Sum256([]byte(input)), sha256.Sum256([]byte(os.Getenv("ADMIN_PASSWORD")))
	return subtle.ConstantTimeCompare(got[:], want[:]) == 1
}
