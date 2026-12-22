// Package lista guarda tarefas e as regras sobre elas.
package lista

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// ErrNaoEncontrada indica que nao ha tarefa com o ID pedido.
var ErrNaoEncontrada = errors.New("tarefa nao encontrada")

// As prioridades aceitas.
const (
	Alta  = "alta"
	Media = "media"
	Baixa = "baixa"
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
	data, err := LerData(t.Vence)
	return err == nil && data.Before(hoje)
}

// Lista guarda as tarefas. Crie com Carregar.
type Lista struct {
	proximo int
	tarefas []Tarefa
}

// LerData interpreta uma data no formato 2026-03-10.
func LerData(texto string) (time.Time, error) {
	data, err := time.Parse(time.DateOnly, texto)
	if err != nil {
		return time.Time{}, fmt.Errorf("data invalida: %q", texto)
	}
	return data, nil
}

func peso(prioridade string) int {
	switch prioridade {
	case Alta:
		return 0
	case Media:
		return 1
	}
	return 2
}

// Adicionar cria uma tarefa e devolve o ID dela.
func (l *Lista) Adicionar(texto, prioridade, vence string) (int, error) {
	if prioridade != Alta && prioridade != Media && prioridade != Baixa {
		return 0, fmt.Errorf("prioridade invalida: %q", prioridade)
	}
	if vence != "" {
		if _, err := LerData(vence); err != nil {
			return 0, err
		}
	}
	t := Tarefa{ID: l.proximo, Texto: texto, Prioridade: prioridade, Vence: vence}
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
		return fmt.Errorf("a tarefa %d ja esta concluida", id)
	}
	l.tarefas[i].Feita = true
	return nil
}

// Remover apaga uma tarefa. O ID dela nao volta a ser usado.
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
		if d := peso(a.Prioridade) - peso(b.Prioridade); d != 0 {
			return d
		}
		return a.ID - b.ID
	})
	return resultado
}

// Pendentes conta as tarefas que faltam fazer.
func (l *Lista) Pendentes() int {
	return len(l.Tarefas(false))
}
