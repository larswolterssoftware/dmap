# dmap

A dead-simple terminal UI for Docker containers. One screen, a few keys, nothing else.

## Features

- Live container list with state, image, project and published ports
- Start, stop, restart and remove containers (destructive actions ask first)
- Follow logs with scroll and jump-to-bottom
- Inspect view: every field, all ports, labels, each network's IP and gateway, plus live CPU, memory, network and block I/O
- Network map: each network's subnet and the containers wired into it, with their IPs and published host ports
- Shell into a container
- Open a published port in your browser
- Works against any Docker context: Desktop, OrbStack, Colima, remote hosts over SSH

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/larswolterssoftware/dmap/main/install.sh | sh
```

Installs the latest prebuilt binary to `/usr/local/bin/dmap` as root, otherwise `~/.local/bin/dmap` (Linux and macOS, amd64 and arm64).

Or with Go 1.25+:

```bash
go install github.com/larswolterssoftware/dmap@latest
```

Needs the `docker` CLI in your PATH. Works with Docker Desktop, OrbStack, Colima and remote contexts.

## Update

Re-run the install command — it always fetches the latest release and overwrites the binary:

```bash
curl -fsSL https://raw.githubusercontent.com/larswolterssoftware/dmap/main/install.sh | sh
```

Installed with Go? `go install github.com/larswolterssoftware/dmap@latest` again.

`dmap --version` prints the version you are on (the TUI shows it next to the title too).

## Releasing

```bash
./release.sh v0.2.0
```

Builds `linux`/`darwin` × `amd64`/`arm64`, pushes the tag, and publishes a GitHub release with the four binaries. `install.sh` always pulls whatever is marked latest.

## Keys

| Key | Action |
| --- | --- |
| `↑`/`↓` `j`/`k` | Move |
| `s` | Start / stop (asks first) |
| `r` | Restart |
| `l` / `enter` | Logs (follows live; `↑`/`↓` scroll, `G` follow, `q` back) |
| `i` | Inspect: every field, port, network and label in full, each network's IP and gateway, plus live CPU, memory, network and block I/O |
| `e` | Shell into container |
| `o` | Open its published port in the browser (asks if there are several) |
| `d` | Remove (asks first) |
| `m` | Map: networks, their subnets, containers, IPs and host ports |
| `a` | Toggle all / running only |
| `q` | Quit |

## License

MIT
