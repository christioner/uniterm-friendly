package session

import (
	"net"
	"net/url"
	"strconv"
)

// Proxy is a reusable outbound proxy (SOCKS5/HTTP) stored in proxies.json,
// mirroring Identity in the credential vault. Pass is decrypted in memory and
// encrypted at rest. Enabled is a tri-state: nil (missing in old JSON) counts
// as enabled so existing stores keep working after upgrade.
type Proxy struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Kind    string `json:"kind"` // "socks5" | "http"
	Host    string `json:"host"`
	Port    int    `json:"port"`
	User    string `json:"user,omitempty"`
	Pass    string `json:"pass,omitempty"`
	Enabled *bool  `json:"enabled,omitempty"`
}

// IsActive reports whether the proxy should be honored on connect. A disabled
// proxy is skipped silently: connections referencing it dial directly.
func (p *Proxy) IsActive() bool { return p.Enabled == nil || *p.Enabled }

// ProxyStoreData is the top-level shape of proxies.json.
type ProxyStoreData struct {
	Proxies []Proxy `json:"proxies"`
}

// ProxyResolver resolves a Proxy ID into the runtime SocksProxy dial struct
// (Kind/Host/Port/User/Pass), consumed directly by dialFirstHop.
type ProxyResolver func(id string) (SocksProxy, bool)

// ProxyIDSystem is the sentinel proxy reference selecting the OS system proxy
// (registry/system config, PAC scripts, HTTP(S)_PROXY env fallback), resolved
// at connect/request time against the actual target and never persisted as a
// concrete proxy. Saved proxy IDs are generated as "px-..." so it never
// collides. An empty reference stays "dial direct".
const ProxyIDSystem = "system"

// noProxyValue lists hosts that must bypass the injected proxy env: loopback
// and RFC1918 ranges. CIDR support varies by tool, so these are best-effort
// hints, not guarantees.
const noProxyValue = "localhost,127.0.0.1,::1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16"

// proxyEnvEntries builds the standard proxy environment variables that make a
// shell's child processes (curl, git, pip, go, npm, …) route public traffic
// through p: HTTP(S)_PROXY and ALL_PROXY in upper and lower case, plus
// NO_PROXY. The URL scheme carries the proxy kind — socks5:// for SOCKS,
// http:// for HTTP CONNECT — so tools that understand each scheme pick it up.
// A nil p returns nil: "no proxy configured" injects nothing.
func proxyEnvEntries(p *SocksProxy) []string {
	if p == nil {
		return nil
	}
	scheme := p.Kind
	if scheme == "" {
		scheme = "socks5"
	}
	u := url.URL{Scheme: scheme, Host: net.JoinHostPort(p.Host, strconv.Itoa(p.Port))}
	if p.User != "" {
		u.User = url.UserPassword(p.User, p.Pass)
	}
	proxyURL := u.String()
	return []string{
		"HTTP_PROXY=" + proxyURL,
		"HTTPS_PROXY=" + proxyURL,
		"http_proxy=" + proxyURL,
		"https_proxy=" + proxyURL,
		"ALL_PROXY=" + proxyURL,
		"all_proxy=" + proxyURL,
		"NO_PROXY=" + noProxyValue,
		"no_proxy=" + noProxyValue,
	}
}

// wslenvForward appends the WSLENV forwarding entry that carries the injected
// proxy variables from the Windows environment into a WSL distribution (flag
// /u = Win→WSL only). Existing WSLENV content is preserved; vars already
// listed there are not duplicated.
func wslenvForward(existing string) string {
	const add = "HTTP_PROXY/u:HTTPS_PROXY/u:ALL_PROXY/u:NO_PROXY/u"
	if existing == "" {
		return add
	}
	if containsWSLENV(existing, "HTTP_PROXY") {
		return existing
	}
	return existing + ":" + add
}

func containsWSLENV(wslenv, name string) bool {
	for _, part := range splitWSLENV(wslenv) {
		if part == name || (len(part) > len(name) && part[:len(name)] == name && part[len(name)] == '/') {
			return true
		}
	}
	return false
}

func splitWSLENV(wslenv string) []string {
	var parts []string
	start := 0
	for i := 0; i <= len(wslenv); i++ {
		if i == len(wslenv) || wslenv[i] == ':' {
			if i > start {
				parts = append(parts, wslenv[start:i])
			}
			start = i + 1
		}
	}
	return parts
}
