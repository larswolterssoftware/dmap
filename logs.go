package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

const maxLogLines = 5000

// logView streams `docker logs -f` into a scrollable viewport.
type logView struct {
	gen    int // ignores lines from an earlier log view
	name   string
	vp     viewport.Model
	lines  []string
	follow bool // stick to the bottom as new lines arrive
	ended  bool
	ch     chan string
	cancel context.CancelFunc
}

type (
	logLinesMsg struct {
		gen   int
		lines []string
	}
	logEndMsg struct{ gen int }
)

var logGen int

func newLogView(c Container, width, height int) (*logView, tea.Cmd) {
	logGen++
	ctx, cancel := context.WithCancel(context.Background())
	lv := &logView{
		gen:    logGen,
		name:   c.Names,
		vp:     viewport.New(width, height),
		follow: true,
		ch:     make(chan string, 256),
		cancel: cancel,
	}

	pr, pw := io.Pipe()
	cmd := exec.CommandContext(ctx, "docker", "logs", "-f", "--tail", "500", c.ID)
	cmd.Stdout = pw
	cmd.Stderr = pw // containers log to both; show them together

	go func() {
		err := cmd.Run()
		if err != nil && ctx.Err() == nil {
			pw.CloseWithError(err)
			return
		}
		pw.Close()
	}()

	go func() {
		defer close(lv.ch)
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			select {
			case lv.ch <- sc.Text():
			case <-ctx.Done():
				return
			}
		}
		if err := sc.Err(); err != nil && ctx.Err() == nil {
			lv.ch <- "[dmap] " + err.Error()
		}
	}()

	return lv, lv.wait()
}

// wait blocks for the next line, then grabs whatever else is ready so a
// burst of logs becomes one redraw instead of hundreds.
func (lv *logView) wait() tea.Cmd {
	ch, gen := lv.ch, lv.gen
	return func() tea.Msg {
		line, ok := <-ch
		if !ok {
			return logEndMsg{gen}
		}
		lines := []string{line}
		for len(lines) < 1000 {
			select {
			case l, ok := <-ch:
				if !ok {
					return logLinesMsg{gen, lines}
				}
				lines = append(lines, l)
			default:
				return logLinesMsg{gen, lines}
			}
		}
		return logLinesMsg{gen, lines}
	}
}

func (lv *logView) add(lines []string) {
	lv.lines = append(lv.lines, lines...)
	if n := len(lv.lines) - maxLogLines; n > 0 {
		lv.lines = lv.lines[n:]
	}
	lv.vp.SetContent(strings.Join(lv.lines, "\n"))
	if lv.follow {
		lv.vp.GotoBottom()
	}
}

func (lv *logView) close() { lv.cancel() }

func (lv *logView) resize(width, height int) {
	lv.vp.Width, lv.vp.Height = width, height
	if lv.follow {
		lv.vp.GotoBottom()
	}
}

// update handles keys; it returns true when the user wants to go back.
func (lv *logView) update(msg tea.KeyMsg) (back bool, cmd tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "l":
		return true, nil
	case "G", "end":
		lv.follow = true
		lv.vp.GotoBottom()
		return false, nil
	case "g", "home":
		lv.follow = false
		lv.vp.GotoTop()
		return false, nil
	}
	lv.vp, cmd = lv.vp.Update(msg)
	lv.follow = lv.vp.AtBottom()
	return false, cmd
}

func (lv *logView) View() string {
	state := "following"
	switch {
	case lv.ended:
		state = "ended"
	case !lv.follow:
		state = "paused, G to follow"
	}
	header := titleStyle.Render("logs: "+lv.name) + helpStyle.Render(fmt.Sprintf("  %d lines • %s", len(lv.lines), state))
	help := helpStyle.Render("↑/↓ scroll • g top • G follow • q back")
	return header + "\n\n" + lv.vp.View() + "\n" + help
}
