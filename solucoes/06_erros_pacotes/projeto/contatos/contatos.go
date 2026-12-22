// Package contatos guarda contatos e as regras sobre eles.
package contatos

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Os erros devolvidos pela Agenda.
var (
	ErrNomeVazio     = errors.New("nome vazio")
	ErrEmailInvalido = errors.New("email invalido")
	ErrJaExiste      = errors.New("contato ja existe")
	ErrNaoEncontrado = errors.New("contato nao encontrado")
)

// Contato e uma pessoa da agenda.
type Contato struct {
	Nome     string
	Telefone string
	Email    string
}

// String mostra o contato em colunas.
func (c Contato) String() string {
	return fmt.Sprintf("%-20s %-12s %s", c.Nome, c.Telefone, c.Email)
}

// Agenda guarda contatos com nomes unicos. Crie com Nova.
type Agenda struct {
	contatos map[string]Contato
}

// Nova cria uma agenda vazia.
func Nova() *Agenda {
	return &Agenda{contatos: make(map[string]Contato)}
}

// Adicionar inclui um contato novo.
func (a *Agenda) Adicionar(c Contato) error {
	if c.Nome == "" {
		return ErrNomeVazio
	}
	if !strings.Contains(c.Email, "@") {
		return ErrEmailInvalido
	}
	if _, existe := a.contatos[c.Nome]; existe {
		return fmt.Errorf("%s: %w", c.Nome, ErrJaExiste)
	}
	a.contatos[c.Nome] = c
	return nil
}

// buscarNome devolve o contato com exatamente este nome.
func (a *Agenda) buscarNome(nome string) (Contato, error) {
	c, ok := a.contatos[nome]
	if !ok {
		return Contato{}, fmt.Errorf("%s: %w", nome, ErrNaoEncontrado)
	}
	return c, nil
}

// MudarTelefone troca o telefone de um contato.
func (a *Agenda) MudarTelefone(nome, telefone string) error {
	c, err := a.buscarNome(nome)
	if err != nil {
		return err
	}
	c.Telefone = telefone
	a.contatos[nome] = c
	return nil
}

// Remover apaga um contato.
func (a *Agenda) Remover(nome string) error {
	if _, err := a.buscarNome(nome); err != nil {
		return err
	}
	delete(a.contatos, nome)
	return nil
}

// Listar devolve os contatos em ordem alfabetica.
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

// Buscar procura um texto no nome e no email, sem diferenciar
// maiusculas.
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
