# 📋 GoTask — CLI Task Manager

A personal task manager built in Go. No frameworks, no external dependencies —
pure standard library. Built to learn Go concepts one commit at a time.

```
   ██████╗  ██████╗ ████████╗ █████╗ ███████╗██╗  ██╗
  ██╔════╝ ██╔═══██╗╚══██╔══╝██╔══██╗██╔════╝██║ ██╔╝
  ██║  ███╗██║   ██║   ██║   ███████║███████╗█████╔╝
  ██║   ██║██║   ██║   ██║   ██╔══██║╚════██║██╔═██╗
  ╚██████╔╝╚██████╔╝   ██║   ██║  ██║███████║██║  ██╗
   ╚═════╝  ╚═════╝    ╚═╝   ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝
```

---

## Features

- ✅ Add, view, edit, delete tasks
- 🔥 Priority levels (Low / Medium / High)
- 🏷️ Tags for filtering tasks
- 📅 Due dates with overdue detection
- 📊 Task statistics
- 💾 Data stored as JSON in `~/.gotask/tasks.json`
- 🎨 Colour-coded terminal output

---

## Installation

```bash
git clone https://github.com/yourusername/gotask.git
cd gotask
go build -o gotask .

# Optional: move to your PATH so you can run it from anywhere
mv gotask /usr/local/bin/gotask
```

Requires **Go 1.22+**

---

## Usage

```bash
# Add tasks
gotask add "Learn Go interfaces" -p 3 -t golang,learning
gotask add "Build REST API" -p 2 -d "Use net/http package" --due 2026-05-20

# List tasks
gotask list
gotask list --status pending
gotask list --priority 3

# Update status
gotask start 1          # mark as in-progress
gotask done  1          # mark as done

# View / edit / delete
gotask view   2
gotask edit   2 --title "New title" -p 1 -t newtag
gotask delete 2

# Filter by tag
gotask tag golang

# Statistics
gotask stats
```

### Flags for `add` and `edit`

| Flag | Short | Description |
|------|-------|-------------|
| `--desc` | `-d` | Task description |
| `--priority` | `-p` | 1 = Low, 2 = Medium, 3 = High |
| `--tags` | `-t` | Comma-separated tags |
| `--due` | | Due date in YYYY-MM-DD format |
| `--title` | | New title (edit only) |

---

## Project Structure

```
gotask/
├── main.go                     Entry point
├── cmd/
│   └── commands.go             CLI command handlers
├── internal/
│   ├── models/
│   │   └── task.go             Task data structure
│   ├── storage/
│   │   └── store.go            JSON file persistence
│   └── ui/
│       └── display.go          Terminal output & colours
└── go.mod
```

---

## Go Concepts Used

| Concept | Where |
|---------|-------|
| Structs & methods | `models/task.go` |
| Interfaces (implicit) | `storage/store.go` |
| Error handling | Throughout |
| JSON encoding/decoding | `storage/store.go` |
| File I/O (`os` package) | `storage/store.go` |
| Slices & range loops | `storage/store.go`, `cmd/commands.go` |
| Variadic args / `os.Args` | `cmd/commands.go` |
| Constants & iota-style enums | `models/task.go` |
| Pointer types (`*time.Time`) | `models/task.go` |
| Package organisation | All files |

---

## Roadmap (daily commit ideas)

- [ ] `gotask search <keyword>` — search task titles
- [ ] `gotask export csv` — export tasks to CSV
- [ ] `gotask sort --by priority|due|created` — sorted list
- [ ] `gotask clear done` — remove all completed tasks
- [ ] Recurring tasks
- [ ] Unit tests for storage and commands
- [ ] Config file (`~/.gotask/config.json`) for default priority
- [ ] `gotask today` — tasks due today
- [ ] Interactive mode with arrow-key navigation

---

## Daily commit ideas (to keep the repo active)

Each of these is a small, self-contained improvement:

1. Add `gotask search` command
2. Add `gotask today` to show tasks due today
3. Colour code overdue tasks in red in the list
4. Add `gotask clear done` to purge completed tasks
5. Add CSV export
6. Write unit tests for `storage/store.go`
7. Add sorting (by priority, by due date)
8. Add a `--no-color` flag for plain output
9. Move help text into a structured map
10. Add task count to the banner

---

## Data format

Tasks are stored in `~/.gotask/tasks.json`:

```json
{
  "next_id": 3,
  "tasks": [
    {
      "id": 1,
      "title": "Learn Go interfaces",
      "description": "",
      "priority": 3,
      "status": "in-progress",
      "tags": ["golang", "learning"],
      "created_at": "2026-05-02T10:00:00Z",
      "updated_at": "2026-05-02T10:05:00Z",
      "due_date": null
    }
  ]
}
```

---

*Built in Go — learning in public, one commit at a time.*
