package cmd

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/yourusername/gotask/internal/models"
	"github.com/yourusername/gotask/internal/storage"
	"github.com/yourusername/gotask/internal/ui"
)

// Run is the entry point called from main.go
// It reads os.Args and dispatches to the right command
func Run(store *storage.Store) {
	args := os.Args[1:]

	if len(args) == 0 {
		ui.PrintBanner()
		cmdList(store, args)
		return
	}

	switch args[0] {
	case "add":
		cmdAdd(store, args[1:])
	case "list", "ls":
		cmdList(store, args[1:])
	case "done":
		cmdSetStatus(store, args[1:], models.StatusDone)
	case "start":
		cmdSetStatus(store, args[1:], models.StatusInProgress)
	case "delete", "rm":
		cmdDelete(store, args[1:])
	case "view":
		cmdView(store, args[1:])
	case "edit":
		cmdEdit(store, args[1:])
	case "tag":
		cmdFilterTag(store, args[1:])
	case "stats":
		cmdStats(store)
	case "help", "--help", "-h":
		cmdHelp()
	default:
		ui.PrintError("Unknown command: " + args[0])
		fmt.Println("  Run  gotask help  to see available commands.")
	}
}

// ── add ──────────────────────────────────────────────────────
//
// Usage: gotask add "Title" [-d "description"] [-p 1|2|3] [-t tag1,tag2] [--due YYYY-MM-DD]
func cmdAdd(store *storage.Store, args []string) {
	if len(args) == 0 {
		ui.PrintError("Please provide a task title.")
		fmt.Println("  Usage: gotask add \"Task title\" [-d \"desc\"] [-p 1|2|3] [-t tag1,tag2]")
		return
	}

	task := models.Task{
		Title:    args[0],
		Priority: models.PriorityMedium,
		Status:   models.StatusPending,
	}

	// Parse optional flags
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "-d", "--desc":
			if i+1 < len(args) {
				task.Description = args[i+1]
				i++
			}
		case "-p", "--priority":
			if i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil || p < 1 || p > 3 {
					ui.PrintError("Priority must be 1 (low), 2 (medium), or 3 (high)")
					return
				}
				task.Priority = models.Priority(p)
				i++
			}
		case "-t", "--tags":
			if i+1 < len(args) {
				task.Tags = splitTags(args[i+1])
				i++
			}
		case "--due":
			if i+1 < len(args) {
				due, err := time.Parse("2006-01-02", args[i+1])
				if err != nil {
					ui.PrintError("Date format must be YYYY-MM-DD, e.g. 2026-05-15")
					return
				}
				task.DueDate = &due
				i++
			}
		}
	}

	created, err := store.Add(task)
	if err != nil {
		ui.PrintError("Failed to add task: " + err.Error())
		return
	}
	ui.PrintSuccess(fmt.Sprintf("Task #%d added: \"%s\"", created.ID, created.Title))
}

// ── list ─────────────────────────────────────────────────────
//
// Usage: gotask list [--status pending|in-progress|done] [--priority 1|2|3]
func cmdList(store *storage.Store, args []string) {
	tasks, err := store.GetAll()
	if err != nil {
		ui.PrintError("Could not load tasks: " + err.Error())
		return
	}

	// Apply optional filters
	filterStatus := ""
	filterPriority := 0

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--status", "-s":
			if i+1 < len(args) {
				filterStatus = args[i+1]
				i++
			}
		case "--priority", "-p":
			if i+1 < len(args) {
				p, _ := strconv.Atoi(args[i+1])
				filterPriority = p
				i++
			}
		}
	}

	var filtered []models.Task
	for _, t := range tasks {
		if filterStatus != "" && string(t.Status) != filterStatus {
			continue
		}
		if filterPriority != 0 && int(t.Priority) != filterPriority {
			continue
		}
		filtered = append(filtered, t)
	}

	heading := "All Tasks"
	if filterStatus != "" {
		heading = "Tasks — " + filterStatus
	}

	ui.PrintStats(tasks)
	ui.PrintTaskList(filtered, heading)
}

// ── done / start ─────────────────────────────────────────────
//
// Usage: gotask done 3    gotask start 3
func cmdSetStatus(store *storage.Store, args []string, status models.Status) {
	id, err := parseID(args)
	if err != nil {
		ui.PrintError(err.Error())
		return
	}

	task, err := store.GetByID(id)
	if err != nil {
		ui.PrintError(fmt.Sprintf("Task #%d not found.", id))
		return
	}

	task.Status = status
	if err := store.Update(task); err != nil {
		ui.PrintError("Update failed: " + err.Error())
		return
	}
	ui.PrintSuccess(fmt.Sprintf("Task #%d marked as \"%s\".", id, status))
}

// ── delete ───────────────────────────────────────────────────
//
// Usage: gotask delete 3
func cmdDelete(store *storage.Store, args []string) {
	id, err := parseID(args)
	if err != nil {
		ui.PrintError(err.Error())
		return
	}

	task, err := store.GetByID(id)
	if err != nil {
		ui.PrintError(fmt.Sprintf("Task #%d not found.", id))
		return
	}

	if err := store.Delete(id); err != nil {
		ui.PrintError("Delete failed: " + err.Error())
		return
	}
	ui.PrintSuccess(fmt.Sprintf("Task #%d \"%s\" deleted.", id, task.Title))
}

