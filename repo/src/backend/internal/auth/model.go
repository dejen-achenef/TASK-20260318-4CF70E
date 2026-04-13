package auth

import "time"

const SessionTTL = 8 * time.Hour

type LoginResult struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

type CurrentUser struct {
	UserID         int64  `json:"user_id"`
	Username       string `json:"username"`
	PhoneMasked    string `json:"phone"`
	IDNumberMasked string `json:"id_number"`
}
