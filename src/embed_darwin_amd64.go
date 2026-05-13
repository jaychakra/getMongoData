//go:build darwin && amd64

package main

import _ "embed"

//go:embed tmp/darwin_x64/mongosh
var MongoshBin []byte

var PlatformName = "darwin_x64"
