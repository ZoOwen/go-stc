package token

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateParse(t *testing.T) {
	m := NewManager("secret", time.Hour)
	s, err := m.Generate(7)
	if err != nil {
		t.Fatal(err)
	}
	if uid, err := m.Parse(s); err != nil || uid != 7 {
		t.Errorf("Parse = %d, %v; want 7, nil", uid, err)
	}
}

func TestParseRejects(t *testing.T) {
	sign := func(method jwt.SigningMethod, key any, c jwt.MapClaims) string {
		s, err := jwt.NewWithClaims(method, c).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	secret := []byte("secret")
	future := time.Now().Add(time.Hour).Unix()
	past := time.Now().Add(-time.Hour).Unix()

	tests := map[string]string{
		"garbage":       "abc",
		"expired":       sign(jwt.SigningMethodHS256, secret, jwt.MapClaims{"uid": 7, "exp": past}),
		"no expiration": sign(jwt.SigningMethodHS256, secret, jwt.MapClaims{"uid": 7}),
		"no uid":        sign(jwt.SigningMethodHS256, secret, jwt.MapClaims{"exp": future}),
		"wrong secret":  sign(jwt.SigningMethodHS256, []byte("other"), jwt.MapClaims{"uid": 7, "exp": future}),
		"HS512":         sign(jwt.SigningMethodHS512, secret, jwt.MapClaims{"uid": 7, "exp": future}),
		"alg none":      sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, jwt.MapClaims{"uid": 7, "exp": future}),
	}
	m := NewManager("secret", time.Hour)
	for name, s := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := m.Parse(s); !errors.Is(err, ErrInvalidToken) {
				t.Errorf("err = %v, want ErrInvalidToken", err)
			}
		})
	}
}
