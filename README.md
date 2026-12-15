# dmap

A dead-simple terminal UI for Docker containers. One screen, a few keys, nothing else.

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

## Why

[lazydocker](https://github.com/jesseduffield/lazydocker) is great but does a lot. dmap shows your containers and how they are wired together (networks, ports), and aims to be learnable in ten seconds.

## License

MIT
