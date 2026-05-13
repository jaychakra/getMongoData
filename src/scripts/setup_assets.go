package scripts

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func SetupAssets() {
	clean := flag.Bool("clean", false, "Clean up temporary build artifacts in src/tmp")
	flag.Parse()

	if *clean {
		fmt.Println("Cleaning up temporary directory...")
		os.RemoveAll("tmp")
		return
	}

	// 1. Setup the temporary directory for embedding
	fmt.Println("Setting up src/tmp for embedding...")
	os.MkdirAll("tmp", 0755)

	// 2. Sync getMongoData.js from root into src/tmp
	scriptData, err := os.ReadFile(filepath.Join("..", "getMongoData.js"))
	if err != nil {
		fmt.Printf("Error reading root script: %v\n", err)
		return
	}
	os.WriteFile("tmp/getMongoData.js", scriptData, 0644)

	// 3. Load platforms.json
	data, err := os.ReadFile("platforms.json")
	if err != nil {
		fmt.Printf("Error reading platforms.json: %v\n", err)
		return
	}

	var platforms map[string]string
	json.Unmarshal(data, &platforms)

	// 4. Download binaries into src/tmp
	for platform, url := range platforms {
		destDir := filepath.Join("tmp", platform)
		if _, err := os.Stat(destDir); os.IsNotExist(err) {
			fmt.Printf("Downloading %s...\n", platform)
			os.MkdirAll(destDir, 0755)
			if strings.HasSuffix(url, ".zip") {
				downloadAndUnzip(url, destDir)
			} else {
				downloadAndUntar(url, destDir)
			}
		}
	}
}

func downloadAndUnzip(url, destDir string) {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Error downloading %s: %v\n", url, err)
		return
	}
	defer resp.Body.Close()
	tmpFile, _ := os.CreateTemp("", "*.zip")
	defer os.Remove(tmpFile.Name())
	io.Copy(tmpFile, resp.Body)
	r, err := zip.OpenReader(tmpFile.Name())
	if err != nil {
		fmt.Printf("Error opening zip %s: %v\n", tmpFile.Name(), err)
		return
	}
	defer r.Close()
	for _, f := range r.File {
		if strings.HasSuffix(f.Name, "bin/mongosh") || strings.HasSuffix(f.Name, "bin/mongosh.exe") {
			rc, _ := f.Open()
			out, _ := os.Create(filepath.Join(destDir, filepath.Base(f.Name)))
			io.Copy(out, rc)
			out.Close()
			rc.Close()
		}
	}
}

func downloadAndUntar(url, destDir string) {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Error downloading %s: %v\n", url, err)
		return
	}
	defer resp.Body.Close()
	gzr, _ := gzip.NewReader(resp.Body)
	defer gzr.Close()
	tr := tar.NewReader(gzr)
	for {
		header, err := tr.Next()
		if err == io.EOF { break }
		if strings.HasSuffix(header.Name, "bin/mongosh") {
			out, _ := os.Create(filepath.Join(destDir, filepath.Base(header.Name)))
			io.Copy(out, tr)
			out.Close()
		}
	}
}
