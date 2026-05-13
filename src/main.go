package main

import (
	_ "embed"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

//go:embed tmp/getMongoData.js
var scriptData []byte

func main() {
	uri := flag.String("uri", "", "MongoDB connection URI")
	forceExtract := flag.Bool("extract", false, "Force re-extraction of the environment")
	flag.Parse()

	if *uri == "" {
		if len(flag.Args()) > 0 {
			*uri = flag.Args()[0]
		} else {
			fmt.Fprintln(os.Stderr, "Usage: getMongoData <connection_string>")
			os.Exit(1)
		}
	}

	// 1. Determine persistent cache directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting home directory: %v\n", err)
		os.Exit(1)
	}
	// platformName and mongoshBin are provided by platform-specific embed_*.go files
	cacheDir := filepath.Join(homeDir, ".getMongoData", PlatformName)
	
	mongoshExecutableName := "mongosh"
	if runtime.GOOS == "windows" {
		mongoshExecutableName += ".exe"
	}
	
	localMongoshPath := filepath.Join(cacheDir, mongoshExecutableName)
	localScriptPath := filepath.Join(cacheDir, "getMongoData.js")

	// 2. Check if we need to extract
	if _, err := os.Stat(localMongoshPath); os.IsNotExist(err) || *forceExtract {
		fmt.Fprintf(os.Stderr, "Extracting embedded environment to %s...\n", cacheDir)
		
		if err := os.MkdirAll(cacheDir, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating cache dir: %v\n", err)
			os.Exit(1)
		}

		if err := os.WriteFile(localMongoshPath, MongoshBin, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error extracting mongosh: %v\n", err)
			os.Exit(1)
		}
		if err := os.WriteFile(localScriptPath, scriptData, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error extracting script: %v\n", err)
			os.Exit(1)
		}
	}

	// 3. Execute
	cmd := exec.Command(localMongoshPath, "--quiet", "--norc", *uri, localScriptPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "\nExecution failed: %v\n", err)
		os.Exit(1)
	}
}
