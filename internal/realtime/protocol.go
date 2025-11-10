package realtime

import "encoding/json"

type RtcOffer struct {
	ChatID   string `json:"chatId"`
	ToUserID string `json:"toUserId"`
	SDP      string `json:"sdp"`
}
type RtcAnswer struct {
	ChatID string `json:"chatId"`
	SDP    string `json:"sdp"`
}
type RtcIce struct {
	ChatID        string  `json:"chatId"`
	Cand          string  `json:"candidate"`
	SdpMid        *string `json:"sdpMid,omitempty"`
	SdpMLineIndex *int    `json:"sdpMLineIndex,omitempty"`
}

type WSInbound struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}
type WSOutbound struct {
	Type string      `json:"type"`
	Data interface{} `json:"data,omitempty"`
}