// ── view ─────────────────────────────────────────────────────
//
// Usage: gotask view 3
func cmdView(store *storage.Store, args []string) {
	id, err := parseID(args)
	if err != nil {
		ui.PrintError(err.Error())
		return
	}

	task, err := store.GetByID(id)
	if err != nil {
		ui.PrintError(fmt.Sprintf("Task #%d not found.", id))
		return
	}

	ui.PrintTask(task)
}

// ── edit ─────────────────────────────────────────────────────
//
// Usage: gotask edit 3 [-d "new desc"] [-p 3] [-t tag1,tag2] [--title "new title"]
func cmdEdit(store *storage.Store, args []string) {
	if len(args) == 0 {
		ui.PrintError("Usage: gotask edit <id> [--title \"...\"] [-d \"...\"] [-p 1|2|3] [-t tags]")
		return
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		ui.PrintError("Task ID must be a number.")
		return
	}

	task, err := store.GetByID(id)
	if err != nil {
		ui.PrintError(fmt.Sprintf("Task #%d not found.", id))
		return
	}

	// Apply edits from flags
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--title":
			if i+1 < len(args) {
				task.Title = args[i+1]
				i++
			}
		case "-d", "--desc":
			if i+1 < len(args) {
				task.Description = args[i+1]
				i++
			}
		case "-p", "--priority":
			if i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil || p < 1 || p > 3 {
					ui.PrintError("Priority must be 1, 2, or 3")
					return
				}
				task.Priority = models.Priority(p)
				i++
			}
		case "-t", "--tags":
			if i+1 < len(args) {
				task.Tags = splitTags(args[i+1])
				i++
			}
		case "--due":
			if i+1 < len(args) {
				due, err := time.Parse("2006-01-02", args[i+1])
				if err != nil {
					ui.PrintError("Date format must be YYYY-MM-DD")
					return
				}
				task.DueDate = &due
				i++
			}
		}
	}

	if err := store.Update(task); err != nil {
		ui.PrintError("Update failed: " + err.Error())
		return
	}
	ui.PrintSuccess(fmt.Sprintf("Task #%d updated.", id))
	ui.PrintTask(task)
}

// ── tag ──────────────────────────────────────────────────────
//
// Usage: gotask tag golang
func cmdFilterTag(store *storage.Store, args []string) {
	if len(args) == 0 {
		ui.PrintError("Usage: gotask tag <tagname>")
		return
	}
	tag := args[0]
	tasks, err := store.GetByTag(tag)
	if err != nil {
		ui.PrintError("Could not load tasks: " + err.Error())
		return
	}
	ui.PrintTaskList(tasks, "Tasks tagged: "+tag)
}

// ── stats ────────────────────────────────────────────────────
func cmdStats(store *storage.Store) {
	tasks, err := store.GetAll()
	if err != nil {
		ui.PrintError("Could not load tasks: " + err.Error())
		return
	}

	// Count by priority
	low, med, high := 0, 0, 0
	for _, t := range tasks {
		switch t.Priority {
		case models.PriorityLow:
			low++
		case models.PriorityMedium:
			med++
		case models.PriorityHigh:
			high++
		}
	}

	fmt.Println("\n  \033[1m\033[36mTask Statistics\033[0m")
	fmt.Println()
	ui.PrintStats(tasks)
	fmt.Printf("\n  \033[90mPriority breakdown:\033[0m  Low: %d  Medium: %d  High: %d\n", low, med, high)
	fmt.Printf("  \033[90mTotal tasks:\033[0m         %d\n\n", len(tasks))
}

// ── help ─────────────────────────────────────────────────────
func cmdHelp() {
	ui.PrintBanner()
	fmt.Print(`  COMMANDS

  gotask add "Title" [flags]     Add a new task
    -d "description"               Add a description
    -p 1|2|3                       Priority: 1=Low 2=Medium 3=High
    -t tag1,tag2                   Comma-separated tags
    --due YYYY-MM-DD               Set a due date

  gotask list [flags]            List all tasks
  gotask ls                      Shorthand for list
    --status pending|in-progress|done
    --priority 1|2|3

  gotask view  <id>              Show full task details
  gotask done  <id>              Mark a task as done
  gotask start <id>              Mark a task as in-progress
  gotask edit  <id> [flags]      Edit a task (same flags as add + --title)
  gotask delete <id>             Delete a task
  gotask rm     <id>             Shorthand for delete
  gotask tag   <tagname>         List tasks by tag
  gotask stats                   Show task statistics
  gotask help                    Show this help

  \033[90mEXAMPLES\033[0m

  gotask add "Learn Go interfaces" -p 3 -t golang,learning --due 2026-05-20
  gotask list --status pending
  gotask done 2
  gotask edit 1 --title "Updated title" -p 2
  gotask tag golang
`)
}

// ── Shared helpers ────────────────────────────────────────────

func parseID(args []string) (int, error) {
	if len(args) == 0 {
		return 0, errors.New("please provide a task ID number")
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, errors.New("task ID must be a number")
	}
	return id, nil
}

func splitTags(raw string) []string {
	parts := strings.Split(raw, ",")
	var tags []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			tags = append(tags, p)
		}
	}
	return tags
}
