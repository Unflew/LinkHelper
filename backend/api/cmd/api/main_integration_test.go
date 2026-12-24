package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestAPIChild(t *testing.T) {
	if os.Getenv("LINK_HELPER_API_TEST_CHILD") != "1" {
		t.Skip("helper process")
	}
	if err := run(); err != nil {
		t.Fatal(err)
	}
}

func TestAPIStartupIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	var suffix string
	if err := pool.QueryRow(ctx, "SELECT md5(random()::text || clock_timestamp()::text)").Scan(&suffix); err != nil {
		t.Fatal(err)
	}
	schema := "api_test_" + suffix
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err := pool.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	parsed, err := url.Parse(databaseURL)
	if err != nil || parsed.Host == "" {
		t.Fatalf("TEST_DATABASE_URL must be a PostgreSQL URL: %v", err)
	}
	q := parsed.Query()
	q.Set("search_path", schema)
	parsed.RawQuery = q.Encode()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	listener.Close()
	client := &http.Client{Timeout: time.Second}
	start := func() func() {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestAPIChild$")
		for _, e := range os.Environ() {
			if !strings.HasPrefix(e, "DATABASE_URL=") && !strings.HasPrefix(e, "HTTP_ADDR=") && !strings.HasPrefix(e, "LINK_HELPER_API_TEST_CHILD=") {
				cmd.Env = append(cmd.Env, e)
			}
		}
		cmd.Env = append(cmd.Env, "DATABASE_URL="+parsed.String(), "HTTP_ADDR="+addr, "LINK_HELPER_API_TEST_CHILD=1")
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		stopped := false
		stop := func() {
			if stopped {
				return
			}
			stopped = true
			_ = cmd.Process.Signal(os.Interrupt)
			select {
			case err := <-done:
				if err != nil {
					t.Errorf("API process: %v", err)
				}
			case <-time.After(5 * time.Second):
				_ = cmd.Process.Kill()
				<-done
				t.Error("API did not stop")
			}
		}
		t.Cleanup(stop)
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			select {
			case err := <-done:
				stopped = true
				t.Fatalf("API exited before becoming ready: %v", err)
			default:
			}
			resp, err := client.Get("http://" + addr + "/readyz")
			if err == nil {
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					return stop
				}
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatal("API did not become ready")
		return nil
	}
	create := func() int {
		t.Helper()
		resp, err := client.Post("http://"+addr+"/users", "application/json", strings.NewReader(`{"email":"startup@example.com","password":"12345678"}`))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		io.Copy(io.Discard, resp.Body)
		return resp.StatusCode
	}
	stop := start()
	if got := create(); got != http.StatusCreated {
		t.Fatalf("initial registration status %d", got)
	}
	stop()
	stop = start()
	defer stop()
	if got := create(); got != http.StatusConflict {
		t.Fatalf("after restart registration status %d", got)
	}
	var users, migrations int
	if err := pool.QueryRow(ctx, fmt.Sprintf("SELECT (SELECT count(*) FROM %s.users), (SELECT count(*) FROM %s.schema_migrations)", quoted, quoted)).Scan(&users, &migrations); err != nil {
		t.Fatal(err)
	}
	if users != 1 || migrations != 3 {
		t.Fatalf("users=%d migrations=%d", users, migrations)
	}
}
