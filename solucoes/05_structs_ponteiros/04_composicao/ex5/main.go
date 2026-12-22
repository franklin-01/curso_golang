package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const limiteDeLivros = 2

type Leitor struct {
	Nome string
}

type Livro struct {
	Titulo string
	Autor  string
	Com    *Leitor
}

func (l Livro) String() string {
	situacao := "disponivel"
	if l.Com != nil {
		situacao = "com " + l.Com.Nome
	}
	return fmt.Sprintf("%s (%s) - %s", l.Titulo, l.Autor, situacao)
}

type Biblioteca struct {
	livros   []*Livro
	leitores []*Leitor
}

func (b *Biblioteca) livro(titulo string) *Livro {
	for _, l := range b.livros {
		if l.Titulo == titulo {
			return l
		}
	}
	return nil
}

func (b *Biblioteca) leitor(nome string) *Leitor {
	for _, l := range b.leitores {
		if l.Nome == nome {
			return l
		}
	}
	return nil
}

func (b *Biblioteca) quantosCom(leitor *Leitor) int {
	total := 0
	for _, l := range b.livros {
		if l.Com == leitor {
			total++
		}
	}
	return total
}

func (b *Biblioteca) CadastrarLivro(titulo, autor string) string {
	if b.livro(titulo) != nil {
		return "Erro: ja cadastrado"
	}
	b.livros = append(b.livros, &Livro{Titulo: titulo, Autor: autor})
	return ""
}

func (b *Biblioteca) CadastrarLeitor(nome string) string {
	if b.leitor(nome) != nil {
		return "Erro: ja cadastrado"
	}
	b.leitores = append(b.leitores, &Leitor{Nome: nome})
	return ""
}

func (b *Biblioteca) Emprestar(titulo, nome string) string {
	livro := b.livro(titulo)
	if livro == nil {
		return "Erro: livro nao encontrado"
	}
	leitor := b.leitor(nome)
	if leitor == nil {
		return "Erro: leitor nao encontrado"
	}
	if livro.Com != nil {
		return fmt.Sprintf("Erro: %s ja esta com %s", titulo, livro.Com.Nome)
	}
	if b.quantosCom(leitor) >= limiteDeLivros {
		return fmt.Sprintf("Erro: %s ja tem %d livros", nome, limiteDeLivros)
	}
	livro.Com = leitor
	return fmt.Sprintf("%s emprestado para %s", titulo, nome)
}

func (b *Biblioteca) Devolver(titulo string) string {
	livro := b.livro(titulo)
	if livro == nil {
		return "Erro: livro nao encontrado"
	}
	if livro.Com == nil {
		return fmt.Sprintf("Erro: %s nao esta emprestado", titulo)
	}
	livro.Com = nil
	return titulo + " devolvido"
}

func (b *Biblioteca) Relatorio() string {
	var linhas []string
	for _, l := range b.livros {
		linhas = append(linhas, l.String())
	}
	for _, l := range b.leitores {
		linhas = append(linhas, fmt.Sprintf("%s: %d livro(s)", l.Nome, b.quantosCom(l)))
	}
	return strings.Join(linhas, "\n")
}

func executar(b *Biblioteca, linha string) string {
	p := strings.Split(linha, ";")
	switch {
	case p[0] == "livro" && len(p) == 3:
		return b.CadastrarLivro(p[1], p[2])
	case p[0] == "leitor" && len(p) == 2:
		return b.CadastrarLeitor(p[1])
	case p[0] == "emprestar" && len(p) == 3:
		return b.Emprestar(p[1], p[2])
	case p[0] == "devolver" && len(p) == 2:
		return b.Devolver(p[1])
	case p[0] == "relatorio" && len(p) == 1:
		return b.Relatorio()
	}
	return "Erro: comando invalido"
}

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	var b Biblioteca
	for leitor.Scan() {
		if resposta := executar(&b, leitor.Text()); resposta != "" {
			fmt.Println(resposta)
		}
	}
}
