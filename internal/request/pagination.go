package request

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
)

type Pagination struct {
	Next    string `json:"next"`
	Limit   int    `json:"limit"`
	HasMore bool   `json:"has_more"`
}

func (p *Pagination) ShipCursor() {
	if p.Next != "" {
		p.Next = EncodeCursor(p.Next, []byte(TempSecret))
	}
}

func NewPagination(Next string, Limit int, HasMore bool) *Pagination {
	return &Pagination{Next, Limit, HasMore}
}

var TempSecret = "TEMPORARY_SECRET"

func EncodeCursor(code string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(code))
	sig := h.Sum(nil)[:16]

	payload := append([]byte(code+"|"), sig...)
	return base64.RawURLEncoding.EncodeToString(payload)
}

func DecodeCursor(cursor string, secret []byte) (string, bool) {
	data, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return "", false
	}

	parts := bytes.SplitN(data, []byte("|"), 2)
	if len(parts) != 2 {
		return "", false
	}

	code := string(parts[0])
	sig := parts[1]

	h := hmac.New(sha256.New, secret)
	h.Write([]byte(code))
	expected := h.Sum(nil)[:16]

	if !hmac.Equal(sig, expected) {
		return "", false
	}

	return code, true
}
