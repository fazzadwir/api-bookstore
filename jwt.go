package main

// Token login berformat JWT (JSON Web Token), ditandatangani dengan HMAC-SHA256.
//
// Bentuknya tiga bagian yang dipisah titik: header.isi.tandatangan. Isinya bisa DIBACA siapa saja
// (hanya base64), tetapi tidak bisa DIUBAH tanpa JWT_SECRET. Jangan taruh data rahasia di dalamnya.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"strings"
	"time"
)

// Claims adalah isi token. Role sengaja tidak ditaruh di sini: role dibaca dari database di setiap
// request, jadi perubahan role langsung berlaku.
type Claims struct {
	UserID   int64 `json:"uid"` // users.id, atau customers.id untuk token pembeli
	Version  int   `json:"ver"` // harus sama dengan token_version di database
	IssuedAt int64 `json:"iat"` // detik Unix
	Expires  int64 `json:"exp"`

	// Audience membedakan token staf (kosong) dari token pembeli ("store"). Keduanya
	// ditandatangani dengan kunci yang sama, jadi tanpa ini token pembeli dengan uid 1 akan
	// diterima sebagai staf dengan id 1.
	Audience string `json:"aud,omitempty"`
}

var errToken = errors.New("token tidak valid atau sudah kedaluwarsa")

// Satu-satunya header yang diterima. Header token yang masuk harus sama persis, jadi token dengan
// "alg": "none" atau algoritma lain otomatis ditolak.
var jwtHeader = base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))

func signature(secret []byte, data string) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func signToken(secret []byte, c Claims) (string, error) {
	body, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	data := jwtHeader + "." + base64.RawURLEncoding.EncodeToString(body)
	return data + "." + signature(secret, data), nil
}

func parseToken(secret []byte, token string, now time.Time) (Claims, error) {
	var c Claims
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != jwtHeader {
		return c, errToken
	}
	// hmac.Equal membandingkan dalam waktu tetap, supaya tanda tangan tidak bisa ditebak per huruf.
	if !hmac.Equal([]byte(parts[2]), []byte(signature(secret, parts[0]+"."+parts[1]))) {
		return c, errToken
	}
	body, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || json.Unmarshal(body, &c) != nil || now.Unix() >= c.Expires {
		return Claims{}, errToken
	}
	return c, nil
}

// loadJWTSecret membaca JWT_SECRET. Bila kosong, dibuat acak: cukup untuk laptop, tetapi semua
// orang harus login ulang setiap aplikasi di-restart.
func loadJWTSecret() ([]byte, error) {
	s := os.Getenv("JWT_SECRET")
	if s == "" {
		slog.Warn("JWT_SECRET kosong, memakai kunci acak: token login hangus saat aplikasi restart")
		return []byte(rand.Text() + rand.Text()), nil
	}
	if len(s) < 32 {
		return nil, errors.New("minimal 32 karakter, buat dengan: openssl rand -hex 32")
	}
	return []byte(s), nil
}
