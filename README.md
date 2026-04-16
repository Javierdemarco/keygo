# Keygo

**A lightweight, terminal-based cheat sheet viewer for keyboard shortcuts.**

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) — the elegant TUI framework for Go.

![Keygo Demo](https://via.placeholder.com/800x400/1e1e2e/89b4fa?text=Keigo+in+Action) <!-- Replace with a real screenshot later -->

## Features

- Simple two-level navigation: Apps → Shortcuts
- Clean, minimal terminal UI with colors
- Fast fuzzy search
- Easy-to-maintain `.cheat` file format (plain text DSL)
- No external dependencies beyond Go modules

## Installation

### From source

```bash
git clone https://github.com/javierdemarco/keygo.git
cd keygo
go build -o keygo ./cmd/keygo
sudo mv keygo /usr/local/bin/   # optional: make it available globally
```

Then run:

```bash
keygo
```

## Usage

1. Run keygo
2. Use ↑ / ↓ to navigate between apps
3. Press Enter to open an app's shortcuts
4. Use ↑ / ↓ again to browse shortcuts
5. Press Esc to go back to the app list
6. Press Esc or Ctrl+C to quit

## Cheat Sheet Format

Place your cheat files in the shortcuts/ directory. Each file follows this simple format:
Example: shortcuts/git.cheat

```text
Git
g;Stage current changes
c;Commit staged changes
p;Push to remote
l;Show log
```

- First non-empty line = Application name
- Every following line: shortcut;description

You can add as many .cheat files as you want.

## Project Structure

text

```text
keygo/
├── cmd/keygo/main.go
├── internal/app/
│   ├── model.go
│   ├── data.go
│   ├── update.go
│   ├── view.go
│   └── styles.go
├── shortcuts/
│   ├── git.cheat
│   └── lazygit.cheat
├── go.mod
└── README.md
```

## Roadmap

- [ ] Global fuzzy search across all shortcuts
- [ ] Search input field with live filtering
- [ ] Copy shortcut to clipboard with one key
- [ ] Configuration file support
- [ ] More built-in cheat sheets (vim, tmux, docker, etc.)
- [ ] Install via Homebrew / Go install

## Contributing

Contributions are welcome! Feel free to:

- Add new .cheat files
- Improve the UI
- Add new features

Just open a Pull Request.

## License

MIT License
