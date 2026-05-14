# ✓ gotodo

A fast, minimal TUI todo app built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss).

## Features

- Add, complete, and delete todos
- Three priority levels (low / med / high)
- Deleted list view with permanent removal
- Sorting by created time, priority, or done state (with reverse)
- Persistent storage in `~/.config/gotodo/todos.json`
- Deleted items persisted in `~/.config/gotodo/deleted_todos.json`
- Responsive Lip Gloss UI optimized for medium/small terminal windows

## Keybindings

| Key | Action |
|-----|--------|
| `↑` / `k` | Move up |
| `↓` / `j` | Move down |
| `space` / `enter` | Toggle done |
| `a` | Add todo |
| `d` | Delete todo |
| `p` / `P` | Cycle priority forward/backward |
| `s` then `c/C/p/P/d/D` | Sort combos (normal/reverse) |
| `t` | Open deleted list |
| `h` / `?` | Toggle help popup |
| `q` / `ctrl+c` | Quit |

**In add view:**

| Key | Action |
|-----|--------|
| `tab` | Cycle priority |
| `enter` | Confirm |
| `esc` | Cancel |

**In deleted view:**

| Key | Action |
|-----|--------|
| `↑` / `k` | Move up |
| `↓` / `j` | Move down |
| `x` / `d` / `backspace` | Delete permanently |
| `esc` / `t` | Back to todos |

**Sort combo popup:**

After pressing `s`:

| Combo | Action |
|------|--------|
| `s c` | Sort by created time |
| `s C` | Sort by created time (reverse) |
| `s p` | Sort by priority |
| `s P` | Sort by priority (reverse) |
| `s d` | Sort by done state |
| `s D` | Sort by done state (reverse) |

**In deleted view:**

| Key | Action |
|-----|--------|
| `r` / `u` | Restore selected todo |
| `x` / `d` / `backspace` | Delete permanently |
| `esc` / `t` | Back to todos |

## Installation

### From source

Prerequisites: [Go](https://go.dev/doc/install) 1.22 or later.

```bash
git clone https://github.com/IovAnto/gotodo.git
cd gotodo
go mod tidy
go install ./cmd/gotodo
```

### From release

Download the binary for your platform from the [Releases](../../releases) page.

## Development

```bash
go mod tidy       # download dependencies
go run ./cmd/gotodo   # run without installing
go build ./...    # build
go vet ./...      # lint
go test ./...     # test
```

## Stack

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework (Elm architecture)
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — terminal styling
- [Bubbles](https://github.com/charmbracelet/bubbles) — textinput component
- [google/uuid](https://github.com/google/uuid) — todo IDs
