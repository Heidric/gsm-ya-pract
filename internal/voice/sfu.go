package voice

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pion/interceptor"
	"github.com/pion/rtp"
	"github.com/pion/webrtc/v3"
)

type ICEConfig struct {
	ICEServers []webrtc.ICEServer
}

type Server struct {
	ice   ICEConfig
	rooms sync.Map
	upgr  websocket.Upgrader
}

func New(ice ICEConfig) *Server {
	return &Server{
		ice: ice,
		upgr: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

type signal struct {
	Type      string                   `json:"type"`
	Room      string                   `json:"room,omitempty"`
	PeerID    string                   `json:"peerId,omitempty"`
	SDP       string                   `json:"sdp,omitempty"`
	Candidate *webrtc.ICECandidateInit `json:"candidate,omitempty"`
}

type client struct {
	id   string
	ws   *websocket.Conn
	pc   *webrtc.PeerConnection
	room *room
}

type room struct {
	mu      sync.RWMutex
	id      string
	clients map[string]*client
	fans    map[string]*fanout
}

func (s *Server) getRoom(id string) *room {
	if v, ok := s.rooms.Load(id); ok {
		return v.(*room)
	}
	r := &room{
		id:      id,
		clients: make(map[string]*client),
		fans:    make(map[string]*fanout),
	}
	s.rooms.Store(id, r)
	return r
}

func (r *room) join(c *client) {
	r.mu.Lock()
	r.clients[c.id] = c
	r.mu.Unlock()
}

func (r *room) leave(c *client) {
	r.mu.Lock()
	delete(r.clients, c.id)
	for _, f := range r.fans {
		f.removeSub(c.id)
	}
	r.mu.Unlock()
}

func (r *room) attachPublisherTrack(pubID string, remote *webrtc.TrackRemote) {
	r.mu.Lock()
	f, ok := r.fans[pubID]
	if !ok {
		f = newFanout(remote.Codec().RTPCodecCapability)
		r.fans[pubID] = f
		go f.loop(remote)
	}
	for cid, cl := range r.clients {
		if cid == pubID {
			continue
		}
		lt, err := f.addSub(cid)
		if err != nil {
			continue
		}
		if _, err := cl.pc.AddTrack(lt); err != nil {
			log.Println("AddTrack error:", err)
		}
	}
	r.mu.Unlock()
}

func (r *room) attachNewSubscriber(c *client) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for pubID, f := range r.fans {
		if pubID == c.id {
			continue
		}
		lt, err := f.addSub(c.id)
		if err != nil {
			continue
		}
		if _, err := c.pc.AddTrack(lt); err != nil {
			log.Println("AddTrack (late) error:", err)
		}
	}
}

type fanout struct {
	mu    sync.RWMutex
	subs  map[string]*webrtc.TrackLocalStaticRTP
	codec webrtc.RTPCodecCapability
}

func newFanout(codec webrtc.RTPCodecCapability) *fanout {
	return &fanout{subs: make(map[string]*webrtc.TrackLocalStaticRTP), codec: codec}
}

func (f *fanout) addSub(id string) (*webrtc.TrackLocalStaticRTP, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t, ok := f.subs[id]; ok {
		return t, nil
	}
	lt, err := webrtc.NewTrackLocalStaticRTP(f.codec, "audio", "pub-"+id)
	if err != nil {
		return nil, err
	}
	f.subs[id] = lt
	return lt, nil
}

func (f *fanout) removeSub(id string) {
	f.mu.Lock()
	delete(f.subs, id)
	f.mu.Unlock()
}

func (f *fanout) loop(remote *webrtc.TrackRemote) {
	buf := make([]byte, 1500)
	for {
		n, _, err := remote.Read(buf)
		if err != nil {
			return
		}
		var pkt rtp.Packet
		if pkt.Unmarshal(buf[:n]) != nil {
			continue
		}
		f.mu.RLock()
		for _, lt := range f.subs {
			_ = lt.WriteRTP(&pkt)
		}
		f.mu.RUnlock()
	}
}

func newAPI() *webrtc.API {
	var m webrtc.MediaEngine
	_ = m.RegisterCodec(webrtc.RTPCodecParameters{
		RTPCodecCapability: webrtc.RTPCodecCapability{
			MimeType:  webrtc.MimeTypeOpus,
			ClockRate: 48000,
			Channels:  2,
		},
		PayloadType: 111,
	}, webrtc.RTPCodecTypeAudio)

	ir := &interceptor.Registry{}
	_ = webrtc.RegisterDefaultInterceptors(&m, ir)

	return webrtc.NewAPI(
		webrtc.WithMediaEngine(&m),
		webrtc.WithInterceptorRegistry(ir),
	)
}

func (s *Server) HandleWS(w http.ResponseWriter, r *http.Request) {
	ws, err := s.upgr.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer ws.Close()

	done := make(chan struct{})
	go func() {
		t := time.NewTicker(15 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				_ = ws.WriteControl(websocket.PingMessage, []byte("ping"), time.Now().Add(5*time.Second))
			}
		}
	}()

	api := newAPI()
	cfg := webrtc.Configuration{ICEServers: s.ice.ICEServers}

	var cur *client

	const roomHardCap = 12

	for {
		_, raw, err := ws.ReadMessage()
		if err != nil {
			break
		}
		var msg signal
		if json.Unmarshal(raw, &msg) != nil {
			continue
		}

		switch msg.Type {
		case "join":
			if msg.Room == "" || msg.PeerID == "" {
				_ = ws.WriteJSON(map[string]any{"type": "error", "detail": "room/peerId required"})
				continue
			}
			rm := s.getRoom(msg.Room)

			rm.mu.RLock()
			size := len(rm.clients)
			rm.mu.RUnlock()
			if size >= roomHardCap {
				_ = ws.WriteJSON(map[string]any{"type": "error", "detail": "room capacity reached"})
				continue
			}

			pc, err := api.NewPeerConnection(cfg)
			if err != nil {
				_ = ws.WriteJSON(map[string]any{"type": "error", "detail": "pc failed"})
				continue
			}

			pc.OnICECandidate(func(c *webrtc.ICECandidate) {
				if c == nil {
					return
				}
				cinit := c.ToJSON()
				_ = ws.WriteJSON(signal{Type: "candidate", Candidate: &cinit})
			})

			pc.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
				if state == webrtc.PeerConnectionStateFailed ||
					state == webrtc.PeerConnectionStateClosed ||
					state == webrtc.PeerConnectionStateDisconnected {
					if cur != nil && cur.room != nil {
						cur.room.leave(cur)
					}
					_ = pc.Close()
					_ = ws.Close()
				}
			})

			pc.OnTrack(func(remote *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
				if remote.Kind() != webrtc.RTPCodecTypeAudio {
					return
				}
				rm.attachPublisherTrack(msg.PeerID, remote)
			})

			cur = &client{id: msg.PeerID, ws: ws, pc: pc, room: rm}
			rm.join(cur)
			rm.attachNewSubscriber(cur)

			_ = ws.WriteJSON(signal{Type: "joined"})

		case "offer":
			if cur == nil {
				continue
			}
			if err := cur.pc.SetRemoteDescription(webrtc.SessionDescription{
				Type: webrtc.SDPTypeOffer, SDP: msg.SDP,
			}); err != nil {
				continue
			}
			answer, err := cur.pc.CreateAnswer(nil)
			if err != nil {
				continue
			}
			if err := cur.pc.SetLocalDescription(answer); err != nil {
				continue
			}
			_ = ws.WriteJSON(signal{Type: "answer", SDP: answer.SDP})

		case "candidate":
			if cur == nil || msg.Candidate == nil {
				continue
			}
			_ = cur.pc.AddICECandidate(*msg.Candidate)

		case "leave":
			if cur != nil && cur.room != nil {
				cur.room.leave(cur)
			}
			_ = ws.WriteJSON(map[string]any{"type": "bye"})
			close(done)
			return
		}
	}

	close(done)
}
