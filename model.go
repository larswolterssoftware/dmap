package main

import (
	"fmt"
	"os/exec"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type (
	tickMsg       time.Time
	containersMsg []Container
	errMsg        error
	doneMsg       string
)

// pending is a destructive or disruptive action waiting for a y/N.
type pending struct {
	prompt string // asked on the status line
	status string // shown while the action runs
	run    func() tea.Cmd
}

type model struct {
	containers []Container
	cursor     int
	offset     int
	height     int
	showAll    bool
	confirm    *pending // awaiting y/N
	pick       []string // URLs to choose from after pressing o
	status     string
	err        error
	width      int
	winHeight  int
	logs       *logView                      // non-nil while the log screen is open
	netmap     *mapView                      // non-nil while the map screen is open
	detail     *detailView                   // non-nil while the inspect screen is open
	addrs      map[string]map[string]netAddr // container name -> network -> address
	subnets    map[string]string             // network name -> subnet
}

func newModel() model {
	return model{showAll: true, width: 100, height: 20, winHeight: 26}
}

// clamp keeps the cursor in range and visible.
func (m *model) clamp() {
	m.cursor = max(0, min(m.cursor, len(m.containers)-1))
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+m.height {
		m.offset = m.cursor - m.height + 1
	}
	m.offset = max(0, m.offset)
}

func refresh(all bool) tea.Cmd {
	return func() tea.Msg {
		cs, err := listContainers(all)
		if err != nil {
			return errMsg(err)
		}
		return containersMsg(cs)
	}
}

func tick() tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// action runs a short docker command in the background.
func action(verb string, c Container, args ...string) tea.Cmd {
	return func() tea.Msg {
		if _, err := run(args...); err != nil {
			return errMsg(err)
		}
		return doneMsg(fmt.Sprintf("%s %s", verb, c.Names))
	}
}

// interactive hands the terminal to docker (logs, shell) and returns after.
func interactive(args ...string) tea.Cmd {
	return tea.ExecProcess(exec.Command("docker", args...), func(err error) tea.Msg {
		if err != nil {
			return errMsg(err)
		}
		return doneMsg("")
	})
}

func (m model) Init() tea.Cmd { return tea.Batch(refresh(m.showAll), tick()) }

func (m model) selected() (Container, bool) {
	i := m.cursor
	if i < 0 || i >= len(m.containers) {
		return Container{}, false
	}
	return m.containers[i], true
}

func (m model) byID(id string) (Container, bool) {
	for _, c := range m.containers {
		if c.ID == id {
			return c, true
		}
	}
	return Container{}, false
}

func (m model) containerIDs() []string {
	ids := make([]string, len(m.containers))
	for i, c := range m.containers {
		ids[i] = c.ID
	}
	return ids
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.winHeight = msg.Height
		m.height = max(1, msg.Height-headerHeight-4) // table header + blank, status, help
		m.clamp()
		if m.logs != nil {
			m.logs.resize(msg.Width, m.logHeight())
		}
		if m.netmap != nil {
			m.netmap.resize(m.containers, msg.Width, m.logHeight())
		}
		if m.detail != nil {
			m.detail.resize(msg.Width, m.logHeight())
		}
		return m, nil

	case logLinesMsg:
		if m.logs == nil || msg.gen != m.logs.gen {
			return m, nil
		}
		m.logs.add(msg.lines)
		return m, m.logs.wait()

	case logEndMsg:
		if m.logs != nil && msg.gen == m.logs.gen {
			m.logs.ended = true
		}
		return m, nil

	case statsMsg:
		if m.detail != nil && m.detail.c.ID == msg.id {
			m.detail.setStats(msg.stats, msg.err)
		}
		return m, nil

	case netInfoMsg:
		m.addrs, m.subnets = msg.addrs, msg.subnets
		if m.detail != nil {
			m.detail.setNetInfo(m.addrs)
		}
		if m.netmap != nil {
			m.netmap.setNetInfo(m.subnets, m.addrs)
		}
		return m, nil

	case tickMsg:
		cmds := []tea.Cmd{refresh(m.showAll), tick()}
		// The inspect screen refreshes its usage sample on the same beat.
		if m.detail != nil && m.detail.c.State == "running" {
			cmds = append(cmds, fetchStats(m.detail.c.ID))
		}
		// Addresses and subnets are refreshed while either screen is open.
		if m.detail != nil || m.netmap != nil {
			cmds = append(cmds, fetchNetInfo(m.containerIDs()))
		}
		return m, tea.Batch(cmds...)

	case containersMsg:
		m.containers = msg
		m.err = nil
		m.clamp()
		if m.netmap != nil {
			m.netmap.set(m.containers)
		}
		if m.detail != nil {
			// Follow the container by ID; if it is gone, leave the screen.
			if c, ok := m.byID(m.detail.c.ID); ok {
				m.detail.set(c)
			} else {
				m.detail = nil
			}
		}
		return m, nil

	case errMsg:
		m.err = msg
		m.status = ""
		return m, nil

	case doneMsg:
		m.status = string(msg)
		m.err = nil
		return m, refresh(m.showAll)

	case tea.KeyMsg:
		if m.logs != nil {
			if msg.String() == "ctrl+c" {
				m.logs.close()
				return m, tea.Quit
			}
			back, cmd := m.logs.update(msg)
			if back {
				m.logs.close()
				m.logs = nil
			}
			return m, cmd
		}
		if m.netmap != nil {
			if msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
			back, cmd := m.netmap.update(msg)
			if back {
				m.netmap = nil
			}
			return m, cmd
		}
		if m.detail != nil {
			if msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
			back, cmd := m.detail.update(msg)
			if back {
				m.detail = nil
			}
			return m, cmd
		}
		if m.pick != nil {
			urls := m.pick
			m.pick = nil
			k := msg.String()
			if k == "enter" {
				return m, openURL(urls[0])
			}
			if len(k) == 1 && k[0] >= '1' && int(k[0]-'0') <= len(urls) {
				return m, openURL(urls[k[0]-'1'])
			}
			m.status = "cancelled"
			return m, nil
		}
		if m.confirm != nil {
			p := m.confirm
			m.confirm = nil
			if msg.String() == "y" {
				m.status = p.status
				return m, p.run()
			}
			m.status = "cancelled"
			return m, nil
		}

		c, ok := m.selected()
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "a":
			m.showAll = !m.showAll
			return m, refresh(m.showAll)
		case "m":
			m.netmap = newMapView(m.containers, m.width, m.logHeight())
			m.netmap.setNetInfo(m.subnets, m.addrs)
			return m, fetchNetInfo(m.containerIDs())
		case "up", "k":
			m.cursor--
		case "down", "j":
			m.cursor++
		case "pgup":
			m.cursor -= m.height
		case "pgdown":
			m.cursor += m.height
		case "home", "g":
			m.cursor = 0
		case "end", "G":
			m.cursor = len(m.containers) - 1
		}
		m.clamp()
		if !ok {
			break
		}
		running := c.State == "running"
		switch msg.String() {
		case "s":
			if running {
				m.confirm = &pending{
					prompt: fmt.Sprintf("Stop %s? (y/N)", c.Names),
					status: "stopping " + c.Names + "...",
					run:    func() tea.Cmd { return action("stopped", c, "stop", c.ID) },
				}
				return m, nil
			}
			m.confirm = &pending{
				prompt: fmt.Sprintf("Start %s? (y/N)", c.Names),
				status: "starting " + c.Names + "...",
				run:    func() tea.Cmd { return action("started", c, "start", c.ID) },
			}
			return m, nil
		case "r":
			m.status = "restarting " + c.Names + "..."
			return m, action("restarted", c, "restart", c.ID)
		case "d":
			m.confirm = &pending{
				prompt: fmt.Sprintf("Remove %s? (y/N)", c.Names),
				run:    func() tea.Cmd { return action("removed", c, "rm", "-f", c.ID) },
			}
			return m, nil
		case "o":
			urls := containerURLs(c)
			switch {
			case !running:
				m.err = fmt.Errorf("%s is not running", c.Names)
			case len(urls) == 0:
				m.err = fmt.Errorf("%s: %s", c.Names, noWebPortReason(c))
			case len(urls) == 1:
				return m, openURL(urls[0])
			default:
				m.pick = urls[:min(len(urls), 9)]
			}
			return m, nil
		case "l", "enter":
			lv, cmd := newLogView(c, m.width, m.logHeight())
			m.logs = lv
			return m, cmd
		case "i":
			m.detail = newDetailView(c, m.width, m.logHeight())
			m.detail.setNetInfo(m.addrs)
			cmds := []tea.Cmd{fetchNetInfo(m.containerIDs())}
			if running {
				cmds = append(cmds, fetchStats(c.ID))
			}
			return m, tea.Batch(cmds...)
		case "e":
			if !running {
				m.err = fmt.Errorf("%s is not running", c.Names)
				return m, nil
			}
			// Try bash, fall back to sh.
			return m, interactive("exec", "-it", c.ID, "sh", "-c", "command -v bash >/dev/null && exec bash || exec sh")
		}
	}

	return m, nil
}
