//go:build !windows

package session

import "fmt"

// ActiveXRDPSession is a stub for non-Windows platforms.
// It satisfies the Session interface but Connect always returns an error.
type ActiveXRDPSession struct {
	baseSession
}

func NewActiveXRDPSession(id string) *ActiveXRDPSession {
	return &ActiveXRDPSession{
		baseSession: baseSession{
			id:          id,
			sessionType: "rdp",
			status:      StatusDisconnected,
		},
	}
}

func (s *ActiveXRDPSession) Connect(_ ConnectionConfig) error {
	return fmt.Errorf("RDP is only supported on Windows")
}

func (s *ActiveXRDPSession) Disconnect() error { return nil }

func (s *ActiveXRDPSession) IsConnected() bool { return false }

func (s *ActiveXRDPSession) Resize(_, _ int) error { return nil }

func (s *ActiveXRDPSession) Write(_ []byte) error { return nil }

// Stub methods called from app.go

func (s *ActiveXRDPSession) ClientAreaScreenRect() (x, y, w, h int) { return }

func (s *ActiveXRDPSession) SetParentHwnd(_ uintptr) {}

func (s *ActiveXRDPSession) SetPosition(_, _, _, _ int) {}

func (s *ActiveXRDPSession) Show() {}

func (s *ActiveXRDPSession) Hide() {}

func (s *ActiveXRDPSession) SetFullScreen(_ bool) {}

func (s *ActiveXRDPSession) SetOnFullScreenExit(_ func()) {}

func (s *ActiveXRDPSession) Invalidate() {}

func (s *ActiveXRDPSession) Snapshot() (string, error) {
	return "", fmt.Errorf("RDP is only supported on Windows")
}
