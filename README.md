# tailwindcss-go

A Go package that automatically downloads and installs the [Tailwind CSS standalone CLI](https://tailwindcss.com/blog/standalone-cli) for your platform.

This is a port of [tailwindcss-rails](https://github.com/rails/tailwindcss-rails) to Go, providing similar functionality for Go applications.

## Features

- 🚀 Automatic platform detection (macOS, Linux, Windows)
- 📦 Downloads the correct Tailwind CSS binary for your architecture
- 🔧 Installs on first use - no manual setup required
- 🎯 Supports all platforms that Tailwind CSS supports:
  - macOS (arm64, x64)
  - Linux (x64, arm64, armv7)
  - Windows (x64)

## Installation

```bash
go get github.com/kikihakiem/tailwindcss-go
```

## Usage

### As a Library

Use the package in your Go code to get the path to the Tailwind CSS executable:

```go
package main

import (
    "fmt"
    "os/exec"

    "github.com/kikihakiem/tailwindcss-go"
)

func main() {
    // Get the executable path (will download and install if needed)
    execPath, err := tailwindcss.Executable()
    if err != nil {
        panic(err)
    }

    // Run Tailwind CSS
    cmd := exec.Command(execPath, "--help")
    output, err := cmd.Output()
    if err != nil {
        panic(err)
    }

    fmt.Println(string(output))
}
```

### As a Command-Line Tool

Install the CLI wrapper:

```bash
go install github.com/kikihakiem/tailwindcss-go/cmd/tailwindcss@latest
```

Then use it like the regular Tailwind CSS CLI:

```bash
# First run will download and install Tailwind CSS
tailwindcss --help

# Build your CSS
tailwindcss -i input.css -o output.css

# Watch for changes
tailwindcss -i input.css -o output.css --watch

# Minify for production
tailwindcss -i input.css -o output.css --minify
```

## Configuration

### Custom Install Directory

By default, the Tailwind CSS binary is installed to `~/.tailwindcss-go/bin/`. You can customize this by setting the `TAILWIND_INSTALL_DIR` environment variable:

```bash
export TAILWIND_INSTALL_DIR=/usr/local/bin
```

## How It Works

When you first use the package or CLI:

1. It detects your operating system and CPU architecture using Go's `runtime` package
2. Maps your platform to the corresponding Tailwind CSS binary name
3. Downloads the binary from the official [Tailwind CSS GitHub releases](https://github.com/tailwindlabs/tailwindcss/releases)
4. Installs it to `~/.tailwindcss-go/bin/` (or your custom directory)
5. Makes the binary executable

On subsequent uses, it checks if the binary is already installed and skips the download.

## Supported Platforms

| Platform | Architecture | Tailwind Binary |
|----------|-------------|-----------------|
| macOS | arm64 | tailwindcss-macos-arm64 |
| macOS | x64 | tailwindcss-macos-x64 |
| Linux | x64 | tailwindcss-linux-x64 |
| Linux | arm64 | tailwindcss-linux-arm64 |
| Linux | armv7 | tailwindcss-linux-armv7 |
| Windows | x64 | tailwindcss-windows-x64.exe |

## API Reference

### Functions

#### `Install() error`
Downloads and installs the Tailwind CSS binary if not already installed.

#### `Executable() (string, error)`
Returns the path to the Tailwind CSS executable, installing it if necessary.

#### `IsInstalled() (bool, error)`
Checks if the Tailwind CSS binary is already installed.

#### `GetExecutablePath() (string, error)`
Returns the full path where the executable should be installed.

#### `GetPlatformKey() string`
Returns the platform key for the current system (e.g., "darwin/arm64").

#### `GetBinaryFilename() (string, error)`
Returns the Tailwind CSS binary filename for the current platform.

## Version

Currently using Tailwind CSS **v4.1.18**.

To use a different version, you can fork this repository and change the `TailwindVersion` constant in `tailwindcss.go`.

## License

MIT License - see LICENSE file for details.

## Credits

Inspired by:
- [tailwindcss-rails](https://github.com/rails/tailwindcss-rails) by Rails team
- [tailwindcss-ruby](https://github.com/flavorjones/tailwindcss-ruby) by Mike Dalessio

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
