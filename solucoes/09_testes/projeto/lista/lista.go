// Package lista guarda tarefas e as regras sobre elas.
package lista

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Os erros devolvidos pela Lista.
var (
	ErrNaoEncontrada = errors.New("tarefa nao encontrada")
	ErrJaConcluida   = errors.New("tarefa ja concluida")
	ErrTexto         = errors.New("texto vazio")
	ErrPrioridade    = errors.New("prioridade invalida")
	ErrData          = errors.New("data invalida")
)

// Tarefa e algo a fazer. Vence fica vazio quando nao ha data.
type Tarefa struct {
	ID         int    `json:"id"`
	Texto      string `json:"texto"`
	Prioridade string `json:"prioridade"`
	Feita      bool   `json:"feita"`
	Vence      string `json:"vence,omitempty"`
}

// Atrasada diz se a tarefa pendente venceu antes de hoje.
func (t Tarefa) Atrasada(hoje time.Time) bool {
	if t.Feita || t.Vence == "" {
		return false
	}
	data, err := time.Parse(time.DateOnly, t.Vence)
	return err == nil && !data.AddDate(0, 0, 1).After(hoje)
}

// Lista guarda as tarefas. Crie com Carregar.
type Lista struct {
	proximo int
	tarefas []Tarefa
}

func peso(prioridade string) int {
	return slices.Index([]string{"alta", "media", "baixa"}, prioridade)
}

// Adicionar cria uma tarefa e devolve o ID dela.
func (l *Lista) Adicionar(texto, prioridade, vence string) (int, error) {
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return 0, ErrTexto
	}
	if peso(prioridade) == -1 {
		return 0, fmt.Errorf("%w: %q", ErrPrioridade, prioridade)
	}
	if vence != "" {
		if _, err := time.Parse(time.DateOnly, vence); err != nil {
			return 0, fmt.Errorf("%w: %q", ErrData, vence)
		}
	}
	t := Tarefa{ID: l.proximo, Texto: strings.TrimSpace(texto), Prioridade: prioridade, Vence: vence}
	l.tarefas = append(l.tarefas, t)
	l.proximo++
	return t.ID, nil
}

func (l *Lista) indice(id int) (int, error) {
	i := slices.IndexFunc(l.tarefas, func(t Tarefa) bool { return t.ID == id })
	if i == -1 {
		return 0, fmt.Errorf("%w: %d", ErrNaoEncontrada, id)
	}
	return i, nil
}

// Concluir marca uma tarefa como feita.
func (l *Lista) Concluir(id int) error {
	i, err := l.indice(id)
	if err != nil {
		return err
	}
	if l.tarefas[i].Feita {
		return fmt.Errorf("%w: %d", ErrJaConcluida, id)
	}
	l.tarefas[i].Feita = true
	return nil
}

// Remover apaga uma tarefa.
func (l *Lista) Remover(id int) error {
	i, err := l.indice(id)
	if err != nil {
		return err
	}
	l.tarefas = slices.Delete(l.tarefas, i, i+1)
	return nil
}

// Tarefas devolve uma copia em ordem: pendentes primeiro, depois por
// prioridade e por ID.
func (l *Lista) Tarefas(todas bool) []Tarefa {
	resultado := []Tarefa{}
	for _, t := range l.tarefas {
		if todas || !t.Feita {
			resultado = append(resultado, t)
		}
	}
	slices.SortFunc(resultado, func(a, b Tarefa) int {
		if a.Feita != b.Feita {
			if a.Feita {
				return 1
			}
			return -1
		}
		return (peso(a.Prioridade)-peso(b.Prioridade))*1000000 + a.ID - b.ID
	})
	return resultado
}
