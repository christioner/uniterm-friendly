package session

import (
	"os"
	"strings"
	"testing"
)

func TestProxyEnvEntries_Nil(t *testing.T) {
	if got := proxyEnvEntries(nil); got != nil {
		t.Fatalf("proxyEnvEntries(nil) = %v, want nil", got)
	}
}

func TestProxyEnvEntries_Socks5(t *testing.T) {
	got := proxyEnvEntries(&SocksProxy{Kind: "socks5", Host: "127.0.0.1", Port: 7890})
	want := map[string]string{
		"HTTP_PROXY":  "socks5://127.0.0.1:7890",
		"HTTPS_PROXY": "socks5://127.0.0.1:7890",
		"ALL_PROXY":   "socks5://127.0.0.1:7890",
		"NO_PROXY":    noProxyValue,
	}
	seen := map[string]string{}
	for _, kv := range got {
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) != 2 {
			t.Fatalf("malformed entry %q", kv)
		}
		seen[parts[0]] = parts[1]
	}
	for k, wantV := range want {
		if seen[k] != wantV {
			t.Errorf("%s = %q, want %q", k, seen[k], wantV)
		}
	}
	// Lowercase mirrors must exist too (some tools only read those).
	for _, k := range []string{"http_proxy", "https_proxy", "all_proxy", "no_proxy"} {
		if _, ok := seen[k]; !ok {
			t.Errorf("missing lowercase mirror %s", k)
		}
	}
}

func TestProxyEnvEntries_HTTPAndAuth(t *testing.T) {
	got := proxyEnvEntries(&SocksProxy{Kind: "http", Host: "proxy.local", Port: 8080, User: "u ser", Pass: "p@ss"})
	var httpVal string
	for _, kv := range got {
		if strings.HasPrefix(kv, "HTTP_PROXY=") {
			httpVal = strings.TrimPrefix(kv, "HTTP_PROXY=")
		}
	}
	want := "http://u%20ser:p%40ss@proxy.local:8080"
	if httpVal != want {
		t.Errorf("HTTP_PROXY = %q, want %q (user/pass must be URL-escaped)", httpVal, want)
	}
}

func TestWSLENVForward(t *testing.T) {
	if got := wslenvForward(""); got != "HTTP_PROXY/u:HTTPS_PROXY/u:ALL_PROXY/u:NO_PROXY/u" {
		t.Errorf("empty existing: got %q", got)
	}
	if got := wslenvForward("OTHERVAR"); !strings.HasPrefix(got, "OTHERVAR:") || !strings.Contains(got, "HTTP_PROXY/u") {
		t.Errorf("existing content must be preserved: got %q", got)
	}
	if got := wslenvForward("HTTP_PROXY"); got != "HTTP_PROXY" {
		t.Errorf("already listed must not duplicate: got %q", got)
	}
	if got := wslenvForward("HTTP_PROXY/w"); got != "HTTP_PROXY/w" {
		t.Errorf("already listed with flag must not duplicate: got %q", got)
	}
}

func TestProxyEnvEntries_InjectedIntoProcessEnv(t *testing.T) {
	// Sanity: the entries are shaped so append(os.Environ(), ...) overrides —
	// Go's exec uses last-wins for duplicate env keys.
	t.Setenv("HTTP_PROXY", "http://old:1")
	entries := proxyEnvEntries(&SocksProxy{Kind: "http", Host: "h", Port: 1})
	env := append(os.Environ(), entries...)
	var last string
	for _, kv := range env {
		if strings.HasPrefix(kv, "HTTP_PROXY=") {
			last = kv
		}
	}
	if last != "HTTP_PROXY=http://h:1" {
		t.Errorf("last HTTP_PROXY = %q, want injected value to win", last)
	}
}
