package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

type Registro struct {
	Quando   string
	Nivel    string
	Origem   string
	Mensagem string
}

type Resumo struct {
	Linhas     int
	Ignoradas  int
	Niveis     map[string]int
	Erros      map[string]int
	UltimoErro *Registro
}

func lerRegistro(linha string) (Registro, bool) {
	p := strings.SplitN(linha, " ", 4)
	if len(p) != 4 {
		return Registro{}, false
	}
	switch p[2] {
	case "INFO", "AVISO", "ERRO":
	default:
		return Registro{}, false
	}
	origem, mensagem, ok := strings.Cut(p[3], ": ")
	if !ok {
		return Registro{}, false
	}
	return Registro{
		Quando:   p[0] + " " + p[1],
		Nivel:    p[2],
		Origem:   origem,
		Mensagem: mensagem,
	}, true
}

func (r *Resumo) Somar(linha string) {
	r.Linhas++
	reg, ok := lerRegistro(linha)
	if !ok {
		r.Ignoradas++
		return
	}
	r.Niveis[reg.Nivel]++
	if reg.Nivel == "ERRO" {
		r.Erros[reg.Origem]++
		r.UltimoErro = &reg
	}
}

func analisar(arquivo string) (*Resumo, error) {
	f, err := os.Open(arquivo)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := &Resumo{Niveis: make(map[string]int), Erros: make(map[string]int)}
	leitor := bufio.NewScanner(f)
	for leitor.Scan() {
		r.Somar(leitor.Text())
	}
	return r, leitor.Err()
}

func chaves(m map[string]int) []string {
	var lista []string
	for chave := range m {
		lista = append(lista, chave)
	}
	slices.Sort(lista)
	return lista
}

func (r *Resumo) Texto() string {
	var t strings.Builder
	fmt.Fprintf(&t, "RELATORIO DO LOG\nLinhas: %d\nIgnoradas: %d\n", r.Linhas, r.Ignoradas)

	fmt.Fprintln(&t, "\nPor nivel:")
	for _, nivel := range chaves(r.Niveis) {
		fmt.Fprintf(&t, "  %-5s %d\n", nivel, r.Niveis[nivel])
	}

	fmt.Fprintln(&t, "\nErros por origem:")
	if r.UltimoErro == nil {
		fmt.Fprintln(&t, "  nenhum")
		return t.String()
	}
	origens := chaves(r.Erros)
	slices.SortStableFunc(origens, func(a, b string) int {
		return r.Erros[b] - r.Erros[a]
	})
	for _, origem := range origens {
		fmt.Fprintf(&t, "  %s %d\n", origem, r.Erros[origem])
	}
	e := r.UltimoErro
	fmt.Fprintf(&t, "\nUltimo erro: %s %s: %s\n", e.Quando, e.Origem, e.Mensagem)
	return t.String()
}

func main() {
	resumo, err := analisar("servidor.log")
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	if err := os.WriteFile("relatorio.txt", []byte(resumo.Texto()), 0o644); err != nil {
		fmt.Println("Erro:", err)
		return
	}
	fmt.Println("Relatorio gravado em relatorio.txt")
}
