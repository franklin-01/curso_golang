// Package registros le e junta os registros de varios servidores.
package registros

import (
	"bufio"
	"fmt"
	"io"
	"iter"
	"strings"
	"time"
)

// Linha de um registro.
type Linha struct {
	Hora  time.Time
	Texto string
}

func interpretar(s string) (Linha, error) {
	hora, texto, _ := strings.Cut(s, " ")
	h, err := time.Parse(time.RFC3339, hora)
	return Linha{Hora: h, Texto: texto}, err
}

// Ler entrega uma linha por vez. Um erro encerra a sequencia.
func Ler(r io.Reader) iter.Seq2[Linha, error] {
	return func(yield func(Linha, error) bool) {
		sc := bufio.NewScanner(r)
		n := 0
		for sc.Scan() {
			n++
			if strings.TrimSpace(sc.Text()) == "" {
				continue
			}
			l, err := interpretar(sc.Text())
			if err != nil {
				yield(Linha{}, fmt.Errorf("linha %d: %w", n, err))
				return
			}
			if !yield(l, nil) {
				return
			}
		}
		if err := sc.Err(); err != nil {
			yield(Linha{}, fmt.Errorf("linha %d: %w", n+1, err))
		}
	}
}

// espera e uma fonte com a linha que aguarda a vez.
type espera struct {
	proximo func() (Linha, error, bool)
	linha   Linha
	tem     bool
}

func (e *espera) avancar() (err error) {
	e.linha, err, e.tem = e.proximo()
	return err
}

// menor devolve a fonte com a hora mais antiga, ou nil no fim de todas.
func menor(fontes []*espera) *espera {
	var m *espera
	for _, e := range fontes {
		if e.tem && (m == nil || e.linha.Hora.Before(m.linha.Hora)) {
			m = e
		}
	}
	return m
}

// Intercalar junta fontes que ja estao em ordem de hora.
func Intercalar(fontes ...iter.Seq2[Linha, error]) iter.Seq2[Linha, error] {
	return func(yield func(Linha, error) bool) {
		var esperas []*espera
		for _, f := range fontes {
			proximo, parar := iter.Pull2(f)
			defer parar()
			e := &espera{proximo: proximo}
			if err := e.avancar(); err != nil {
				yield(Linha{}, err)
				return
			}
			esperas = append(esperas, e)
		}
		for e := menor(esperas); e != nil; e = menor(esperas) {
			if !yield(e.linha, nil) {
				return
			}
			if err := e.avancar(); err != nil {
				yield(Linha{}, err)
				return
			}
		}
	}
}
