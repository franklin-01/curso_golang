// Package comandos interpreta os comandos da agenda.
package comandos

import (
	"errors"
	"fmt"
	"strings"

	"exemplo.com/agenda/contatos"
)

// ErrInvalido indica um comando que nao existe ou esta incompleto.
var ErrInvalido = errors.New("comando invalido")

func separar(linha string) []string {
	partes := strings.Split(linha, ";")
	for i := range partes {
		partes[i] = strings.TrimSpace(partes[i])
	}
	return partes
}

// resposta devolve o texto so quando nao houve erro.
func resposta(texto string, err error) (string, error) {
	if err != nil {
		return "", err
	}
	return texto, nil
}

func juntar(lista []contatos.Contato, fim ...string) string {
	var linhas []string
	for _, c := range lista {
		linhas = append(linhas, c.String())
	}
	linhas = append(linhas, fim...)
	return strings.Join(linhas, "\n")
}

// Executar aplica um comando a agenda e devolve o texto da resposta.
func Executar(a *contatos.Agenda, linha string) (string, error) {
	p := separar(linha)
	switch {
	case p[0] == "adicionar" && len(p) == 4:
		c := contatos.Contato{Nome: p[1], Telefone: p[2], Email: p[3]}
		return resposta("Contato salvo", a.Adicionar(c))
	case p[0] == "telefone" && len(p) == 3:
		return resposta("Telefone atualizado", a.MudarTelefone(p[1], p[2]))
	case p[0] == "remover" && len(p) == 2:
		return resposta("Contato removido", a.Remover(p[1]))
	case p[0] == "buscar" && len(p) == 2:
		achados := a.Buscar(p[1])
		if len(achados) == 0 {
			return "Nada encontrado", nil
		}
		return juntar(achados), nil
	case p[0] == "listar" && len(p) == 1:
		lista := a.Listar()
		return juntar(lista, fmt.Sprintf("Total: %d", len(lista))), nil
	}
	return "", ErrInvalido
}
