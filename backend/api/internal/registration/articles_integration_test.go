package registration

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"link-helper/backend/api/internal/articles"
)

func TestArticlesIntegration(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	for _, email := range []string{"one@example.com", "two@example.com"} {
		if w := request(NewHandler(pool), body(email, "password123")); w.Code != 201 {
			t.Fatal(w.Body)
		}
	}
	for i, token := range []string{"first-session", "second-session"} {
		sum := sha256.Sum256([]byte(token))
		if _, err := pool.Exec(ctx, "INSERT INTO sessions (user_id, token_hash, expires_at) VALUES ($1,$2,now()+interval '1 day')", i+1, sum[:]); err != nil {
			t.Fatal(err)
		}
	}
	h := articles.New(pool)
	call := func(method, token, body string, csrf bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/articles", strings.NewReader(body))
		if token != "" {
			r.Header.Set("Cookie", "link_helper_session="+token)
		}
		r.Header.Set("Content-Type", "application/json")
		if csrf {
			r.Header.Set("X-Requested-With", "XMLHttpRequest")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := call("GET", "", "", false); w.Code != 401 {
		t.Fatalf("anonymous read %d", w.Code)
	}
	if w := call("POST", "", `{"url":"https://example.com"}`, true); w.Code != 401 {
		t.Fatalf("anonymous create %d", w.Code)
	}
	if w := call("POST", "first-session", `{"url":"https://example.com"}`, false); w.Code != 403 {
		t.Fatalf("CSRF %d", w.Code)
	}
	for _, bad := range []string{"ftp://example.com", "https://", "javascript:alert(1)", "http://example.com:bad"} {
		b, _ := json.Marshal(map[string]string{"url": bad})
		if w := call("POST", "first-session", string(b), true); w.Code != 400 {
			t.Fatalf("invalid %q: %d %s", bad, w.Code, w.Body)
		}
	}
	for _, u := range []string{"http://example.com/a#part", "https://example.org/new"} {
		b, _ := json.Marshal(map[string]string{"url": u})
		if w := call("POST", "first-session", string(b), true); w.Code != 201 {
			t.Fatalf("create %d %s", w.Code, w.Body)
		}
	}
	w := call("GET", "first-session", "", false)
	var got []struct {
		URL    string `json:"url"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || len(got) != 2 || got[0].URL != "https://example.org/new" || got[1].URL != "http://example.com/a#part" || got[0].Status != "processing" {
		t.Fatalf("list %d %s %v", w.Code, w.Body, err)
	}
	if w = call("GET", "second-session", "", false); w.Code != 200 || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("isolation %d %s", w.Code, w.Body)
	}
	var jobs int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM article_jobs").Scan(&jobs); err != nil || jobs != 2 {
		t.Fatalf("jobs %d %v", jobs, err)
	}
	if _, err := pool.Exec(ctx, `CREATE FUNCTION reject_job() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'test'; END $$; CREATE TRIGGER reject_job BEFORE INSERT ON article_jobs FOR EACH ROW EXECUTE FUNCTION reject_job()`); err != nil {
		t.Fatal(err)
	}
	if w = call("POST", "first-session", `{"url":"https://rollback.example"}`, true); w.Code != 500 {
		t.Fatalf("failed job %d", w.Code)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM articles").Scan(&n); err != nil || n != 2 {
		t.Fatalf("rollback articles=%d err=%v", n, err)
	}
}

func TestArticleReadingIntegration(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	for _, email := range []string{"reader@example.com", "other@example.com"} {
		if w := request(NewHandler(pool), body(email, "password123")); w.Code != 201 {
			t.Fatal(w.Body)
		}
	}
	for i, token := range []string{"reader-token", "other-token"} {
		sum := sha256.Sum256([]byte(token))
		if _, err := pool.Exec(ctx, "INSERT INTO sessions (user_id, token_hash, expires_at) VALUES ($1,$2,now()+interval '1 day')", i+1, sum[:]); err != nil {
			t.Fatal(err)
		}
	}
	var id int64
	if err := pool.QueryRow(ctx, `INSERT INTO articles (user_id,url,status,title,content) VALUES (1,'https://example.com/gone','ready','Saved title','<p>Saved text</p>') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	h := articles.New(pool)
	for _, tc := range []struct {
		token string
		code  int
	}{{"reader-token", 200}, {"other-token", 404}, {"", 401}} {
		r := httptest.NewRequest("GET", fmt.Sprintf("/articles/%d", id), nil)
		if tc.token != "" {
			r.Header.Set("Cookie", "link_helper_session="+tc.token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Fatalf("%s: %d %s", tc.token, w.Code, w.Body)
		}
		if tc.code == 200 && !strings.Contains(w.Body.String(), "Saved text") {
			t.Fatal(w.Body)
		}
	}
}
