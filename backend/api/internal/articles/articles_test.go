package articles

import "testing"

func TestValidURLPort(t *testing.T) {
	for _, raw := range []string{"http://example.com:65536/path", "https://example.com:999999/"} {
		if validURL(raw) {
			t.Errorf("accepted invalid port in %q", raw)
		}
	}
	if !validURL("http://example.com:8080/a#fragment") {
		t.Fatal("rejected valid port")
	}
}
