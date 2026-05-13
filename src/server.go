
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// getMongoDataBinaryPath stores the path to the executable that the server will run.
// It is determined at startup based on the current platform and architecture.
var getMongoDataBinaryPath string

func main() {
	port := flag.String("port", "8080", "Port to listen on")
	flag.Parse()

	// --- Determine and Validate Binary Path ---
	// Determine the expected binary name based on the OS and architecture.
	var baseBinaryName string
	switch runtime.GOOS {
	case "windows":
		baseBinaryName = "getMongoData.exe"
	case "linux":
		baseBinaryName = "getMongoData_linux"
	case "darwin":
		switch runtime.GOARCH {
		case "arm64":
			baseBinaryName = "getMongoData_macos_arm64"
		case "amd64":
			baseBinaryName = "getMongoData_macos_intel"
		default:
			// Fallback for other macOS architectures or if a generic build is used
			baseBinaryName = "getMongoData"
		}
	default:
		// Fallback for other OS, assuming a generic name
		baseBinaryName = "getMongoData"
	}

	// Construct the full path to the binary.
	// It's expected to be in the 'bin' directory one level up from 'src/'.
	getMongoDataBinaryPath = filepath.Join("..", "bin", baseBinaryName)

	// Check if the binary exists at the determined path.
	if _, err := os.Stat(getMongoDataBinaryPath); os.IsNotExist(err) {
		// Provide a more informative error message about naming conventions.
		fmt.Fprintf(os.Stderr, "Error: Expected binary '%s' not found at '%s'.\n", baseBinaryName, getMongoDataBinaryPath)
		fmt.Fprintf(os.Stderr, "Please ensure the platform-specific binary is compiled using compile.md instructions and placed in the '../bin/' directory with the correct name for your OS/Arch.\n")
		fmt.Fprintf(os.Stderr, "\nExpected names:\n")
		fmt.Fprintf(os.Stderr, "  - Windows: %s\n", filepath.Join("..", "bin", "getMongoData.exe"))
		fmt.Fprintf(os.Stderr, "  - Linux: %s\n", filepath.Join("..", "bin", "getMongoData_linux"))
		fmt.Fprintf(os.Stderr, "  - macOS (Apple Silicon): %s\n", filepath.Join("..", "bin", "getMongoData_macos_arm64"))
		fmt.Fprintf(os.Stderr, "  - macOS (Intel): %s\n", filepath.Join("..", "bin", "getMongoData_macos_intel"))
		os.Exit(1)
	}
	// Basic check for executability on non-Windows systems.
	if runtime.GOOS != "windows" {
		fileInfo, err := os.Stat(getMongoDataBinaryPath)
		// If stat succeeded but the file is not executable, exit.
		if err == nil && fileInfo.Mode().Perm()&0111 == 0 { // Check if executable bit is set
			fmt.Fprintf(os.Stderr, "Error: getMongoData binary at %s is not executable. Please check permissions.\n", getMongoDataBinaryPath)
			os.Exit(1)
		}
	}
	// --- End Startup Check ---

	http.HandleFunc("/ping", pingHandler)
	http.HandleFunc("/getMongoData", getMongoDataHandler)

	addr := ":" + *port
	fmt.Printf("Server starting on %s\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting server: %v\n", err)
		os.Exit(1)
	}
}

// pingHandler responds with a simple pong message.
func pingHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("pong"))
}

// GetMongoDataRequest defines the structure for the request body of /getMongoData endpoint.
type GetMongoDataRequest struct {
	URI string `json:"uri"`
}

// getMongoDataHandler processes requests to the /getMongoData endpoint by executing the pre-compiled
// getMongoData binary.
func getMongoDataHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Parse the request body for the MongoDB URI.
	var req GetMongoDataRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}
	if req.URI == "" {
		http.Error(w, "URI is required in the request body", http.StatusBadRequest)
		return
	}

	// 2. Execute the getMongoData binary using the globally determined path.
	// The URI is passed as a command-line argument to the binary.
	cmd := exec.Command(getMongoDataBinaryPath, req.URI)

	// Capture the command's output.
	stdout, err := cmd.Output()
	if err != nil {
		// If execution fails, try to return specific error details.
		if exitErr, ok := err.(*exec.ExitError); ok {
			// For ExitErrors, stderr might contain useful info.
			http.Error(w, fmt.Sprintf("getMongoData binary execution failed: %s\nStderr: %s", exitErr.Error(), string(exitErr.Stderr)), http.StatusInternalServerError)
		} else {
			http.Error(w, fmt.Sprintf("getMongoData binary execution failed: %v", err), http.StatusInternalServerError)
		}
		return
	}

	// 3. Send the JSON output back to the client.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(stdout)
}
