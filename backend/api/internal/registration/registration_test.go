package registration

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestPasswordHash(t *testing.T) {
	for _, password := range []string{"12345678", "        ", "пароль😀🔒", "1234567\x00"} {
		first, err := hashPassword(password)
		if err != nil {
			t.Fatal(err)
		}
		second, err := hashPassword(password)
		if err != nil {
			t.Fatal(err)
		}
		if first == second || strings.Contains(first, password) || !VerifyPassword(first, password) || VerifyPassword(first, password+"x") {
			t.Errorf("invalid password hash behavior for %q", password)
		}
	}
	for _, hash := range []string{"", "$argon2id$v=19$m=999999999,t=2,p=1$a$b", "$argon2id$v=19$m=19456,t=2,p=1$%%%$%%%"} {
		if VerifyPassword(hash, "password") {
			t.Errorf("accepted invalid hash %q", hash)
		}
	}
}

func TestValidationWithoutDatabase(t *testing.T) {
	h := NewHandler(nil)
	for _, input := range []string{`{}`, `null`, `{"email":"bad","password":"12345678"}`, `{ "email":"a@-example.com", "password":"12345678" }`, `{ "email":"a@example-.com", "password":"12345678" }`, `{ "email":"a@foo_bar.com", "password":"12345678" }`, `{"email":"a@example.com","password":"абвгдеж"}`, `{"email":"a@example.com","password":"12345678","unknown":true}`, `{} {}`, strings.Repeat(" ", maxBody+1)} {
		w := request(h, input)
		if w.Code != http.StatusBadRequest {
			t.Errorf("input %q: status %d", input, w.Code)
		}
		var response map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response["error"] == "" {
			t.Errorf("invalid error response: %s", w.Body)
		}
	}
}
