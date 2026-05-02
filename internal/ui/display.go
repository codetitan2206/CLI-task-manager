package ui

import (
	"fmt"
	"strings"

	"github.com/yourusername/gotask/internal/models"
)

// ANSI colour codes — no external dependencies needed
const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	blue   = "\033[34m"
	cyan   = "\033[36m"
	grey   = "\033[90m"
	white  = "\033[97m"
)

// ── Helpers ──────────────────────────────────────────────────

func colorPriority(p models.Priority) string {
	switch p {
	case models.PriorityHigh:
		return red + "High" + reset
	case models.PriorityMedium:
		return yellow + "Medium" + reset
	default:
		return grey + "Low" + reset
	}
}

func colorStatus(s models.Status) string {
	switch s {
	case models.StatusDone:
		return green + "✓ done" + reset
	case models.StatusInProgress:
		return cyan + "⟳ in-progress" + reset
	default:
		return white + "○ pending" + reset
	}
}

func separator() {
	fmt.Println(grey + strings.Repeat("─", 60) + reset)
}

// ── Public display functions ─────────────────────────────────

// PrintTask prints a single task in detail view
func PrintTask(t models.Task) {
	separator()
	fmt.Printf("  %s#%d%s  %s%s%s\n", bold+cyan, t.ID, reset, bold, t.Title, reset)
	separator()

	if t.Description != "" {
		fmt.Printf("  %sDesc:%s   %s\n", grey, reset, t.Description)
	}

	fmt.Printf("  %sStatus:%s  %s\n", grey, reset, colorStatus(t.Status))
	fmt.Printf("  %sPriority:%s%s\n", grey, reset, colorPriority(t.Priority))

	if len(t.Tags) > 0 {
		fmt.Printf("  %sTags:%s    %s%s%s\n", grey, reset, cyan, strings.Join(t.Tags, ", "), reset)
	}

	if t.DueDate != nil {
		dueStr := t.DueDate.Format("02 Jan 2006")
		if t.IsOverdue() {
			fmt.Printf("  %sDue:%s     %s%s (OVERDUE)%s\n", grey, reset, red, dueStr, reset)
		} else {
			fmt.Printf("  %sDue:%s     %s\n", grey, reset, dueStr)
		}
	}

	fmt.Printf("  %sCreated:%s %s\n", grey, reset, t.CreatedAt.Format("02 Jan 2006 15:04"))
	fmt.Printf("  %sUpdated:%s %s\n", grey, reset, t.UpdatedAt.Format("02 Jan 2006 15:04"))
	separator()
}

// PrintTaskRow prints a compact single-line summary of a task
func PrintTaskRow(t models.Task) {
	// Strike-through title if done
	title := t.Title
	if t.IsDone() {
		title = grey + title + reset
	}

	overdueFlag := ""
	if t.IsOverdue() {
		overdueFlag = red + " [OVERDUE]" + reset
	}

	tags := ""
	if len(t.Tags) > 0 {
		tags = grey + " [" + strings.Join(t.Tags, ", ") + "]" + reset
	}

	fmt.Printf("  %s%-4d%s %-16s %-18s %s%s%s\n",
		cyan+bold, t.ID, reset,
		colorStatus(t.Status),
		colorPriority(t.Priority),
		title,
		tags,
		overdueFlag,
	)
}

// PrintTaskList prints a table of tasks with a header
func PrintTaskList(tasks []models.Task, heading string) {
	if heading != "" {
		fmt.Printf("\n%s%s%s\n", bold+blue, heading, reset)
	}
	if len(tasks) == 0 {
		fmt.Printf("  %sNo tasks found.%s\n\n", grey, reset)
		return
	}

	separator()
	fmt.Printf("  %s%-4s %-16s %-18s %s%s\n", bold+grey, "ID", "STATUS", "PRIORITY", "TITLE", reset)
	separator()

	for _, t := range tasks {
		PrintTaskRow(t)
	}
	separator()
	fmt.Printf("  %s%d task(s)%s\n\n", grey, len(tasks), reset)
}

// PrintSuccess prints a green success message
func PrintSuccess(msg string) {
	fmt.Printf("%s✓ %s%s\n", green, msg, reset)
}

// PrintError prints a red error message
func PrintError(msg string) {
	fmt.Printf("%s✗ %s%s\n", red, msg, reset)
}

// PrintInfo prints a blue informational message
func PrintInfo(msg string) {
	fmt.Printf("%sℹ %s%s\n", blue, msg, reset)
}

// PrintBanner prints the app title banner
func PrintBanner() {
	fmt.Printf("\n%s%s", bold+cyan, `
   ██████╗  ██████╗ ████████╗ █████╗ ███████╗██╗  ██╗
  ██╔════╝ ██╔═══██╗╚══██╔══╝██╔══██╗██╔════╝██║ ██╔╝
  ██║  ███╗██║   ██║   ██║   ███████║███████╗█████╔╝ 
  ██║   ██║██║   ██║   ██║   ██╔══██║╚════██║██╔═██╗ 
  ╚██████╔╝╚██████╔╝   ██║   ██║  ██║███████║██║  ██╗
   ╚═════╝  ╚═════╝    ╚═╝   ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝
`)
	fmt.Printf("%s  Your personal CLI task manager — built in Go%s\n\n", grey, reset)
}

// PrintStats prints a quick summary of task counts
func PrintStats(tasks []models.Task) {
	pending, inProgress, done, overdue := 0, 0, 0, 0
	for _, t := range tasks {
		switch t.Status {
		case models.StatusPending:
			pending++
		case models.StatusInProgress:
			inProgress++
		case models.StatusDone:
			done++
		}
		if t.IsOverdue() {
			overdue++
		}
	}
	fmt.Printf("  %sPending:%s %-4d  %sIn Progress:%s %-4d  %sDone:%s %-4d",
		white, reset, pending,
		cyan, reset, inProgress,
		green, reset, done,
	)
	if overdue > 0 {
		fmt.Printf("  %sOverdue: %d%s", red, overdue, reset)
	}
	fmt.Println()
}
