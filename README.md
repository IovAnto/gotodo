# gotodo

A todo list that lives in your terminal. Written in Go with
[Bubble Tea](https://github.com/charmbracelet/bubbletea), so it follows the Elm
architecture: one immutable model, messages in, new model out.

Todos have three priority levels and can be sorted by creation time, priority or done
state, in either direction. Deleting something doesn't lose it — deleted items go to a
separate list you can restore from, until you remove them for good.

State lives in `~/.config/gotodo/todos.json`, deleted items in `deleted_todos.json`
next to it.

## Install

Go 1.26.2 or later, as declared in `go.mod`:

```bash
git clone https://github.com/IovAnto/gotodo.git
cd gotodo
go install ./cmd/gotodo
```

## Keys

| Key | Action |
|-----|--------|
| `↑` `k` / `↓` `j` | Move |
| `space` / `enter` | Toggle done |
| `a` | Add |
| `d` | Delete (goes to the deleted list) |
| `p` / `P` | Cycle priority forward / backward |
| `t` | Open the deleted list |
| `h` / `?` | Help |
| `q` / `ctrl+c` | Quit |

Sorting is a two-key combo: press `s`, then one of `c` (created), `p` (priority) or
`d` (done). The uppercase letter reverses the order — `s C`, `s P`, `s D`.

While adding: `tab` cycles priority, `enter` confirms, `esc` cancels.

In the deleted list: `r` or `u` restores, `x` removes permanently, `esc` goes back.

## Development

```bash
go run ./cmd/gotodo
go vet ./...
go test ./...
```

## Built with

[Bubble Tea](https://github.com/charmbracelet/bubbletea) ·
[Lip Gloss](https://github.com/charmbracelet/lipgloss) ·
[Bubbles](https://github.com/charmbracelet/bubbles) ·
[google/uuid](https://github.com/google/uuid)

## License

MIT
