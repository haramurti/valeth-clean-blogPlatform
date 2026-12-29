package utils

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const minSecretLength = 32

// KUNCI RAHASIA (Jangan sampe orang tau), diambil dari env JWT_SECRET.
// Dibaca pas dipanggil, bukan di var global, karena .env baru di-load di main().
func secretKey() ([]byte, error) {
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < minSecretLength {
		return nil, fmt.Errorf("JWT_SECRET wajib diisi, minimal %d karakter", minSecretLength)
	}
	return []byte(secret), nil
}

// CheckSecret dipanggil pas startup biar server gak jalan tanpa kunci yang aman.
func CheckSecret() error {
	_, err := secretKey()
	return err
}

// 1. FUNGSI BIKIN TOKEN (Dipake pas Login)
func GenerateToken(userID uint) (string, error) {
	key, err := secretKey()
	if err != nil {
		return "", err
	}

	// Isi data token (Claims)
	claims := jwt.MapClaims{
		"user_id": userID,                                // Simpan ID User
		"exp":     time.Now().Add(24 * time.Hour).Unix(), // Kadaluarsa 24 jam
	}

	// Bikin Token pakai metode HS256
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Tanda tangani token pakai Secret Key
	return token.SignedString(key)
}

// 2. FUNGSI BACA TOKEN (Dipake pas User buka halaman)
func ParseToken(tokenString string) (uint, error) {
	// Coba buka segelnya
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Pastikan metodenya bener HMAC
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("metode sign ngaco")
		}
		return secretKey()
	})

	if err != nil {
		return 0, err
	}

	// Kalau segel aman, ambil datanya
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// Ambil user_id (Data JSON itu float64, harus dicasting)
		userID := uint(claims["user_id"].(float64))
		return userID, nil
	}

	return 0, fmt.Errorf("token tidak valid")
}
