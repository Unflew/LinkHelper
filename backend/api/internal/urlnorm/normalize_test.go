package urlnorm

import "testing"

func TestNormalize(t *testing.T) {
	tests := []struct{ input, want string }{
		{"HTTPS://Example.COM", "https://example.com"},
		{" http://Example.com/path?utm_source=news&keep=1&utm_medium=email#content ", "https://example.com/path?keep=1"},
		{"https://example.com/?UTM_campaign=x&x=1&x=2", "https://example.com/?x=1&x=2"},
		{"https://example.com/a%2Fb?q=hello%20world", "https://example.com/a%2Fb?q=hello%20world"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := Normalize(tt.input)
			if err != nil || got != tt.want {
				t.Errorf("Normalize(%q) = %q, %v; want %q", tt.input, got, err, tt.want)
			}
		})
	}
}

func TestNormalizeInvalid(t *testing.T) {
	for _, input := range []string{"", "hello world", "example.com", "ftp://example.com", "https://", "https://example.com:bad", "https://user@example.com", "https://example.com/%zz", "https://example.com/?x=%zz"} {
		t.Run(input, func(t *testing.T) {
			if got, err := Normalize(input); err == nil {
				t.Errorf("Normalize(%q) = %q; want error", input, got)
			}
		})
	}
}
