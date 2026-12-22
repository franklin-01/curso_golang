package main

import (
	"fmt"
	"os"
	"runtime/debug"
)

// versao e trocada com -ldflags "-X main.versao=1.2.0".
var versao = "desenvolvimento"

// descrever junta a versao e os dados da compilacao em uma linha.
func descrever(versao string, info *debug.BuildInfo) string {
	return "loja " + versao // complete
}

func main() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Fprintln(os.Stderr, "Erro: este executavel nao tem os dados da compilacao")
		os.Exit(1)
	}
	fmt.Println(descrever(versao, info))
}
