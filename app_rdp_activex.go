package main

import (
	"fmt"

	"github.com/ys-ll/uniterm/backend/session"
)

// Native ActiveX RDP embedding (ported from the v1.9.4 fork engine). The
// mstscax control is hosted as a WS_CHILD of the main window, covering the
// frontend .rdp-area rect; resizing the control renegotiates the session
// resolution natively (mstsc behaviour since Windows 8.1) - the feature the
// IronRDP WASM engine lacks. These bindings drive placement and visibility.

func (a *App) activeXRDP(sessionID string) (*session.ActiveXRDPSession, error) {
	if a.sessionManager == nil {
		return nil, fmt.Errorf("session manager not initialized")
	}
	s, ok := a.sessionManager.Get(sessionID)
	if !ok {
		return nil, fmt.Errorf("session not found: %s", sessionID)
	}
	rdp, ok := s.(*session.ActiveXRDPSession)
	if !ok {
		return nil, fmt.Errorf("session is not an ActiveX RDP session")
	}
	return rdp, nil
}

// RDPSetPosition places the native RDP child window over the tab area.
// x/y are webview viewport coordinates (equal to parent-client pixels).
func (a *App) RDPSetPosition(sessionID string, x, y, w, h int) error {
	rdp, err := a.activeXRDP(sessionID)
	if err != nil {
		return err
	}
	rdp.SetPosition(x, y, w, h)
	return nil
}

func (a *App) RDPShow(sessionID string) error {
	rdp, err := a.activeXRDP(sessionID)
	if err != nil {
		return err
	}
	rdp.Show()
	return nil
}

func (a *App) RDPHide(sessionID string) error {
	rdp, err := a.activeXRDP(sessionID)
	if err != nil {
		return err
	}
	rdp.Hide()
	return nil
}

// RDPSetFullScreen toggles the control's built-in full-screen mode (its own
// connection bar offers the restore button).
func (a *App) RDPSetFullScreen(sessionID string, full bool) error {
	rdp, err := a.activeXRDP(sessionID)
	if err != nil {
		return err
	}
	rdp.SetFullScreen(full)
	return nil
}

// RDPSnapshot captures the current frame as base64 PNG so the frontend can
// freeze the area (background image) while the native window is hidden under
// a dialog or menu.
func (a *App) RDPSnapshot(sessionID string) (string, error) {
	rdp, err := a.activeXRDP(sessionID)
	if err != nil {
		return "", err
	}
	return rdp.Snapshot()
}

func (a *App) RDPInvalidate(sessionID string) error {
	rdp, err := a.activeXRDP(sessionID)
	if err != nil {
		return err
	}
	rdp.Invalidate()
	return nil
}
