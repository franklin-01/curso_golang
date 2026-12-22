package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
)

func usoErrado() {
	flag.Usage()
	os.Exit(2)
}

func main() {
	de := flag.Int("de", 1, "primeiro valor")
	ate := flag.Int("ate", 10, "ultimo valor")
	op := flag.String("op", "mult", "operacao: soma ou mult")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Uso: tabuada [opcoes] NUMERO")
		flag.PrintDefaults()
	}
	flag.Parse()

	n, err := strconv.Atoi(flag.Arg(0))
	if err != nil || flag.NArg() != 1 || *de > *ate || (*op != "soma" && *op != "mult") {
		usoErrado()
	}
	for i := *de; i <= *ate; i++ {
		if *op == "soma" {
			fmt.Printf("%d + %d = %d\n", n, i, n+i)
			continue
		}
		fmt.Printf("%d x %d = %d\n", n, i, n*i)
	}
}
