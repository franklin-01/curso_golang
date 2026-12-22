// Package perfil guarda as preferencias do usuario.
package perfil

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// ErrSemNome indica um perfil sem nome.
var ErrSemNome = errors.New("perfil sem nome")

// Perfil tem as preferencias de um usuario.
type Perfil struct {
	Nome  string   `json:"nome"`
	Tema  string   `json:"tema"`
	Fotos []string `json:"fotos"`
}

// Padrao e o perfil de quem ainda nao salvou nada.
func Padrao() Perfil {
	return Perfil{Nome: "visitante", Tema: "claro"}
}

// Caminho diz onde o perfil e guardado.
func Caminho() string {
	if c := os.Getenv("PERFIL_ARQUIVO"); c != "" {
		return c
	}
	return "perfil.json"
}

// Salvar grava o perfil.
func Salvar(arquivo string, p Perfil) error {
	if p.Nome == "" {
		return ErrSemNome
	}
	dados, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(arquivo, dados, 0o600)
}

// Carregar le o perfil, ou devolve o padrao se o arquivo nao existe.
func Carregar(arquivo string) (Perfil, error) {
	dados, err := os.ReadFile(arquivo)
	if errors.Is(err, os.ErrNotExist) {
		return Padrao(), nil
	}
	if err != nil {
		return Perfil{}, err
	}
	var p Perfil
	if err := json.Unmarshal(dados, &p); err != nil {
		return Perfil{}, fmt.Errorf("ler %s: %w", arquivo, err)
	}
	return p, nil
}
