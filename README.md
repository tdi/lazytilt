# lazytilt

A terminal UI for [Tilt.dev](https://tilt.dev), inspired by [lazygit](https://github.com/jesseduffield/lazygit).

Manage your Tilt local development environment without leaving the terminal.

<p align="center">
  <img src="screenshot.png" alt="lazytilt screenshot" width="800">
</p>

## Features

- **Resource overview** with real-time status updates (ok/pending/error)
- **Build history** for the selected resource
- **Live logs** with scrolling (j/k, pgup/pgdn)
- **Resource detail view** with pod info, endpoints, and build history
- **Fuzzy search** (`/`) to quickly find resources
- **Actions**: trigger builds (`b`), restart resources (`r`), reload Tiltfile (`R`)
- **Accordion layout** - focused panel expands, others collapse
- **Vim-style keybindings** throughout

## Install

### Homebrew

```bash
brew tap darekd/lazytilt https://codeberg.org/darekd/homebrew-lazytilt.git
brew install lazytilt
```

### Go

```bash
go install codeberg.org/darekd/lazytilt@latest
```

### From source

```bash
git clone https://codeberg.org/darekd/lazytilt.git
cd lazytilt
make build
```

## Usage

Start Tilt first, then run lazytilt:

```bash
tilt up        # in your project directory
lazytilt       # in another terminal
```

lazytilt connects to the Tilt API at `localhost:10350` by default.

```bash
lazytilt --host localhost:10350    # custom host
lazytilt --version                 # show version
```

## Keybindings

### Navigation

| Key | Action |
|-----|--------|
| `Tab` / `Shift+Tab` | Cycle side panels |
| `Right` / `l` | Focus logs panel |
| `Left` / `h` / `Esc` | Return to side panel |
| `1`-`3` | Jump to panel by number |
| `0` | Focus logs panel |
| `j` / `k` | Move selection / scroll |
| `g` / `G` | First / last item |
| `PgUp` / `PgDn` | Page scroll (in logs) |

### Actions

| Key | Action |
|-----|--------|
| `b` | Trigger build |
| `r` | Restart resource |
| `R` | Reload Tiltfile |
| `e` | Enable/disable resource |
| `Enter` | Toggle resource detail view |
| `/` | Fuzzy search resources |
| `?` | Help |
| `q` / `Ctrl+C` | Quit |

## Requirements

- Go 1.22+
- A running [Tilt](https://tilt.dev) instance

## License

MIT License - see [LICENSE](LICENSE) for details.

## Author

Dariusz Dwornikowski ([@darekd](https://codeberg.org/darekd))
