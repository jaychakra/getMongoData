//go:build linux && amd64

package main

import _ "embed"

//go:embed tmp/linux_x64/mongosh
var MongoshBin []byte

var PlatformName = "linux_x64"
