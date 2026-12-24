package login

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeStore struct {
	hash      string
	lookupErr error
	sessions  int
}

func (s *fakeStore) Lookup(_ context.Context, email string) (int64, string, error) {
	if email != "user@example.com" {
		return 0, "", ErrNotFound
	}
	return 7, s.hash, s.lookupErr
}
func (s *fakeStore) CreateSession(_ context.Context, id int64, tokenHash []byte) error {
	if id != 7 || len(tokenHash) != 32 {
		return errors.New("bad session")
	}
	s.sessions++
	return nil
}
func TestLogin(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
		sessions   int
	}{
		{"existing user", `{"email":" USER@example.com ","password":"correct"}`, 200, 1},
		{"wrong password", `{"email":"user@example.com","password":"wrong"}`, 401, 0},
		{"unknown user", `{"email":"missing@example.com","password":"correct"}`, 401, 0},
		{"invalid body", `{"email":"user@example.com"} {}`, 400, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &fakeStore{hash: "stored"}
			h := New(s, func(hash, password string) bool { return hash == "stored" && password == "correct" }, false)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/sessions", strings.NewReader(tc.body)))
			if w.Code != tc.status || s.sessions != tc.sessions {
				t.Fatalf("status=%d sessions=%d body=%s", w.Code, s.sessions, w.Body.String())
			}
			cookies := w.Result().Cookies()
			if tc.sessions == 1 {
				if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode || cookies[0].Value == "" {
					t.Fatalf("unsafe or missing cookie: %v", cookies)
				}
			} else if len(cookies) != 0 {
				t.Fatal("unexpected session cookie")
			}
		})
	}
}
