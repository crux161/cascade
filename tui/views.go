// tui/views.go
package tui

import (
	"fmt"
	"strings"
	"time"

	"cascade/engine"

	"github.com/charmbracelet/lipgloss"
)

var blockColors = map[engine.Block]lipgloss.Style{
	engine.BlockI: lipgloss.NewStyle().Foreground(lipgloss.Color("#00FFFF")),
	engine.BlockJ: lipgloss.NewStyle().Foreground(lipgloss.Color("#0000FF")),
	engine.BlockL: lipgloss.NewStyle().Foreground(lipgloss.Color("#FFA500")),
	engine.BlockO: lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFF00")),
	engine.BlockS: lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF00")),
	engine.BlockT: lipgloss.NewStyle().Foreground(lipgloss.Color("#800080")),
	engine.BlockZ: lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000")),
}

var emptyStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#333333"))

func (m CascadeModel) View() string {
	if m.state == StateSetup {
		return lipgloss.Place(
			80, 26,
			lipgloss.Center, lipgloss.Center,
			m.form.View(),
		)
	}


	boardColor := lipgloss.Color("63") // Default Blue
	if m.localState.IsGameOver {
		boardColor = lipgloss.Color("#FF0000") // Red on Game Over
	}
	
	boardStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(boardColor).
		MarginLeft(int(m.xPos))

	boardRender := renderGrid(m.localState)

	elapsedStr := "00:00"
	if m.state == StatePlaying {
		d := m.elapsed.Round(time.Second)
		mins := int(d.Minutes())
		secs := int(d.Seconds()) % 60
		elapsedStr = fmt.Sprintf("%02d:%02d", mins, secs)
	}

	sidePanel := lipgloss.NewStyle().PaddingLeft(4).Render(
		fmt.Sprintf(
			"NEXT PIECE\n\n%s\n\nLINES: %d\nSCORE: %d\nTIME : %s",
			renderNextPiece(m.localState.NextPiece),
			m.localState.Lines,
			m.localState.Score,
			elapsedStr,
		),
	)
	
	gameArea := lipgloss.JoinHorizontal(lipgloss.Top, boardRender, sidePanel)

	// 2. Display the Game Over prompt in the status text
	var statusStr string
	if m.localState.IsGameOver {
		statusStr = fmt.Sprintf("QDC: %s | connected (127.0.0.1)\n❌ GAME OVER - Press 'r' to Restart", m.roomCode)
	} else {
		statusStr = fmt.Sprintf("QDC: %s | connected (127.0.0.1)\n%s", m.roomCode, m.networkLog)
	}

	statusBlock := lipgloss.NewStyle().Align(lipgloss.Center).MarginTop(1).Render(statusStr)

	finalView := lipgloss.JoinVertical(lipgloss.Center, gameArea, statusBlock)

	return lipgloss.Place(
		80, 26,
		lipgloss.Center, lipgloss.Center,
		boardStyle.Render(finalView),
	)
}

func renderNextPiece(t engine.Block) string {
	matrix := engine.BaseShapes[t]
	style := blockColors[t]
	var sb strings.Builder
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if matrix[y][x] {
				sb.WriteString(style.Render("██"))
			} else {
				sb.WriteString("  ") 
			}
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func renderGrid(state engine.GameState) string {
	var sb strings.Builder
	
	activeCells := make(map[engine.Point]engine.Block)
	if !state.IsGameOver {
		matrix := state.Current.GetMatrix()
		for y := 0; y < 4; y++ {
			for x := 0; x < 4; x++ {
				if matrix[y][x] {
					activeCells[engine.Point{X: state.Current.Pos.X + x, Y: state.Current.Pos.Y + y}] = state.Current.Type
				}
			}
		}
	}

	for y := 0; y < engine.BoardHeight; y++ {
		for x := 0; x < engine.BoardWidth; x++ {
			if t, ok := activeCells[engine.Point{X: x, Y: y}]; ok {
				sb.WriteString(blockColors[t].Render("██"))
			} else if state.Grid[y][x] != engine.Empty {
				sb.WriteString(blockColors[state.Grid[y][x]].Render("██"))
			} else {
				sb.WriteString(emptyStyle.Render(" ."))
			}
		}
		if y < engine.BoardHeight-1 {
			sb.WriteString("\n")
		}
	}
	
	return sb.String()
}
