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
	dados := make(map[string]string)
	for _, s := range info.Settings {
		dados[s.Key] = s.Value
	}
	texto := "loja " + versao
	if revisao := dados["vcs.revision"]; revisao != "" {
		texto += " (" + revisao[:min(12, len(revisao))]
		if dados["vcs.modified"] == "true" {
			texto += ", alterada"
		}
		texto += ")"
	}
	return fmt.Sprintf("%s %s %s/%s", texto, info.GoVersion, dados["GOOS"], dados["GOARCH"])
}

func main() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Fprintln(os.Stderr, "Erro: este executavel nao tem os dados da compilacao")
		os.Exit(1)
	}
	fmt.Println(descrever(versao, info))
}
