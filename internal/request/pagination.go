package request

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"sync"
)

type Pagination struct {
	Next    string `json:"next"`
	Limit   int    `json:"limit"`
	HasMore bool   `json:"has_more"`
}

func (p *Pagination) ShipCursor() error {
	if p.Next != "" {
		cursor, err := EncodeCursor(p.Next)
		if err != nil {
			return err
		}
		p.Next = cursor
	}
	return nil
}

func NewPagination(Next string, Limit int, HasMore bool) *Pagination {
	return &Pagination{Next, Limit, HasMore}
}

var (
	cachedSecret []byte
	secretOnce   sync.Once
	secretErr    error
)

func getSecret() ([]byte, error) {
	secretOnce.Do(func() {
		key := os.Getenv("SECRET_KEY")
		if key == "" {
			secretErr = fmt.Errorf("SECRET_KEY is missing try to create one with generateKey command")
			return
		}
		secret, err := base64.StdEncoding.DecodeString(key)
		if err != nil {
			secretErr = fmt.Errorf("Invalid SECRET_KEY %w", err)
		}
		cachedSecret = secret
	})
	return cachedSecret, secretErr
}

func EncodeCursor(code string) (string, error) {
	secret, err := getSecret()
	if err != nil {
		return "", err
	}
	codeB64 := base64.RawURLEncoding.EncodeToString([]byte(code))
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(codeB64))
	sig := h.Sum(nil)[:16]

	payload := append([]byte(codeB64+"|"), sig...)
	return base64.RawURLEncoding.EncodeToString(payload), nil
}

func DecodeCursor(cursor string) (string, bool) {
	secret, err := getSecret()
	if err != nil {
		return "", false
	}
	data, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return "", false
	}

	parts := bytes.SplitN(data, []byte("|"), 2)
	if len(parts) != 2 {
		return "", false
	}

	codeB64 := parts[0]
	sig := parts[1]

	h := hmac.New(sha256.New, secret)
	h.Write(codeB64)
	expected := h.Sum(nil)[:16]

	if !hmac.Equal(sig, expected) {
		return "", false
	}
	// get real code from B64 code
	codeBytes, err := base64.RawURLEncoding.DecodeString(string(codeB64))
	if err != nil {
		return "", false
	}

	return string(codeBytes), true
}
