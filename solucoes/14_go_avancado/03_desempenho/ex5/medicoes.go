// Package medicoes resume arquivos enormes de temperaturas.
package medicoes

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
)

// Cidade com o resumo das medicoes, em decimos de grau.
type Cidade struct {
	Nome     string
	Min, Max int
	Soma     int64
	Quantas  int
}

func (a *Cidade) juntar(c *Cidade) {
	a.Min = min(a.Min, c.Min)
	a.Max = max(a.Max, c.Max)
	a.Soma += c.Soma
	a.Quantas += c.Quantas
}

func algarismo(c byte) bool { return '0' <= c && c <= '9' }

// decimos le -12.3 como -123.
func decimos(b []byte) (int, bool) {
	negativo := len(b) > 0 && b[0] == '-'
	if negativo {
		b = b[1:]
	}
	if len(b) < 3 || len(b) > 4 || b[len(b)-2] != '.' {
		return 0, false
	}
	n := 0
	for i, c := range b {
		if i == len(b)-2 {
			continue // o ponto
		}
		if !algarismo(c) {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	if negativo {
		return -n, true
	}
	return n, true
}

// ajustar avanca o corte ate o comeco de uma linha.
func ajustar(r io.ReaderAt, corte, tamanho int64) (int64, error) {
	if corte == 0 {
		return 0, nil
	}
	corte-- // se o byte anterior ja e a quebra, o corte esta certo
	buf := make([]byte, 256)
	for corte < tamanho {
		n, err := r.ReadAt(buf, corte)
		if i := bytes.IndexByte(buf[:n], '\n'); i >= 0 {
			return corte + int64(i) + 1, nil
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return 0, err
		}
		corte += int64(n)
	}
	return tamanho, nil
}

func resumir(r io.Reader) (map[string]*Cidade, error) {
	m := make(map[string]*Cidade)
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 256<<10), 1<<20)
	for sc.Scan() {
		linha := sc.Bytes()
		i := bytes.LastIndexByte(linha, ';')
		if i < 1 {
			return nil, fmt.Errorf("linha invalida: %q", linha)
		}
		n, ok := decimos(linha[i+1:])
		if !ok {
			return nil, fmt.Errorf("temperatura invalida: %q", linha)
		}
		c := m[string(linha[:i])]
		if c == nil {
			c = &Cidade{Nome: string(linha[:i]), Min: n, Max: n}
			m[c.Nome] = c
		}
		c.Min, c.Max = min(c.Min, n), max(c.Max, n)
		c.Soma += int64(n)
		c.Quantas++
	}
	return m, sc.Err()
}

// Processar resume o arquivo com partes goroutines.
func Processar(r io.ReaderAt, tamanho int64, partes int) ([]Cidade, error) {
	partes = max(partes, 1)
	cortes := make([]int64, partes+1)
	for i := range cortes {
		var err error
		if cortes[i], err = ajustar(r, tamanho*int64(i)/int64(partes), tamanho); err != nil {
			return nil, err
		}
	}
	cortes[partes] = tamanho

	resumos := make([]map[string]*Cidade, partes)
	erros := make([]error, partes)
	var wg sync.WaitGroup
	for i := range partes {
		wg.Go(func() {
			resumos[i], erros[i] = resumir(io.NewSectionReader(r, cortes[i], cortes[i+1]-cortes[i]))
		})
	}
	wg.Wait()
	if err := errors.Join(erros...); err != nil {
		return nil, err
	}

	total := make(map[string]*Cidade)
	for _, m := range resumos {
		for nome, c := range m {
			if a := total[nome]; a != nil {
				a.juntar(c)
			} else {
				total[nome] = c
			}
		}
	}
	lista := make([]Cidade, 0, len(total))
	for _, c := range total {
		lista = append(lista, *c)
	}
	slices.SortFunc(lista, func(a, b Cidade) int { return strings.Compare(a.Nome, b.Nome) })
	return lista, nil
}
