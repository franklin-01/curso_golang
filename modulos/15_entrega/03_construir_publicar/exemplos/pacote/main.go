package main

import (
	"fmt"
	"runtime"
)

var versao = "desenvolvimento"

func main() {
	fmt.Printf("pacote %s, para %s/%s\n", versao, runtime.GOOS, runtime.GOARCH)
}
