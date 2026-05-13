//go:build windows && amd64

package main

import _ "embed"

//go:embed tmp/windows_x64/mongosh.exe
var MongoshBin []byte

var PlatformName = "windows_x64"
