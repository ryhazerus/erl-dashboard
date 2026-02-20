# erl-dashboard

A terminal UI dashboard for monitoring [erl](https://github.com/ryhazerus/erl) rate limit counters in real time. Supports both SQLite and Redis backends.

![erl-dashboard screenshot](assets/screenshot.png)

## Features

- Live auto-refresh every 2 seconds
- Supports **SQLite** and **Redis** as data sources
- Toggle window display unit with `w` — cycles through seconds, minutes, hours, and days
- Keyboard-navigable table (arrow keys to scroll, `q` to quit)
- Read-only — never writes to your data store

## Install

```bash
go install github.com/ryhazerus/erl-dashboard@latest
```

Or build from source:

```bash
git clone https://github.com/ryhazerus/erl-dashboard.git
cd erl-dashboard
go build -o erl-dashboard .
```

## Usage

### SQLite

Point the dashboard at the same SQLite database your application writes to:

```bash
erl-dashboard --sqlite ./erl.db
```

A positional argument also works:

```bash
erl-dashboard ./erl.db
```

### Redis

Connect to a Redis instance where your application stores counters:

```bash
erl-dashboard --redis localhost:6379
```

## Keyboard Shortcuts

| Key | Action |
|---|---|
| `w` | Cycle window unit (seconds → minutes → hours → days) |
| `↑` / `↓` | Navigate rows |
| `q` / `Ctrl+C` | Quit |

## How It Works

The dashboard reads directly from the backing store that [erl](https://github.com/ryhazerus/erl) writes to:

- **SQLite** — opens the database file in read-only mode and queries the `erl_counters` table
- **Redis** — scans for `erl:*` hash keys and reads `count` and `bucket_key` fields

No dependency on the erl library itself at runtime — it reads raw data from the store.

## Requirements

- Go 1.24+
- An application using [erl](https://github.com/ryhazerus/erl) with a SQLite or Redis store

## Built With

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) — table component
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — styling
- [go-redis](https://github.com/redis/go-redis) — Redis client
- [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) — pure Go SQLite driver

## License

MIT
