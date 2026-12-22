package mural

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
)

type dados struct {
	Proximo int      `json:"proximo"`
	Recados []Recado `json:"recados"`
}

// Arquivo e um Armazem em um arquivo JSON. Crie com Abrir.
type Arquivo struct {
	nome string

	mu    sync.Mutex
	dados dados // protegido por mu
}

// Abrir le o arquivo, que pode ainda nao existir.
func Abrir(nome string) (*Arquivo, error) {
	a := &Arquivo{nome: nome, dados: dados{Proximo: 1}}
	conteudo, err := os.ReadFile(nome)
	if errors.Is(err, os.ErrNotExist) {
		return a, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(conteudo, &a.dados); err != nil {
		return nil, fmt.Errorf("ler %s: %w", nome, err)
	}
	return a, nil
}

// trocar grava os novos dados e so depois os adota. Precisa de mu.
func (a *Arquivo) trocar(novos dados) error {
	conteudo, err := json.MarshalIndent(novos, "", "  ")
	if err != nil {
		return err
	}
	temporario := a.nome + ".tmp"
	if err := os.WriteFile(temporario, conteudo, 0o600); err != nil {
		return err
	}
	if err := os.Rename(temporario, a.nome); err != nil {
		return err
	}
	a.dados = novos
	return nil
}

// Incluir grava um recado e devolve-o com o ID.
func (a *Arquivo) Incluir(r Recado) (Recado, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	r.ID = a.dados.Proximo
	novos := dados{Proximo: r.ID + 1, Recados: append(slices.Clone(a.dados.Recados), r)}
	if err := a.trocar(novos); err != nil {
		return Recado{}, err
	}
	return r, nil
}

// Listar devolve uma pagina dos recados que contem a busca.
func (a *Arquivo) Listar(busca string, pagina, tamanho int) ([]Recado, int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	busca = strings.ToLower(busca)
	var achados []Recado
	for _, r := range slices.Backward(a.dados.Recados) {
		if strings.Contains(strings.ToLower(r.Autor+"\n"+r.Texto), busca) {
			achados = append(achados, r)
		}
	}
	inicio := min((pagina-1)*tamanho, len(achados))
	fim := min(inicio+tamanho, len(achados))
	return achados[inicio:fim], len(achados), nil
}

// Apagar remove um recado.
func (a *Arquivo) Apagar(id int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	i := slices.IndexFunc(a.dados.Recados, func(r Recado) bool { return r.ID == id })
	if i == -1 {
		return ErrNaoExiste
	}
	return a.trocar(dados{Proximo: a.dados.Proximo, Recados: slices.Delete(slices.Clone(a.dados.Recados), i, i+1)})
}
