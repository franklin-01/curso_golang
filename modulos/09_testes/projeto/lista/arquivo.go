package lista

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// dados e o formato do arquivo.
type dados struct {
	Proximo int      `json:"proximo"`
	Tarefas []Tarefa `json:"tarefas"`
}

// Carregar le a lista. Se o arquivo nao existe, devolve uma lista vazia.
func Carregar(arquivo string) (*Lista, error) {
	conteudo, err := os.ReadFile(arquivo)
	if errors.Is(err, os.ErrNotExist) {
		return &Lista{proximo: 1}, nil
	}
	if err != nil {
		return nil, err
	}
	var d dados
	if err := json.Unmarshal(conteudo, &d); err != nil {
		return nil, fmt.Errorf("ler %s: %w", arquivo, err)
	}
	l := &Lista{proximo: 1, tarefas: d.Tarefas}
	for _, t := range l.tarefas {
		l.proximo = max(l.proximo, t.ID+1)
	}
	return l, nil
}

// Salvar grava a lista. Primeiro grava ao lado e depois troca, para que
// uma interrupcao nao destrua os dados.
func (l *Lista) Salvar(arquivo string) error {
	conteudo, err := json.MarshalIndent(dados{Proximo: l.proximo, Tarefas: l.tarefas}, "", "  ")
	if err != nil {
		return err
	}
	temporario := arquivo + ".tmp"
	if err := os.WriteFile(temporario, conteudo, 0o600); err != nil {
		return err
	}
	return os.Rename(temporario, arquivo)
}
