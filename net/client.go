// net/client.go
package net

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sync/atomic"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gorilla/websocket"
)

// --- Bubble Tea Messages ---
type ConnectedMsg struct{ Conn *websocket.Conn }
type ConnectionErrorMsg struct{ Err error }
type PhxReceiveMsg struct{ Msg PhxMsg }

// SendHeartbeatCmd keeps the Phoenix connection alive
func SendHeartbeatCmd(conn *websocket.Conn) tea.Cmd {
	return func() tea.Msg {
		if conn == nil {
			return nil
		}
		
		msg := PhxMsg{
			JoinRef: nil,
			Ref:     nextRef(),
			Topic:   "phoenix",
			Event:   "heartbeat",
			Payload: []byte("{}"),
		}
		
		if err := conn.WriteJSON(msg); err != nil {
			return ConnectionErrorMsg{Err: err}
		}
		return nil
	}
}

// PhxMsg strictly implements the Phoenix V2 JSON Array Protocol
type PhxMsg struct {
	JoinRef *string
	Ref     *string
	Topic   string
	Event   string
	Payload json.RawMessage
}

// UnmarshalJSON parses the incoming [join_ref, ref, topic, event, payload] array
func (m *PhxMsg) UnmarshalJSON(b []byte) error {
	var arr []json.RawMessage
	if err := json.Unmarshal(b, &arr); err != nil { return err }
	if len(arr) != 5 { return fmt.Errorf("invalid phx msg length") }

	json.Unmarshal(arr[0], &m.JoinRef)
	json.Unmarshal(arr[1], &m.Ref)
	json.Unmarshal(arr[2], &m.Topic)
	json.Unmarshal(arr[3], &m.Event)
	m.Payload = arr[4]
	return nil
}

// MarshalJSON converts our struct back into the Phoenix array
func (m PhxMsg) MarshalJSON() ([]byte, error) {
	return json.Marshal([]interface{}{m.JoinRef, m.Ref, m.Topic, m.Event, m.Payload})
}

var msgRef uint64

func nextRef() *string {
	r := fmt.Sprintf("%d", atomic.AddUint64(&msgRef, 1))
	return &r
}

// ConnectCmd dials the Elixir server
func ConnectCmd(host, token string) tea.Cmd {
	return func() tea.Msg {
		u := url.URL{Scheme: "ws", Host: host, Path: "/ws/cascade/websocket"}
		q := u.Query()
		q.Set("vsn", "2.0.0")
		q.Set("token", token) // Your Elixir backend will likely use this to parse the JWT
		u.RawQuery = q.Encode()

		conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
		if err != nil {
			return ConnectionErrorMsg{Err: err}
		}
		return ConnectedMsg{Conn: conn}
	}
}

// ListenCmd is a recursive command that blocks until a message arrives
func ListenCmd(conn *websocket.Conn) tea.Cmd {
	return func() tea.Msg {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			return ConnectionErrorMsg{Err: err}
		}
		var msg PhxMsg
		if err := json.Unmarshal(raw, &msg); err != nil {
			return ConnectionErrorMsg{Err: fmt.Errorf("parse error: %v", err)}
		}
		return PhxReceiveMsg{Msg: msg}
	}
}

// JoinChannelCmd sends the topic subscription request
func JoinChannelCmd(conn *websocket.Conn, topic string) tea.Cmd {
	return func() tea.Msg {
		joinRef := nextRef()
		msg := PhxMsg{
			JoinRef: joinRef,
			Ref:     joinRef,
			Topic:   topic,
			Event:   "phx_join",
			Payload: []byte("{}"),
		}
		if err := conn.WriteJSON(msg); err != nil {
			return ConnectionErrorMsg{Err: err}
		}
		return nil
	}
}
