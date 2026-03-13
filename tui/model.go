// tui/model.go
package tui

import (
	"fmt"
	"math/rand"
	"time"

	"cascade/engine"
	"cascade/net"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/harmonica"
	"github.com/charmbracelet/huh"
	"github.com/gorilla/websocket"
)

type SessionState int

const (
	StateSetup SessionState = iota
	StatePlaying
)

type FrameMsg time.Time
type GameTickMsg time.Time
type HeartbeatTickMsg time.Time

type CascadeModel struct {
	state      SessionState
	localState engine.GameState
	
	form       *huh.Form
	roomCode   string
	isHosting  bool

	spring     harmonica.Spring
	xPos       float64
	xVelocity  float64
	xTarget    float64

	startTime  time.Time
	elapsed    time.Duration
	conn       *websocket.Conn
	networkLog string
}

func NewModel() CascadeModel {
	var isHosting bool
	var roomCode string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[bool]().
				Title("Welcome to Cascade").
				Options(
					huh.NewOption("Host Match", true),
					huh.NewOption("Join Match", false),
				).
				Value(&isHosting),
			huh.NewInput().
				Title("Room Code (Leave blank for auto)").
				Prompt("? ").
				Value(&roomCode),
		),
	).WithTheme(huh.ThemeCharm())

	return CascadeModel{
		state:      StateSetup,
		localState: engine.NewGame(time.Now().UnixNano()), // Seeded for randomness!
		form:       form,
		spring:     harmonica.NewSpring(harmonica.FPS(60), 6.0, 1.0),
		xPos:       50.0,
	}
}

func (m CascadeModel) Init() tea.Cmd {
	return m.form.Init()
}

func tickFrame() tea.Cmd {
	return tea.Tick(time.Second/60, func(t time.Time) tea.Msg {
		return FrameMsg(t)
	})
}

func tickGame() tea.Cmd {
	return tea.Tick(time.Millisecond*500, func(t time.Time) tea.Msg {
		return GameTickMsg(t)
	})
}

func tickHeartbeat() tea.Cmd {
	return tea.Tick(time.Second*30, func(t time.Time) tea.Msg {
		return HeartbeatTickMsg(t)
	})
}

func (m CascadeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "left":
			if m.state == StatePlaying { m.localState.Tick(engine.InputLeft) }
		case "right":
			if m.state == StatePlaying { m.localState.Tick(engine.InputRight) }
		case "up":
			if m.state == StatePlaying { m.localState.Tick(engine.InputRotate) }
		case "down":
			if m.state == StatePlaying { m.localState.Tick(engine.InputSoftDrop) }

		case "r", "R":
			if m.state == StatePlaying && m.localState.IsGameOver {
				m.localState = engine.NewGame(time.Now().UnixNano())
				m.startTime = time.Now()
				m.elapsed = 0
			}
		}

	case FrameMsg:
		if m.state == StatePlaying {
			if !m.localState.IsGameOver {
				m.elapsed = time.Since(m.startTime)
			}

			m.xPos, m.xVelocity = m.spring.Update(m.xPos, m.xVelocity, m.xTarget)
			if m.xPos != m.xTarget || m.xVelocity != 0 {
				cmds = append(cmds, tickFrame())
			}
		}
		
	case GameTickMsg:
		if m.state == StatePlaying {
			m.localState.Tick(engine.InputTick)
			cmds = append(cmds, tickGame())
		}

	case HeartbeatTickMsg:
		if m.state == StatePlaying && m.conn != nil {
			cmds = append(cmds, net.SendHeartbeatCmd(m.conn))
			cmds = append(cmds, tickHeartbeat()) // Loop it!
		}

	// Network Events
	case net.ConnectedMsg:
		m.conn = msg.Conn
		cmds = append(cmds, net.ListenCmd(m.conn))
		cmds = append(cmds, net.JoinChannelCmd(m.conn, "lobby:cascade"))
		cmds = append(cmds, tickHeartbeat())

	case net.PhxReceiveMsg:
		if msg.Msg.Event == "presence_state" {
			m.networkLog = fmt.Sprintf("📡 connected to %s", msg.Msg.Topic)
		} else if msg.Msg.Event == "phx_error" || msg.Msg.Event == "phx_close" {
			m.networkLog = "❌ disconnected from lobby"
		}
		cmds = append(cmds, net.ListenCmd(m.conn))

	case net.ConnectionErrorMsg:
		m.networkLog = "❌ disconnected from lobby"
	}

	switch m.state {
	case StateSetup:
		form, cmd := m.form.Update(msg)
		if f, ok := form.(*huh.Form); ok {
			m.form = f
		}
		cmds = append(cmds, cmd)

		if m.form.State == huh.StateCompleted {
			m.state = StatePlaying
			m.xTarget = 0.0 
			m.startTime = time.Now() 
			m.elapsed = 0
			cmds = append(cmds, tickFrame()) 
			cmds = append(cmds, tickGame())  
			
			if m.roomCode == "" {
				m.roomCode = fmt.Sprintf("%03d-%03d-%03d", rand.Intn(1000), rand.Intn(1000), rand.Intn(1000))
			}
			
			m.networkLog = "🧍 Solo play" 
			cmds = append(cmds, net.ConnectCmd("localhost:4000", m.roomCode)) 
		}
	case StatePlaying:
		// Handled via KeyMsg above
	}

	return m, tea.Batch(cmds...)
}
