// net/webrtc.go
package net

// WebRTCPeer will eventually hold our Pion WebRTC PeerConnection and DataChannel
// once we negotiate the handshake through the Elixir switchboard.
type WebRTCPeer struct {
	// peerConnection *webrtc.PeerConnection
	// dataChannel    *webrtc.DataChannel
	
	RoomCode string
}

// NewWebRTCPeer creates a stubbed WebRTC peer manager.
func NewWebRTCPeer(roomCode string) *WebRTCPeer {
	return &WebRTCPeer{
		RoomCode: roomCode,
	}
}
