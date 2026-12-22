package armazem

import (
	"errors"
	"fmt"
	"slices"
)

// memoria guarda tudo em um map, que se perde no fim do programa.
type memoria struct {
	textos map[string]string
}

func novaMemoria() *memoria {
	return &memoria{textos: make(map[string]string)}
}

func (m *memoria) Guardar(chave, texto string) error {
	if chave == "" {
		return errors.New("chave vazia")
	}
	m.textos[chave] = texto
	return nil
}

func (m *memoria) Pegar(chave string) (string, error) {
	texto, ok := m.textos[chave]
	if !ok {
		return "", fmt.Errorf("%s: %w", chave, ErrNaoExiste)
	}
	return texto, nil
}

func (m *memoria) Apagar(chave string) error {
	if _, err := m.Pegar(chave); err != nil {
		return err
	}
	delete(m.textos, chave)
	return nil
}

func (m *memoria) Chaves() ([]string, error) {
	return ordenadas(m.textos), nil
}

func ordenadas(m map[string]string) []string {
	var chaves []string
	for chave := range m {
		chaves = append(chaves, chave)
	}
	slices.Sort(chaves)
	return chaves
}
