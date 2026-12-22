// Package planilha le e escreve lancamentos em CSV, com ponto e virgula.
package planilha

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"iter"
	"slices"
	"strings"
	"time"

	"exemplo.com/financas/livro"
)

var cabecalho = []string{"data", "descricao", "categoria", "valor"}

const marcaUTF8 = "\xef\xbb\xbf" // alguns programas do Windows escrevem

// Interpretar monta e valida um lancamento a partir de textos.
func Interpretar(data, descricao, categoria, valor string) (livro.Lancamento, error) {
	d, errData := time.Parse(time.DateOnly, data)
	if errData != nil {
		errData = fmt.Errorf("data invalida: %q; use AAAA-MM-DD", data)
	}
	centavos, errValor := livro.LerValor(valor)
	if err := errors.Join(errData, errValor); err != nil {
		return livro.Lancamento{}, err
	}
	return livro.Lancamento{Data: d, Descricao: descricao, Categoria: categoria, Centavos: centavos}.Validar()
}

// Ler entrega um lancamento por linha. Um erro encerra a sequencia.
func Ler(r io.Reader) iter.Seq2[livro.Lancamento, error] {
	return func(yield func(livro.Lancamento, error) bool) {
		b := bufio.NewReader(r)
		if inicio, _ := b.Peek(len(marcaUTF8)); string(inicio) == marcaUTF8 {
			b.Discard(len(marcaUTF8))
		}
		c := csv.NewReader(b)
		c.Comma = ';'
		c.FieldsPerRecord = len(cabecalho)
		campos, err := c.Read()
		if err != nil || !slices.Equal(campos, cabecalho) {
			yield(livro.Lancamento{}, fmt.Errorf("a primeira linha precisa ser %s", strings.Join(cabecalho, ";")))
			return
		}
		for {
			campos, err := c.Read()
			if errors.Is(err, io.EOF) {
				return
			}
			var erroCSV *csv.ParseError
			if errors.As(err, &erroCSV) {
				err = fmt.Errorf("linha %d: %w", erroCSV.Line, erroCSV.Err)
			}
			var l livro.Lancamento
			if err == nil {
				if l, err = Interpretar(campos[0], campos[1], campos[2], campos[3]); err != nil {
					n, _ := c.FieldPos(0)
					err = fmt.Errorf("linha %d: %w", n, err)
				}
			}
			if !yield(l, err) || err != nil {
				return
			}
		}
	}
}

// Escrever grava o cabecalho e uma linha por lancamento.
func Escrever(w io.Writer, lista []livro.Lancamento) error {
	c := csv.NewWriter(w)
	c.Comma = ';'
	c.Write(cabecalho) // os erros ficam guardados ate o c.Error
	for _, l := range lista {
		valor := strings.Replace(livro.Reais(l.Centavos), "R$ ", "", 1)
		c.Write([]string{l.Data.Format(time.DateOnly), l.Descricao, l.Categoria, valor})
	}
	c.Flush()
	return c.Error()
}
