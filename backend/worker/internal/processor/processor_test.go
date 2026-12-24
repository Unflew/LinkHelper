package processor

import (
	"io"
	"net/http"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestPublicAddress(t *testing.T) {
	for _, tc := range []struct {
		ip     string
		public bool
	}{
		{"127.0.0.1", false}, {"10.0.0.1", false}, {"169.254.169.254", false}, {"192.168.1.1", false}, {"::1", false}, {"::ffff:127.0.0.1", false}, {"fc00::1", false}, {"8.8.8.8", true}, {"2606:4700:4700::1111", true},
	} {
		if got := publicIP(netip.MustParseAddr(tc.ip)); got != tc.public {
			t.Errorf("%s: got %v", tc.ip, got)
		}
	}
}

func TestExtractSafeArticle(t *testing.T) {
	title, content, err := extract(strings.NewReader(`<html><head><title>Page title</title><script>alert(1)</script></head><body><nav>Navigation</nav><article><h1>Article title</h1><p onclick="alert(1)">Hello <b>world</b></p><script>alert(1)</script><iframe src="https://evil.example"></iframe><img src=x onerror=alert(1)><a href="javascript:alert(1)">link</a></article></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	if title != "Article title" {
		t.Fatalf("title: %q", title)
	}
	for _, wanted := range []string{"Hello", "world", "link"} {
		if !strings.Contains(content, wanted) {
			t.Errorf("missing %q in %s", wanted, content)
		}
	}
	for _, forbidden := range []string{"Navigation", "script", "alert", "iframe", "onclick", "javascript:", "<img"} {
		if strings.Contains(content, forbidden) {
			t.Errorf("unsafe %q in %s", forbidden, content)
		}
	}
}

func TestExtractWithoutTitle(t *testing.T) {
	title, content, err := extract(strings.NewReader(`<article><p>Text only</p></article>`))
	if err != nil || title != "" || !strings.Contains(content, "Text only") {
		t.Fatalf("%q %q %v", title, content, err)
	}
}

func TestRejectsInternalAddresses(t *testing.T) {
	for _, address := range []string{"http://127.0.0.1/", "http://[::1]/", "http://169.254.169.254/"} {
		if _, _, err := Fetch(t.Context(), address); err == nil {
			t.Errorf("accepted internal URL %s", address)
		}
	}
}

type redirectTransport struct{ next http.RoundTripper }

func (t redirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Hostname() == "public.example" {
		return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": []string{"http://127.0.0.1:12345/private"}}, Body: io.NopCloser(strings.NewReader("")), Request: req}, nil
	}
	return t.next.RoundTrip(req)
}
func TestRedirectToInternalAddressIsBlocked(t *testing.T) {
	transport := &http.Transport{DialContext: dialPublic, Proxy: nil}
	client := &http.Client{Transport: redirectTransport{next: transport}, CheckRedirect: checkRedirect, Timeout: time.Second * 3}
	_, _, err := fetchWithClient(t.Context(), "https://public.example/article", client)
	if err == nil || !strings.Contains(err.Error(), "non-public address") {
		t.Fatalf("redirect was not blocked by address validation: %v", err)
	}
}
