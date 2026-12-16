package platform

// MstscOptions describes the RDP target handed to the external mstsc
// launcher (see LaunchMstsc).
type MstscOptions struct {
	Host   string
	Port   int
	User   string
	Domain string
	// Password is written to Windows Credential Manager under TERMSRV/<host>
	// before launch so CredSSP/NLA can auto-logon.
	Password string
	// Width/Height describe the requested desktop size. Fullscreen overrides it.
	Width      int
	Height     int
	Fullscreen bool
	// SmartSizing lets the remote desktop scale inside a resizable window.
	SmartSizing bool
	// DynamicResolution writes "dynamic resolution:i:1" so the session
	// resolution renegotiates live when the mstsc window is resized (RDP 8.1+).
	DynamicResolution bool
	// Admin connects to the server console session (mstsc /admin).
	Admin bool
}
