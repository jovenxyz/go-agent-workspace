# 🧰 agent-workspace (`aw`)

A small command-line tool for launching and managing isolated workspaces for AI coding agents. With a single command you can spin up a session backed by a **Docker container**, a **git worktree**, a **zellij** multi-pane layout, or any combination of these — driven by named profiles you define once and reuse.

---

## ✨ Features

- **Profiles** — Define named workspace setups in a config file and launch them with `aw <profile>`.
- **Docker environments** — Run agents inside an isolated, reproducible container. On first run, `aw` builds a lightweight image (Debian slim + git + curl + Node.js + gh) and installs Claude Code into a persistent volume.
- **Git worktrees** — Automatically create a worktree from any base ref so you can work on multiple branches in parallel without touching your main checkout.
- **Zellij sessions** — Launch a multi-pane terminal layout (Claude Code, plans watcher, git diff picker, PR status) with one command.
- **Lifecycle hooks** — Run setup commands when a worktree is created (`on-create`) or when a session ends (`on-end`).
- **Host settings sync** — In Docker mode, your `~/.claude/` settings, hooks, plugins, commands, and agents are synced into the container automatically.
- **Self-update** — Update to the latest release with `aw update`.

---

## 📦 Requirements

- **Go 1.23+** (to build from source)
- **git** — required for worktree features and for locating your repository root
- **Docker** *(optional)* — required only for `environment: docker` profiles
- **zellij** *(optional)* — required only for `launch: zellij` profiles

Primary platforms are **macOS** and **Linux** (amd64 / arm64).

---

## 🚀 Installation

### Build from source

```bash
git clone https://github.com/jovenxyz/go-agent-workspace.git
cd go-agent-workspace
go build -o aw .
```

Then move the `aw` binary somewhere on your `PATH`, for example:

```bash
mv aw ~/.local/bin/
```

Make sure that directory is on your `PATH` (add `export PATH="$HOME/.local/bin:$PATH"` to your shell profile if needed).

### Verify the installation

```bash
aw --version
```

---

## 🏁 Quick Start

Run from inside a git repository:

```bash
# Run the default profile (or list profiles if no default is set)
aw

# Run a specific profile
aw <profile-name>

# List all available profiles and where they were loaded from
aw profiles
```

If no `.agent-workspace.yml` is present, `aw` falls back to a built-in default that runs Claude Code in Docker.

---

## ⚙️ Configuration

`aw` reads a file named `.agent-workspace.yml` from the root of your git repository. A profile describes **where** the process runs (`environment`), **what** to launch (`launch`), and optionally whether to create a git **`worktree`** first.

```yaml
default: worktree-zellij

profiles:
  claude:
    environment: docker
    launch: claude

  worktree-shell:
    worktree:
      base: origin/main
    environment: host
    launch: shell

  worktree-zellij:
    worktree: {}
    environment: docker
    launch: zellij
    zellij:
      layout: default
```

| Field | Values | Description |
|-------|--------|-------------|
| `environment` | `host`, `docker` | Where the launched process runs. |
| `launch` | `shell`, `claude`, `zellij` | What to start. |
| `worktree` | object / omitted | If present, creates a git worktree first. Supports `base` and `on-create`. |
| `zellij` | object | Zellij layout options (only valid with `launch: zellij`). |
| `default` | profile name | Profile used when running `aw` with no arguments. |

📖 See **[docs/configuration.md](docs/configuration.md)** for the full reference, including lifecycle hooks, validation rules, and every valid combination of options.

---

## 🧾 Commands

| Command | Description |
|---------|-------------|
| `aw` | Run the default profile (or list profiles if no default is set). |
| `aw <profile-name>` | Run a named profile. |
| `aw profiles` | List available profiles and the config source. |
| `aw update` | Update `aw` to the latest release. |
| `aw default-dockerfile` | Print the built-in Dockerfile (useful as a starting point for a custom one). |
| `aw --version` | Print the installed version. |

---

## 🛠️ Development

```bash
# Run the test suite
go test ./...

# Lint (requires golangci-lint)
golangci-lint run
```

---

## 👤 Author

Created and maintained by **Joven** — <https://github.com/jovenxyz/go-agent-workspace>

Contributions, issues, and feature requests are welcome.
