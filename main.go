package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/yourusername/gotask/cmd"
	"github.com/yourusername/gotask/internal/storage"
)

func main() {
	// Store tasks in ~/.gotask/tasks.json
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Error: could not find home directory:", err)
		os.Exit(1)
	}

	dataDir := filepath.Join(homeDir, ".gotask")
	store, err := storage.NewStore(dataDir)
	if err != nil {
		fmt.Println("Error: could not initialise storage:", err)
		os.Exit(1)
	}

	cmd.Run(store)
}
