// Package tarefa tem os tipos e as regras das tarefas.
package tarefa

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const tituloMaximo = 100

// ErrNaoExiste indica uma tarefa desconhecida.
var ErrNaoExiste = errors.New("tarefa nao existe")

// Tarefa a fazer. O prazo e uma data, como 2026-03-10, ou vazio.
type Tarefa struct {
	ID        int64    `json:"id"`
	Titulo    string   `json:"titulo"`
	Feita     bool     `json:"feita"`
	Prazo     string   `json:"prazo"`
	Etiquetas []string `json:"etiquetas"`
}

// Filtro escolhe as tarefas de uma lista. Os campos vazios nao filtram.
type Filtro struct {
	Feita    *bool
	Etiqueta string
	Busca    string
	Depois   int64 // so ids maiores
	Limite   int
}

// ErroValidacao diz o problema de cada campo.
type ErroValidacao struct {
	Campos map[string]string
}

func (e *ErroValidacao) Error() string {
	var partes []string
	for _, campo := range slices.Sorted(maps.Keys(e.Campos)) {
		partes = append(partes, campo+": "+e.Campos[campo])
	}
	return strings.Join(partes, "; ")
}

// Validar arruma os campos e devolve a tarefa pronta para gravar.
func (t Tarefa) Validar() (Tarefa, error) {
	campos := make(map[string]string)
	t.Titulo = strings.TrimSpace(t.Titulo)
	if n := utf8.RuneCountInString(t.Titulo); n < 1 || n > tituloMaximo {
		campos["titulo"] = fmt.Sprintf("precisa ter de 1 a %d caracteres", tituloMaximo)
	}
	if t.Prazo != "" {
		if _, err := time.Parse(time.DateOnly, t.Prazo); err != nil {
			campos["prazo"] = "use uma data como 2026-03-10"
		}
	}
	etiquetas := []string{}
	for _, e := range t.Etiquetas {
		e = strings.ToLower(strings.TrimSpace(e))
		if e == "" {
			campos["etiquetas"] = "nao podem ser vazias"
		}
		etiquetas = append(etiquetas, e)
	}
	slices.Sort(etiquetas)
	t.Etiquetas = slices.Compact(etiquetas)
	if len(campos) > 0 {
		return Tarefa{}, &ErroValidacao{Campos: campos}
	}
	return t, nil
}

// Armazem guarda tarefas ja validadas.
type Armazem interface {
	Criar(ctx context.Context, t Tarefa) (Tarefa, error)
	Ver(ctx context.Context, id int64) (Tarefa, error)
	Listar(ctx context.Context, f Filtro) ([]Tarefa, error)
	Mudar(ctx context.Context, t Tarefa) error
	Apagar(ctx context.Context, id int64) error
}
