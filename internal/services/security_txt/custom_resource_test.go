package security_txt

import "testing"

func TestIsSecurityTXTResponseEmpty(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		body []byte
		want bool
	}{
		"zero-byte body":        {body: nil, want: true},
		"empty string body":     {body: []byte(`""`), want: true},
		"empty result":          {body: []byte(`{"result":"","success":true,"errors":[],"messages":[]}`), want: true},
		"configured result":     {body: []byte(`{"result":{"enabled":true},"success":true,"errors":[],"messages":[]}`), want: false},
		"non-empty string body": {body: []byte(`"configured"`), want: false},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := isSecurityTXTResponseEmpty(test.body); got != test.want {
				t.Fatalf("isSecurityTXTResponseEmpty(%q) = %t, want %t", test.body, got, test.want)
			}
		})
	}
}
