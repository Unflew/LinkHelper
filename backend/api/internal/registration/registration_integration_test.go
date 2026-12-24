package registration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"link-helper/backend/api/internal/migrations"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if err := admin.Ping(ctx); err != nil {
		admin.Close()
		t.Fatalf("connect to test database: %v", err)
	}
	schema := fmt.Sprintf("registration_test_%d", os.Getpid())
	// A random temporary schema lets concurrent test processes share a test database safely.
	var suffix string
	if err := admin.QueryRow(ctx, "SELECT md5(random()::text || clock_timestamp()::text)").Scan(&suffix); err != nil {
		t.Fatal(err)
	}
	schema += "_" + suffix
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, err := admin.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE")
		if err != nil {
			t.Errorf("drop test schema: %v", err)
		}
		admin.Close()
	})
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := migrations.Apply(ctx, pool); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	return pool
}

func request(h http.Handler, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func countUsers(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM users").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
func body(email, password string) string {
	b, _ := json.Marshal(map[string]string{"email": email, "password": password})
	return string(b)
}

func TestRegistrationIntegration(t *testing.T) {
	pool := testPool(t)
	h := NewHandler(pool)
	t.Run("successful registration and duplicate", func(t *testing.T) {
		pass := "пароль 🔒 и пробелы"
		w := request(h, body("  User@Example.COM  ", pass))
		if w.Code != http.StatusCreated {
			t.Fatalf("status %d: %s", w.Code, w.Body)
		}
		var got map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got["email"] != "user@example.com" || got["id"] == nil || got["created_at"] == nil {
			t.Fatalf("unexpected response: %v", got)
		}
		if len(got) != 3 || strings.Contains(w.Body.String(), pass) {
			t.Fatalf("private data in response: %s", w.Body)
		}
		var hash string
		if err := pool.QueryRow(context.Background(), "SELECT password_hash FROM users WHERE email = $1", "user@example.com").Scan(&hash); err != nil {
			t.Fatal(err)
		}
		if hash == pass || !VerifyPassword(hash, pass) || VerifyPassword(hash, "wrong password") {
			t.Fatal("password hash cannot securely verify the password")
		}
		for _, email := range []string{"user@example.com", " USER@EXAMPLE.COM "} {
			w := request(h, body(email, "12345678"))
			if w.Code != http.StatusConflict {
				t.Errorf("duplicate %q: %d %s", email, w.Code, w.Body)
			}
		}
		if n := countUsers(t, pool); n != 1 {
			t.Fatalf("got %d users", n)
		}
	})
	t.Run("invalid requests", func(t *testing.T) {
		invalid := []string{
			`{}`, `{"email":"","password":"12345678"}`, `{"email":"bad","password":"12345678"}`,
			`{"email":"a @example.com","password":"12345678"}`, `{ "email":"a@-example.com", "password":"12345678" }`, `{ "email":"a@foo_bar.com", "password":"12345678" }`, `{"email":"a@example.com","password":""}`,
			`{"email":"a@example.com","password":"1234567"}`, `{"email":"a@example.com"}`,
			`{"email":1,"password":"12345678"}`, `{"email":"a@example.com","password":"12345678","extra":1}`,
			`{"email":"a@example.com","password":"12345678"} {}`, `null`, `{`,
			body(strings.Repeat("a", 250)+"@example.com", "12345678"), strings.Repeat(" ", 65537),
		}
		before := countUsers(t, pool)
		for i, b := range invalid {
			w := request(h, b)
			if w.Code != http.StatusBadRequest {
				t.Errorf("case %d: status %d: %s", i, w.Code, w.Body)
			}
		}
		if n := countUsers(t, pool); n != before {
			t.Fatalf("invalid requests inserted users: %d -> %d", before, n)
		}
	})
	t.Run("eight arbitrary characters", func(t *testing.T) {
		for i, pass := range []string{"12345678", "        ", "абвгдежз", "!@#$%^&*", "😀😀😀😀😀😀😀😀", "1234567\x00"} {
			w := request(h, body(fmt.Sprintf("valid%d@example.com", i), pass))
			if w.Code != http.StatusCreated {
				t.Errorf("password %q: %d %s", pass, w.Code, w.Body)
			}
		}
		w := request(h, body("short@example.com", "абвгдеж"))
		if w.Code != http.StatusBadRequest {
			t.Errorf("seven runes: %d", w.Code)
		}
	})
	t.Run("concurrent duplicates", func(t *testing.T) {
		before := countUsers(t, pool)
		const n = 6
		codes := make(chan int, n)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); codes <- request(h, body("race@example.com", "12345678")).Code }()
		}
		wg.Wait()
		close(codes)
		created, conflict := 0, 0
		for code := range codes {
			if code == http.StatusCreated {
				created++
			} else if code == http.StatusConflict {
				conflict++
			} else {
				t.Errorf("unexpected status %d", code)
			}
		}
		if created != 1 || conflict != n-1 || countUsers(t, pool) != before+1 {
			t.Errorf("created=%d conflict=%d", created, conflict)
		}
	})
}

func TestUnavailableDatabaseIntegration(t *testing.T) {
	pool := testPool(t)
	h := NewHandler(pool)
	pool.Close()
	w := request(h, body("test@example.com", "12345678"))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	b, _ := io.ReadAll(bytes.NewReader(w.Body.Bytes()))
	if strings.Contains(string(b), "closed") {
		t.Fatalf("database details leaked: %s", b)
	}
}
