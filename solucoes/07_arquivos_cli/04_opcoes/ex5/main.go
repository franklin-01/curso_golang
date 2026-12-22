package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
)

const uso = `Uso: gaveta COMANDO [opcoes]
  guardar [-gaveta G] [-forcar] CHAVE TEXTO...
  pegar   [-gaveta G] CHAVE
  listar  [-gaveta G]
  apagar  [-gaveta G] CHAVE`

const gavetaPadrao = "geral"

var ErrUso = errors.New("uso incorreto")

// Gavetas guarda os textos por gaveta e por chave.
type Gavetas map[string]map[string]string

func nomeDoArquivo() string {
	if arquivo := os.Getenv("GAVETA_ARQUIVO"); arquivo != "" {
		return arquivo
	}
	return "gaveta.json"
}

func carregar() (Gavetas, error) {
	g := make(Gavetas)
	dados, err := os.ReadFile(nomeDoArquivo())
	if errors.Is(err, os.ErrNotExist) {
		return g, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(dados, &g); err != nil {
		return nil, fmt.Errorf("ler %s: %w", nomeDoArquivo(), err)
	}
	return g, nil
}

func (g Gavetas) salvar() error {
	dados, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(nomeDoArquivo(), dados, 0o600)
}

func (g Gavetas) buscar(gaveta, chave string) (string, error) {
	texto, ok := g[gaveta][chave]
	if !ok {
		return "", fmt.Errorf("%s nao existe em %s", chave, gaveta)
	}
	return texto, nil
}

func guardar(g Gavetas, args []string) error {
	fs := flag.NewFlagSet("guardar", flag.ExitOnError)
	gaveta := fs.String("gaveta", gavetaPadrao, "onde guardar")
	forcar := fs.Bool("forcar", false, "substitui se ja existir")
	fs.Parse(args)
	if fs.NArg() < 2 {
		return ErrUso
	}
	chave := fs.Arg(0)
	if _, existe := g[*gaveta][chave]; existe && !*forcar {
		return fmt.Errorf("%s ja existe em %s (use -forcar)", chave, *gaveta)
	}
	if g[*gaveta] == nil {
		g[*gaveta] = make(map[string]string)
	}
	g[*gaveta][chave] = strings.Join(fs.Args()[1:], " ")
	return g.salvar()
}

func pegar(g Gavetas, args []string) error {
	fs := flag.NewFlagSet("pegar", flag.ExitOnError)
	gaveta := fs.String("gaveta", gavetaPadrao, "onde procurar")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return ErrUso
	}
	texto, err := g.buscar(*gaveta, fs.Arg(0))
	if err != nil {
		return err
	}
	fmt.Println(texto)
	return nil
}

func listar(g Gavetas, args []string) error {
	fs := flag.NewFlagSet("listar", flag.ExitOnError)
	so := fs.String("gaveta", "", "mostra so esta gaveta")
	fs.Parse(args)
	if fs.NArg() != 0 {
		return ErrUso
	}
	var nomes []string
	for gaveta, textos := range g {
		if *so != "" && gaveta != *so {
			continue
		}
		for chave := range textos {
			nomes = append(nomes, gaveta+"/"+chave)
		}
	}
	slices.Sort(nomes)
	for _, nome := range nomes {
		fmt.Println(nome)
	}
	return nil
}

func apagar(g Gavetas, args []string) error {
	fs := flag.NewFlagSet("apagar", flag.ExitOnError)
	gaveta := fs.String("gaveta", gavetaPadrao, "de onde apagar")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return ErrUso
	}
	if _, err := g.buscar(*gaveta, fs.Arg(0)); err != nil {
		return err
	}
	delete(g[*gaveta], fs.Arg(0))
	if len(g[*gaveta]) == 0 {
		delete(g, *gaveta)
	}
	return g.salvar()
}

func executar(args []string) error {
	comandos := map[string]func(Gavetas, []string) error{
		"guardar": guardar,
		"pegar":   pegar,
		"listar":  listar,
		"apagar":  apagar,
	}
	if len(args) == 0 {
		return ErrUso
	}
	comando, ok := comandos[args[0]]
	if !ok {
		return ErrUso
	}
	g, err := carregar()
	if err != nil {
		return err
	}
	return comando(g, args[1:])
}

func main() {
	err := executar(os.Args[1:])
	if errors.Is(err, ErrUso) {
		fmt.Fprintln(os.Stderr, uso)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
