# Compilation Guide for getMongoData

This project bundles the `getMongoData.js` script and the official `mongosh` binary into a single, standalone Go executable.

## Prerequisites

- **Go 1.16+** installed on your machine.
- Internet connection (to download the `mongosh` binaries).

## Step 1: Initialize the Environment

Before the first build, or when adding new platforms, you need to download the required `mongosh` binaries and sync the JS script.

```bash
# Navigate to the source directory
cd src

# Run generate to download binaries and sync getMongoData.js
go generate
```

This will:
1. Copy the `getMongoData.js` from the root into `src/`.
2. Download the correct binaries into `src/bin/` based on `src/platforms.json`.

## Step 2: Compile for Your Platform

From the **`src/`** directory, run the following commands:

### Compile for Current Platform (Local)
```bash
go build -o ../bin/getMongoData .
```

### Cross-Compilation

Note that the resulting binary will only contain the `mongosh` version for the **target** platform.

#### Build for Linux (x64)
```bash
GOOS=linux GOARCH=amd64 go build -o ../bin/getMongoData_linux .
```

#### Build for Windows (x64)
```bash
GOOS=windows GOARCH=amd64 go build -o ../bin/getMongoData.exe .
```

#### Build for macOS (Apple Silicon)
```bash
GOOS=darwin GOARCH=arm64 go build -o ../bin/getMongoData_macos_arm64 .
```

#### Build for macOS (Intel)
```bash
GOOS=darwin GOARCH=amd64 go build -o ../bin/getMongoData_macos_intel .
```

## Step 3: Distribution

The resulting file in **`../bin/`** (e.g., `../bin/getMongoData`) is a single, self-contained binary. You can distribute it to any machine of the same architecture, and it will run without needing Node.js, `mongosh`, or Go installed.

## Usage

```bash
./getMongoData "mongodb+srv://<USERNAME>:<PASSWORD>@your-cluster.mongodb.net/" > report.json
```
