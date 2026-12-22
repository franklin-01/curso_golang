package armazem

import (
	"fmt"
	"strconv"
	"strings"
)

func paraTexto(m map[string]string) ([]byte, error) {
	var s strings.Builder
	for _, chave := range ordenadas(m) {
		fmt.Fprintf(&s, "%q=%q\n", chave, m[chave])
	}
	return []byte(s.String()), nil
}

func lerLinha(linha string) (chave, texto string, err error) {
	inicio, err := strconv.QuotedPrefix(linha)
	if err != nil {
		return "", "", err
	}
	resto, ok := strings.CutPrefix(linha[len(inicio):], "=")
	if !ok {
		return "", "", fmt.Errorf("falta o sinal =")
	}
	if chave, err = strconv.Unquote(inicio); err != nil {
		return "", "", err
	}
	texto, err = strconv.Unquote(resto)
	return chave, texto, err
}

func deTexto(dados []byte) (map[string]string, error) {
	m := make(map[string]string)
	for i, linha := range strings.Split(string(dados), "\n") {
		if linha == "" {
			continue
		}
		chave, texto, err := lerLinha(linha)
		if err != nil {
			return nil, fmt.Errorf("linha %d: %w", i+1, err)
		}
		m[chave] = texto
	}
	return m, nil
}
