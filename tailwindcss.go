package tailwindcss

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

const (
	// TailwindVersion is the version of Tailwind CSS to download
	TailwindVersion = "v4.1.18"

	// BaseDownloadURL is the GitHub releases URL for Tailwind CSS
	BaseDownloadURL = "https://github.com/tailwindlabs/tailwindcss/releases/download"
)

// platformMapping maps Go's runtime.GOOS/GOARCH to Tailwind's release filenames
var platformMapping = map[string]string{
	"darwin/arm64":  "tailwindcss-macos-arm64",
	"darwin/amd64":  "tailwindcss-macos-x64",
	"windows/amd64": "tailwindcss-windows-x64.exe",
	"linux/amd64":   "tailwindcss-linux-x64",
	"linux/arm64":   "tailwindcss-linux-arm64",
	"linux/arm":     "tailwindcss-linux-armv7",
}

// GetPlatformKey returns the platform key for the current system
func GetPlatformKey() string {
	return fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH)
}

// GetBinaryFilename returns the Tailwind CSS binary filename for the current platform
func GetBinaryFilename() (string, error) {
	platformKey := GetPlatformKey()
	filename, ok := platformMapping[platformKey]
	if !ok {
		return "", fmt.Errorf("unsupported platform: %s", platformKey)
	}
	return filename, nil
}

// GetDownloadURL returns the full download URL for the current platform
func GetDownloadURL() (string, error) {
	filename, err := GetBinaryFilename()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/%s/%s", BaseDownloadURL, TailwindVersion, filename), nil
}

// GetInstallDir returns the directory where the Tailwind CSS binary should be installed
// It checks the TAILWIND_INSTALL_DIR environment variable first, then falls back to
// a directory within the user's home directory
func GetInstallDir() (string, error) {
	// Check environment variable first
	if installDir := os.Getenv("TAILWIND_INSTALL_DIR"); installDir != "" {
		return installDir, nil
	}

	// Fall back to ~/.tailwindcss-go/bin
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get user home directory: %w", err)
	}

	return filepath.Join(homeDir, ".tailwindcss-go", "bin"), nil
}

// GetExecutablePath returns the full path to the installed Tailwind CSS executable
func GetExecutablePath() (string, error) {
	installDir, err := GetInstallDir()
	if err != nil {
		return "", err
	}

	filename, err := GetBinaryFilename()
	if err != nil {
		return "", err
	}

	return filepath.Join(installDir, filename), nil
}

// IsInstalled checks if the Tailwind CSS binary is already installed
func IsInstalled() (bool, error) {
	execPath, err := GetExecutablePath()
	if err != nil {
		return false, err
	}

	info, err := os.Stat(execPath)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	// Check if it's a regular file and executable
	return info.Mode().IsRegular(), nil
}

// DownloadBinary downloads the Tailwind CSS binary for the current platform
func DownloadBinary(destPath string) error {
	downloadURL, err := GetDownloadURL()
	if err != nil {
		return err
	}

	fmt.Printf("Downloading Tailwind CSS from %s...\n", downloadURL)

	// Create HTTP request
	resp, err := http.Get(downloadURL)
	if err != nil {
		return fmt.Errorf("failed to download binary: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download binary: HTTP %d", resp.StatusCode)
	}

	// Create destination directory if it doesn't exist
	destDir := filepath.Dir(destPath)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return fmt.Errorf("failed to create install directory: %w", err)
	}

	// Create temporary file
	tmpFile, err := os.CreateTemp(destDir, "tailwindcss-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temporary file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath) // Clean up temp file if we fail

	// Copy downloaded content to temporary file
	_, err = io.Copy(tmpFile, resp.Body)
	tmpFile.Close()
	if err != nil {
		return fmt.Errorf("failed to write binary: %w", err)
	}

	// Make the binary executable
	if err := os.Chmod(tmpPath, 0o755); err != nil {
		return fmt.Errorf("failed to make binary executable: %w", err)
	}

	// Move temporary file to final destination
	if err := os.Rename(tmpPath, destPath); err != nil {
		return fmt.Errorf("failed to move binary to final location: %w", err)
	}

	fmt.Printf("Successfully installed Tailwind CSS to %s\n", destPath)
	return nil
}

// Install downloads and installs the Tailwind CSS binary if it's not already installed
func Install() error {
	installed, err := IsInstalled()
	if err != nil {
		return err
	}

	if installed {
		execPath, _ := GetExecutablePath()
		fmt.Printf("Tailwind CSS is already installed at %s\n", execPath)
		return nil
	}

	execPath, err := GetExecutablePath()
	if err != nil {
		return err
	}

	return DownloadBinary(execPath)
}

// Executable returns the path to the Tailwind CSS executable, installing it if necessary
func Executable() (string, error) {
	if err := Install(); err != nil {
		return "", err
	}

	return GetExecutablePath()
}
