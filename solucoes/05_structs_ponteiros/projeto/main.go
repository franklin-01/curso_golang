package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

type Contato struct {
	Nome     string
	Telefone string
	Email    string
}

func (c Contato) String() string {
	return fmt.Sprintf("%-20s %-12s %s", c.Nome, c.Telefone, c.Email)
}

type Agenda struct {
	contatos map[string]Contato
}

func NovaAgenda() *Agenda {
	return &Agenda{contatos: make(map[string]Contato)}
}

func (a *Agenda) Adicionar(c Contato) string {
	if c.Nome == "" {
		return "nome vazio"
	}
	if !strings.Contains(c.Email, "@") {
		return "email invalido"
	}
	if _, existe := a.contatos[c.Nome]; existe {
		return "contato ja existe"
	}
	a.contatos[c.Nome] = c
	return ""
}

func (a *Agenda) MudarTelefone(nome, telefone string) bool {
	c, ok := a.contatos[nome]
	if !ok {
		return false
	}
	c.Telefone = telefone
	a.contatos[nome] = c
	return true
}

func (a *Agenda) Remover(nome string) bool {
	if _, ok := a.contatos[nome]; !ok {
		return false
	}
	delete(a.contatos, nome)
	return true
}

func (a *Agenda) Listar() []Contato {
	var lista []Contato
	for _, c := range a.contatos {
		lista = append(lista, c)
	}
	slices.SortFunc(lista, func(x, y Contato) int {
		return strings.Compare(x.Nome, y.Nome)
	})
	return lista
}

func (a *Agenda) Buscar(texto string) []Contato {
	texto = strings.ToLower(texto)
	var achados []Contato
	for _, c := range a.Listar() {
		if strings.Contains(strings.ToLower(c.Nome), texto) ||
			strings.Contains(strings.ToLower(c.Email), texto) {
			achados = append(achados, c)
		}
	}
	return achados
}

func separar(linha string) []string {
	partes := strings.Split(linha, ";")
	for i := range partes {
		partes[i] = strings.TrimSpace(partes[i])
	}
	return partes
}

func responder(ok bool, mensagem string) {
	if ok {
		fmt.Println(mensagem)
		return
	}
	fmt.Println("Erro: contato nao encontrado")
}

func executar(a *Agenda, p []string) {
	switch {
	case p[0] == "adicionar" && len(p) == 4:
		erro := a.Adicionar(Contato{Nome: p[1], Telefone: p[2], Email: p[3]})
		if erro != "" {
			fmt.Println("Erro:", erro)
			return
		}
		fmt.Println("Contato salvo")
	case p[0] == "telefone" && len(p) == 3:
		responder(a.MudarTelefone(p[1], p[2]), "Telefone atualizado")
	case p[0] == "remover" && len(p) == 2:
		responder(a.Remover(p[1]), "Contato removido")
	case p[0] == "buscar" && len(p) == 2:
		achados := a.Buscar(p[1])
		if len(achados) == 0 {
			fmt.Println("Nada encontrado")
		}
		for _, c := range achados {
			fmt.Println(c)
		}
	case p[0] == "listar" && len(p) == 1:
		lista := a.Listar()
		for _, c := range lista {
			fmt.Println(c)
		}
		fmt.Println("Total:", len(lista))
	default:
		fmt.Println("Erro: comando invalido")
	}
}

func main() {
	agenda := NovaAgenda()
	leitor := bufio.NewScanner(os.Stdin)
	for leitor.Scan() {
		partes := separar(leitor.Text())
		if len(partes) == 1 && partes[0] == "sair" {
			break
		}
		executar(agenda, partes)
	}
}
