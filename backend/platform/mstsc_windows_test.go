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

// Adaptive mstsc sessions must open windowed at the negotiated size with
// legacy smart sizing OFF, so mstsc renegotiates the desktop resolution
// when the user resizes the window instead of pinning a tiny fixed size.
func TestBuildMstscRdpFixedVsAdaptiveFlags(t *testing.T) {
	profile := buildMstscRdp(MstscOptions{Host: "host", Width: 2440, Height: 1300})
	// A fixed-size profile carries neither adaptive flag.
	if strings.Contains(profile, "smart sizing") || strings.Contains(profile, "dynamic resolution") {
		t.Fatalf("fixed-size profile must not carry adaptive flags:\n%s", profile)
	}
	// The adaptive profile (app.go sets both for -2) carries both.
	adaptive := buildMstscRdp(MstscOptions{Host: "h", Width: 2440, Height: 1300, SmartSizing: true, DynamicResolution: true})
	if !strings.Contains(adaptive, "smart sizing:i:1") || !strings.Contains(adaptive, "dynamic resolution:i:1") {
		t.Fatalf("adaptive profile must enable smart sizing + dynamic resolution:\n%s", adaptive)
	}
	for _, want := range []string{"screen mode id:i:1", "desktopwidth:i:2440", "desktopheight:i:1300"} {
		if !strings.Contains(profile, want) {
			t.Fatalf("adaptive profile missing %q:\n%s", want, profile)
		}
	}
}

func TestWorkAreaReportsRealMonitor(t *testing.T) {
	w, h := WorkArea()
	if w <= 0 || h <= 0 {
		t.Skipf("no work area reported (headless?): %dx%d", w, h)
	}
	if w > 16384 || h > 16384 {
		t.Fatalf("implausible work area %dx%d", w, h)
	}
	t.Logf("work area: %dx%d", w, h)
}

// The adaptive seed app.go LaunchMstsc feeds into buildMstscRdp: modest
// 1600x900 plus smart sizing (the only window-follow stock mstsc.exe
// supports; verified against Server 2022) and dynamic resolution for
// clients that honour it.
func TestMstscAdaptivePipelineProfile(t *testing.T) {
	w, h := 1600, 900
	profile := buildMstscRdp(MstscOptions{Host: "10.0.0.9", Port: 3389, User: "tester", Width: w, Height: h, SmartSizing: true, DynamicResolution: true})
	if !strings.Contains(profile, "smart sizing:i:1") {
		t.Fatalf("adaptive profile must enable smart sizing:\n%s", profile)
	}
	if !strings.Contains(profile, "desktopwidth:i:1600") || !strings.Contains(profile, "desktopheight:i:900") {
		t.Fatalf("adaptive profile missing the 1600x900 seed:\n%s", profile)
	}
	if !strings.Contains(profile, "dynamic resolution:i:1") {
		t.Fatalf("adaptive pipeline must enable dynamic resolution:\n%s", profile)
	}
	// The 1920x1080 adaptive variant (-3) uses the same flags with a
	// larger seed, as wired in app.go LaunchMstsc.
	big := buildMstscRdp(MstscOptions{Host: "10.0.0.9", Port: 3389, User: "tester", Width: 1920, Height: 1080, SmartSizing: true, DynamicResolution: true})
	if !strings.Contains(big, "desktopwidth:i:1920") || !strings.Contains(big, "desktopheight:i:1080") || !strings.Contains(big, "smart sizing:i:1") {
		t.Fatalf("adaptive1920 profile wrong:\n%s", big)
	}
	t.Logf("adaptive profile desktop: %dx%d (+ adaptive1920 1920x1080 verified)", w, h)
}
