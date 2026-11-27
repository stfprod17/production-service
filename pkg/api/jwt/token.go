package jwt

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type Claims struct {
	Subject   string `json:"sub"`
	ExpiresAt int64  `json:"exp"`
}
type Service struct{ secret []byte }

func New(secret string) *Service { return &Service{secret: []byte(secret)} }
func (s *Service) Issue(subject string, ttl time.Duration) (string, error) {
	c := Claims{Subject: subject, ExpiresAt: time.Now().Add(ttl).Unix()}
	b, e := json.Marshal(c)
	if e != nil {
		return "", e
	}
	p := base64.RawURLEncoding.EncodeToString(b)
	return p + "." + s.sign(p), nil
}
func (s *Service) Verify(token string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 || !hmac.Equal([]byte(parts[1]), []byte(s.sign(parts[0]))) {
		return Claims{}, errors.New("invalid token")
	}
	b, e := base64.RawURLEncoding.DecodeString(parts[0])
	if e != nil {
		return Claims{}, errors.New("invalid token")
	}
	var c Claims
	if e = json.Unmarshal(b, &c); e != nil || c.ExpiresAt < time.Now().Unix() {
		return Claims{}, errors.New("expired token")
	}
	return c, nil
}
func (s *Service) sign(payload string) string {
	m := hmac.New(sha256.New, s.secret)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}
