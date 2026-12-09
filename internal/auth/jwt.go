package auth

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"
)

func jwtExpiresAt(token string) *time.Time {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return nil
	}
	payloadRaw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		normalized := base64.RawURLEncoding.WithPadding(base64.NoPadding)
		payloadRaw, err = normalized.DecodeString(parts[1])
		if err != nil {
			return nil
		}
	}
	var payload struct {
		Exp int64 `json:"exp"`
	}
	if err := json.Unmarshal(payloadRaw, &payload); err != nil || payload.Exp <= 0 {
		return nil
	}
	t := time.Unix(payload.Exp, 0)
	return &t
}

func shouldRefreshJWT(token string) bool {
	exp := jwtExpiresAt(token)
	if exp == nil {
		return false
	}
	return time.Now().After(exp.Add(-5 * time.Minute))
}
