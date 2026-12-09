//go:build windows

package platform

import (
	"strings"
	"testing"
)

func TestBuildMstscRdpUsesCredentialManagerAndDisplaySettings(t *testing.T) {
	profile := buildMstscRdp(MstscOptions{
		Host: "rdp.example.com", Port: 3390, User: "admin", Domain: "DOMAIN",
		Password: "must-not-appear", Width: 1600, Height: 900, SmartSizing: true,
	})
	if strings.Contains(profile, "must-not-appear") {
		t.Fatal("password must not be written into the .rdp profile")
	}
	for _, want := range []string{
		"full address:s:rdp.example.com",
		"server port:i:3390",
		"username:s:admin",
		"domain:s:DOMAIN",
		"desktopwidth:i:1600",
		"desktopheight:i:900",
		"smart sizing:i:1",
		"enablecredsspsupport:i:1",
	} {
		if !strings.Contains(profile, want) {
			t.Fatalf("profile missing %q:\n%s", want, profile)
		}
	}
}

func TestBuildMstscRdpFullscreen(t *testing.T) {
	profile := buildMstscRdp(MstscOptions{Host: "host", Fullscreen: true})
	if !strings.Contains(profile, "screen mode id:i:2") {
		t.Fatalf("fullscreen profile does not select full-screen mode:\n%s", profile)
	}
	if strings.Contains(profile, "desktopwidth") {
		t.Fatalf("fullscreen profile should not carry desktop dimensions:\n%s", profile)
	}
}

func TestMstscCredentialUser(t *testing.T) {
	if got := mstscCredentialUser("DOMAIN", "admin"); got != `DOMAIN\admin` {
		t.Fatalf("credential user = %q", got)
	}
	if got := mstscCredentialUser("", `DOMAIN\admin`); got != `DOMAIN\admin` {
		t.Fatalf("credential user = %q", got)
	}
	if got := mstscCredentialUser("", "admin@example.com"); got != "admin@example.com" {
		t.Fatalf("credential user = %q", got)
	}
}
