package registration

import (
	"net/mail"
	"strings"
	"unicode"
)

func validEmail(s string) bool {
	if len(s) == 0 || len(s) > 254 || strings.IndexFunc(s, unicode.IsSpace) >= 0 || strings.ContainsRune(s, 0) {
		return false
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s || addr.Name != "" {
		return false
	}
	parts := strings.Split(s, "@")
	if len(parts) != 2 || len(parts[0]) == 0 || len(parts[0]) > 64 || len(parts[1]) == 0 || len(parts[1]) > 253 {
		return false
	}
	for _, label := range strings.Split(parts[1], ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, ch := range label {
			if !(ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9' || ch == '-') {
				return false
			}
		}
	}
	return true
}
