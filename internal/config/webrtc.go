package config

type IceServer struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

type WebRTC struct {
	IceServers []IceServer `json:"iceServers"`
}
