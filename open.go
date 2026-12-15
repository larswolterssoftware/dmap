package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// Container ports that usually serve a web page, best first.
var webPorts = map[string]int{
	"80": 1, "443": 1, "8080": 2, "8000": 2, "3000": 2, "8025": 2, "5173": 2,
	"4000": 3, "5000": 3, "8443": 3, "8888": 3, "4200": 3, "8081": 3,
}

// Container ports that speak something other than HTTP: opening them in a
// browser shows garbage.
var nonWebPorts = map[string]string{
	"21": "ftp", "22": "ssh", "25": "smtp", "587": "smtp", "1025": "smtp",
	"1433": "mssql", "1521": "oracle", "2181": "zookeeper", "3306": "mysql",
	"5432": "postgres", "5672": "amqp", "6379": "redis", "9000": "clickhouse",
	"9042": "cassandra", "9092": "kafka", "11211": "memcached", "27017": "mongodb",
}

// containerURLs lists a URL per published TCP port, likely web pages first.
func containerURLs(c Container) []string {
	ports := parsePorts(c.Ports)
	var tcp []portMap
	for _, p := range ports {
		_, notWeb := nonWebPorts[p.target]
		if !notWeb && !strings.Contains(p.target, "/") { // "/tcp" is already stripped; "/udp" etc. remain
			tcp = append(tcp, p)
		}
	}
	rank := func(p portMap) int {
		if r, ok := webPorts[p.target]; ok {
			return r
		}
		return 9
	}
	sort.SliceStable(tcp, func(i, j int) bool { return rank(tcp[i]) < rank(tcp[j]) })

	urls := make([]string, len(tcp))
	for i, p := range tcp {
		scheme := "http"
		if p.target == "443" || p.target == "8443" {
			scheme = "https"
		}
		urls[i] = fmt.Sprintf("%s://localhost:%s", scheme, p.host)
	}
	return urls
}

// canOpenBrowser is false over SSH or on a Linux box without a desktop,
// where opening a browser would do nothing useful.
func canOpenBrowser() bool {
	if os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_TTY") != "" {
		return false
	}
	if runtime.GOOS == "linux" {
		return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
	}
	return true
}

func openURL(url string) tea.Cmd {
	return func() tea.Msg {
		if !canOpenBrowser() {
			return doneMsg(url + " (no browser here)")
		}
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("open", url)
		case "windows":
			cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
		default:
			cmd = exec.Command("xdg-open", url)
		}
		if err := cmd.Start(); err != nil {
			return errMsg(fmt.Errorf("open %s: %w", url, err))
		}
		go cmd.Wait()
		return doneMsg("opened " + url)
	}
}

// noWebPortReason explains why o found nothing, e.g. "6379 is redis".
func noWebPortReason(c Container) string {
	var why []string
	for _, p := range parsePorts(c.Ports) {
		if name, ok := nonWebPorts[p.target]; ok {
			why = append(why, p.host+" is "+name)
		}
	}
	if len(why) == 0 {
		return "no published port"
	}
	return "no web port (" + strings.Join(why, ", ") + ")"
}
