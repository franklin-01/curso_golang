package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"os"
	"slices"
	"strings"
)

type Livro struct {
	Titulo string `json:"titulo"`
	Autor  string `json:"autor"`
	Ano    int    `json:"ano"`
}

type Exportador interface {
	Exportar(livros []Livro) string
}

type Texto struct{}

func (Texto) Exportar(livros []Livro) string {
	var linhas []string
	for _, l := range livros {
		linhas = append(linhas, fmt.Sprintf("%s (%d) - %s", l.Titulo, l.Ano, l.Autor))
	}
	return strings.Join(linhas, "\n")
}

type CSV struct{}

func (CSV) Exportar(livros []Livro) string {
	linhas := []string{"titulo;autor;ano"}
	for _, l := range livros {
		linhas = append(linhas, fmt.Sprintf("%s;%s;%d", l.Titulo, l.Autor, l.Ano))
	}
	return strings.Join(linhas, "\n")
}

type HTML struct{}

func (HTML) Exportar(livros []Livro) string {
	linhas := []string{"<ul>"}
	for _, l := range livros {
		linhas = append(linhas, fmt.Sprintf("  <li>%s, %d</li>", html.EscapeString(l.Titulo), l.Ano))
	}
	return strings.Join(append(linhas, "</ul>"), "\n")
}

func escolher(formato string) (Exportador, error) {
	formatos := map[string]Exportador{"texto": Texto{}, "csv": CSV{}, "html": HTML{}}
	if e, ok := formatos[formato]; ok {
		return e, nil
	}
	var nomes []string
	for nome := range formatos {
		nomes = append(nomes, nome)
	}
	slices.Sort(nomes)
	return nil, fmt.Errorf("formato desconhecido: %q (use %s)", formato, strings.Join(nomes, ", "))
}

func carregar(arquivo string) ([]Livro, error) {
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return nil, err
	}
	var livros []Livro
	if err := json.Unmarshal(dados, &livros); err != nil {
		return nil, fmt.Errorf("ler %s: %w", arquivo, err)
	}
	return livros, nil
}

func sair(codigo int, err error) {
	fmt.Fprintln(os.Stderr, "Erro:", err)
	os.Exit(codigo)
}

func main() {
	formato := flag.String("formato", "texto", "formato da saida")
	arquivo := flag.String("arquivo", "livros.json", "arquivo com os livros")
	flag.Parse()

	e, err := escolher(*formato)
	if err != nil {
		sair(2, err)
	}
	livros, err := carregar(*arquivo)
	if err != nil {
		sair(1, err)
	}
	fmt.Println(e.Exportar(livros))
}
