// Package armazem guarda textos por chave, em lugares diferentes.
package armazem

import (
	"errors"
	"fmt"
)

// Armazem e um lugar para guardar textos.
type Armazem interface {
	Guardar(chave, texto string) error
	Pegar(chave string) (string, error)
	Apagar(chave string) error
	// Chaves devolve as chaves em ordem alfabetica.
	Chaves() ([]string, error)
}

var (
	// ErrNaoExiste indica uma chave ausente.
	ErrNaoExiste = errors.New("chave nao existe")
	// ErrTipo indica um tipo de armazem que Abrir nao conhece.
	ErrTipo = errors.New("tipo desconhecido")
)

// Abrir cria ou abre um armazem: memoria, json ou texto.
func Abrir(tipo, arquivo string) (Armazem, error) {
	switch tipo {
	case "memoria":
		return novaMemoria(), nil
	case "json":
		return abrirArquivo(arquivo, paraJSON, deJSON)
	case "texto":
		return abrirArquivo(arquivo, paraTexto, deTexto)
	}
	return nil, fmt.Errorf("%w: %q", ErrTipo, tipo)
}
