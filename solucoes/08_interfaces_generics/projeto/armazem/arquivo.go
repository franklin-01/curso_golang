package armazem

import (
	"errors"
	"fmt"
	"os"
)

// arquivo e uma memoria que grava cada mudanca.
type arquivo struct {
	*memoria
	nome      string
	converter func(map[string]string) ([]byte, error)
}

func abrirArquivo(nome string,
	para func(map[string]string) ([]byte, error),
	de func([]byte) (map[string]string, error),
) (Armazem, error) {
	a := &arquivo{memoria: novaMemoria(), nome: nome, converter: para}
	dados, err := os.ReadFile(nome)
	if errors.Is(err, os.ErrNotExist) {
		return a, nil
	}
	if err != nil {
		return nil, err
	}
	textos, err := de(dados)
	if err != nil {
		return nil, fmt.Errorf("ler %s: %w", nome, err)
	}
	if textos != nil {
		a.textos = textos
	}
	return a, nil
}

func (a *arquivo) gravar() error {
	dados, err := a.converter(a.textos)
	if err != nil {
		return err
	}
	return os.WriteFile(a.nome, dados, 0o644)
}

func (a *arquivo) Guardar(chave, texto string) error {
	if err := a.memoria.Guardar(chave, texto); err != nil {
		return err
	}
	return a.gravar()
}

func (a *arquivo) Apagar(chave string) error {
	if err := a.memoria.Apagar(chave); err != nil {
		return err
	}
	return a.gravar()
}
