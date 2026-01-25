package tailwindcss

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestGetPlatformKey(t *testing.T) {
	platformKey := GetPlatformKey()
	expected := runtime.GOOS + "/" + runtime.GOARCH

	if platformKey != expected {
		t.Errorf("GetPlatformKey() = %s; want %s", platformKey, expected)
	}
}

func TestGetBinaryFilename(t *testing.T) {
	filename, err := GetBinaryFilename()
	if err != nil {
		t.Fatalf("GetBinaryFilename() error = %v", err)
	}

	if filename == "" {
		t.Error("GetBinaryFilename() returned empty string")
	}

	// Check that the filename is in our platform mapping
	platformKey := GetPlatformKey()
	expectedFilename, ok := platformMapping[platformKey]
	if !ok {
		t.Skipf("Platform %s not supported, skipping test", platformKey)
	}

	if filename != expectedFilename {
		t.Errorf("GetBinaryFilename() = %s; want %s", filename, expectedFilename)
	}
}

func TestGetDownloadURL(t *testing.T) {
	url, err := GetDownloadURL()
	if err != nil {
		t.Fatalf("GetDownloadURL() error = %v", err)
	}

	if url == "" {
		t.Error("GetDownloadURL() returned empty string")
	}

	// Check that URL contains the base URL and version
	if len(url) < len(BaseDownloadURL) {
		t.Errorf("GetDownloadURL() = %s; should contain %s", url, BaseDownloadURL)
	}
}

func TestGetInstallDir(t *testing.T) {
	// Test default behavior
	installDir, err := GetInstallDir()
	if err != nil {
		t.Fatalf("GetInstallDir() error = %v", err)
	}

	if installDir == "" {
		t.Error("GetInstallDir() returned empty string")
	}

	// Test with environment variable
	customDir := "/tmp/custom-tailwind"
	os.Setenv("TAILWIND_INSTALL_DIR", customDir)
	defer os.Unsetenv("TAILWIND_INSTALL_DIR")

	installDir, err = GetInstallDir()
	if err != nil {
		t.Fatalf("GetInstallDir() with env var error = %v", err)
	}

	if installDir != customDir {
		t.Errorf("GetInstallDir() = %s; want %s", installDir, customDir)
	}
}

func TestGetExecutablePath(t *testing.T) {
	execPath, err := GetExecutablePath()
	if err != nil {
		t.Fatalf("GetExecutablePath() error = %v", err)
	}

	if execPath == "" {
		t.Error("GetExecutablePath() returned empty string")
	}

	// Check that the path ends with the expected binary filename
	filename, _ := GetBinaryFilename()
	if filepath.Base(execPath) != filename {
		t.Errorf("GetExecutablePath() basename = %s; want %s", filepath.Base(execPath), filename)
	}
}

func TestIsInstalled(t *testing.T) {
	// This test just checks that the function doesn't error
	// The actual result depends on whether Tailwind is installed
	_, err := IsInstalled()
	if err != nil {
		t.Fatalf("IsInstalled() error = %v", err)
	}
}

// TestInstall is an integration test that actually downloads and installs Tailwind CSS
// It's skipped by default to avoid unnecessary downloads during testing
func TestInstall(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Use a temporary directory for testing
	tmpDir := t.TempDir()
	os.Setenv("TAILWIND_INSTALL_DIR", tmpDir)
	defer os.Unsetenv("TAILWIND_INSTALL_DIR")

	// First check should show not installed
	installed, err := IsInstalled()
	if err != nil {
		t.Fatalf("IsInstalled() error = %v", err)
	}

	if installed {
		t.Error("IsInstalled() = true before installation; want false")
	}

	// Install
	err = Install()
	if err != nil {
		t.Fatalf("Install() error = %v", err)
	}

	// Second check should show installed
	installed, err = IsInstalled()
	if err != nil {
		t.Fatalf("IsInstalled() after install error = %v", err)
	}

	if !installed {
		t.Error("IsInstalled() = false after installation; want true")
	}

	// Check that the file exists and is executable
	execPath, err := GetExecutablePath()
	if err != nil {
		t.Fatalf("GetExecutablePath() error = %v", err)
	}

	info, err := os.Stat(execPath)
	if err != nil {
		t.Fatalf("os.Stat(%s) error = %v", execPath, err)
	}

	// Check file permissions (should be executable)
	if info.Mode().Perm()&0o111 == 0 {
		t.Errorf("Installed binary is not executable: %v", info.Mode().Perm())
	}
}
