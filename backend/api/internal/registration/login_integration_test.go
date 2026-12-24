package registration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"link-helper/backend/api/internal/login"
)

func TestLoginIntegration(t *testing.T) {
	pool := testPool(t)
	if w := request(NewHandler(pool), `{"email":"person@example.com","password":"password123"}`); w.Code != 201 {
		t.Fatalf("register: %d %s", w.Code, w.Body)
	}
	store := login.Postgres{Pool: pool}
	handler := login.New(store, VerifyPassword, false)
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"existing", `{"email":" PERSON@example.com ","password":"password123"}`, 200},
		{"wrong password", `{"email":"person@example.com","password":"incorrect"}`, 401},
		{"unknown", `{"email":"missing@example.com","password":"password123"}`, 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest("POST", "/sessions", strings.NewReader(tc.body)))
			if w.Code != tc.status {
				t.Fatalf("login status %d: %s", w.Code, w.Body)
			}
			if tc.status != 200 {
				if len(w.Result().Cookies()) != 0 {
					t.Fatal("unauthorized cookie")
				}
				return
			}
			cookies := w.Result().Cookies()
			if len(cookies) != 1 {
				t.Fatal("missing session cookie")
			}
			me := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/sessions/me", nil)
			req.AddCookie(cookies[0])
			store.Me(me, req)
			var user map[string]any
			if err := json.Unmarshal(me.Body.Bytes(), &user); err != nil || me.Code != http.StatusOK || user["email"] != "person@example.com" {
				t.Fatalf("me: %d %s", me.Code, me.Body)
			}
		})
	}
	w := httptest.NewRecorder()
	store.Me(w, httptest.NewRequest("GET", "/sessions/me", nil))
	if w.Code != 401 {
		t.Fatalf("missing cookie status %d", w.Code)
	}
}
