//go:build darwin && arm64

package main

import _ "embed"

//go:embed tmp/darwin_arm64/mongosh
var MongoshBin []byte

var PlatformName = "darwin_arm64"

