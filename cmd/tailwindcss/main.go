package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"github.com/kikihakiem/tailwindcss-go"
)

func main() {
	// Get the path to the Tailwind CSS executable (will install if needed)
	execPath, err := tailwindcss.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// If no arguments provided, just show that it's installed
	if len(os.Args) == 1 {
		fmt.Printf("Tailwind CSS executable: %s\n", execPath)
		fmt.Println("Run with --help to see available options")
		return
	}

	// Execute the Tailwind CSS binary with all arguments passed through
	// Use syscall.Exec to replace the current process (like exec in shell)
	args := append([]string{execPath}, os.Args[1:]...)

	// Try to exec directly (Unix-like systems)
	if err := syscall.Exec(execPath, args, os.Environ()); err != nil {
		// If exec fails (e.g., on Windows), fall back to running as subprocess
		cmd := exec.Command(execPath, os.Args[1:]...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				os.Exit(exitErr.ExitCode())
			}
			fmt.Fprintf(os.Stderr, "Error running Tailwind CSS: %v\n", err)
			os.Exit(1)
		}
	}
}
