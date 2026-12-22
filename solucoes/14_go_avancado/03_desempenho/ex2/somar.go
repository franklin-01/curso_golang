// Package somar soma colunas de arquivos enormes.
package somar

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"iter"
	"strconv"
)

const linhaMaxima = 1 << 20

// Campos divide a linha, sem copiar nada: cada campo e um pedaco dela.
func Campos(linha []byte, sep byte) iter.Seq[[]byte] {
	return func(yield func([]byte) bool) {
		for {
			i := bytes.IndexByte(linha, sep)
			if i < 0 {
				yield(linha)
				return
			}
			if !yield(linha[:i]) {
				return
			}
			linha = linha[i+1:]
		}
	}
}

// numero le o campo n da linha.
func numero(linha []byte, n int) (int64, error) {
	i := 0
	for campo := range Campos(linha, ';') {
		if i == n {
			return strconv.ParseInt(string(campo), 10, 64)
		}
		i++
	}
	return 0, fmt.Errorf("a coluna %d nao existe", n)
}

// Coluna soma a coluna n de um arquivo separado por ponto e virgula.
func Coluna(r io.Reader, n int) (int64, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), linhaMaxima+1)
	var soma int64
	linha := 0
	for sc.Scan() {
		linha++
		if len(sc.Bytes()) == 0 {
			continue
		}
		valor, err := numero(sc.Bytes(), n)
		if err != nil {
			return 0, fmt.Errorf("linha %d: %w", linha, err)
		}
		soma += valor
	}
	if err := sc.Err(); err != nil {
		return 0, fmt.Errorf("linha %d: %w", linha+1, err)
	}
	return soma, nil
}
