package auth

import (
	"encoding/base64"
	"encoding/json"
	"strings"
)

// headerType returns the "typ" header of a JWT, or "".
func headerType(token string) string {
	head, _, _ := strings.Cut(token, ".")
	raw, err := base64.RawURLEncoding.DecodeString(head)
	if err != nil {
		return ""
	}
	var header struct {
		Type string `json:"typ"`
	}
	if json.Unmarshal(raw, &header) != nil {
		return ""
	}
	return header.Type
}
