//go:build windows

package platform

import "testing"

func TestParseRustDesk2TOMLExtractsRelaySettings(t *testing.T) {
	input := []byte(`rendezvous_server = '1.2.3.4:22116'

[options]
custom-rendezvous-server = '1.2.3.4:22116'
relay-server = '1.2.3.4:22117'
api-server = 'https://api.example.com'
key = 'test-key'
`)
	values := parseRustDesk2TOML(input)
	want := map[string]string{
		"rendezvous_server":        "1.2.3.4:22116",
		"custom-rendezvous-server": "1.2.3.4:22116",
		"relay-server":             "1.2.3.4:22117",
		"api-server":               "https://api.example.com",
		"key":                      "test-key",
	}
	for key, expected := range want {
		if values[key] != expected {
			t.Fatalf("%s = %q, want %q; all=%#v", key, values[key], expected, values)
		}
	}
}
