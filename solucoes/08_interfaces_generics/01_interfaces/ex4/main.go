package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"portaria/saudacao"
)

type relogioReal struct{}

func (relogioReal) Agora() time.Time { return time.Now() }

type relogioFixo struct{ hora time.Time }

func (r relogioFixo) Agora() time.Time { return r.hora }

func main() {
	hora := flag.String("hora", "", "hora a considerar, como 14:30")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Uso: portaria [-hora HH:MM] NOME")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	var r saudacao.Relogio = relogioReal{}
	if *hora != "" {
		h, err := time.Parse("15:04", *hora)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erro: hora invalida: %q\n", *hora)
			os.Exit(2)
		}
		r = relogioFixo{hora: h}
	}
	fmt.Println(saudacao.Saudar(r, flag.Arg(0)))
}
