package repository

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
)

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
