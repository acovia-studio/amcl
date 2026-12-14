package core

import (
	"crypto/md5"
	"fmt"
	"strings"
	"time"
)

const (
	AccountOffline   = "offline"
	AccountMicrosoft = "microsoft"
)

type Account struct {
	ID           string    `json:"id"`
	Type         string    `json:"type"`
	Name         string    `json:"name"`
	UUID         string    `json:"uuid"`
	AccessToken  string    `json:"access_token,omitempty"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	ExpiresAt    time.Time `json:"expires_at,omitempty"`
	XUID         string    `json:"xuid,omitempty"`
	ClientID     string    `json:"client_id,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

func NewOfflineAccount(name string) (Account, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Account{}, fmt.Errorf("player name is required")
	}
	if len([]rune(name)) > 16 {
		return Account{}, fmt.Errorf("player name must be at most 16 characters")
	}
	for _, char := range name {
		if char < 0x20 || char == 0x7f {
			return Account{}, fmt.Errorf("player name contains invalid characters")
		}
	}
	id := OfflineUUID(name)
	return Account{
		ID:        "offline-" + id[:8],
		Type:      AccountOffline,
		Name:      name,
		UUID:      id,
		CreatedAt: time.Now(),
	}, nil
}

// OfflineUUID matches Java's UUID.nameUUIDFromBytes for an offline player.
func OfflineUUID(name string) string {
	sum := md5.Sum([]byte("OfflinePlayer:" + name))
	sum[6] = (sum[6] & 0x0f) | 0x30
	sum[8] = (sum[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}

// NormalizeUUID accepts a UUID with or without dashes and returns the dashed
// lowercase form. It returns an empty string when the input is not a UUID.
func NormalizeUUID(value string) string {
	value = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(value), "-", ""))
	if len(value) != 32 {
		return ""
	}
	for _, char := range value {
		if (char < '0' || char > '9') && (char < 'a' || char > 'f') {
			return ""
		}
	}
	return value[0:8] + "-" + value[8:12] + "-" + value[12:16] + "-" + value[16:20] + "-" + value[20:32]
}

func (a *Account) Normalize() {
	a.Type = strings.ToLower(strings.TrimSpace(a.Type))
	a.Name = strings.TrimSpace(a.Name)
	a.UUID = NormalizeUUID(a.UUID)
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now()
	}
	if a.Type == AccountOffline {
		a.AccessToken = ""
		a.RefreshToken = ""
		a.ExpiresAt = time.Time{}
	}
}

func (a Account) Expired(now time.Time) bool {
	if a.Type != AccountMicrosoft {
		return false
	}
	return !a.ExpiresAt.IsZero() && now.Add(2*time.Minute).After(a.ExpiresAt)
}

func (a Account) TypeLabel() string {
	if a.Type == AccountMicrosoft {
		return "Microsoft"
	}
	return "Offline"
}
