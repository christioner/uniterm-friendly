package platform

type RustDeskOptions struct {
	RemoteID         string
	RendezvousServer string
	RelayServer      string
	APIServer        string
	Key              string
	UseLocalConfig   bool
}

type RustDeskLocalConfig struct {
	Installed        bool   `json:"installed"`
	ConfigPath       string `json:"configPath"`
	RendezvousServer string `json:"rendezvousServer"`
	RelayServer      string `json:"relayServer"`
	APIServer        string `json:"apiServer"`
	Key              string `json:"key"`
}
