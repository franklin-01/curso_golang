// O programa vendas faz um relatorio das vendas. A entrada tem linhas com
// data;loja;produto;quantidade;centavos.
package main

import (
	"bufio"
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"time"
)

type total struct {
	nome  string
	valor int
}

// totais soma valores por nome.
type totais map[string]*int

func (t totais) somar(nome []byte, valor int) {
	if p := t[string(nome)]; p != nil { // esta busca nao aloca
		*p += valor
		return
	}
	t[string(nome)] = &valor
}

func (t totais) emOrdem() []total {
	lista := make([]total, 0, len(t))
	for nome, valor := range t {
		lista = append(lista, total{nome, *valor})
	}
	slices.SortFunc(lista, func(a, b total) int {
		return cmp.Or(cmp.Compare(b.valor, a.valor), cmp.Compare(a.nome, b.nome))
	})
	return lista
}

type relatorio struct {
	linhas, erradas, primeira int
	geral                     int
	lojas, produtos, dias     totais
}

// numero le de 1 a 9 algarismos.
func numero(b []byte) (int, bool) {
	if len(b) < 1 || len(b) > 9 {
		return 0, false
	}
	n := 0
	for _, c := range b {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

// dataValida so confere cada data uma vez: as boas ja estao em dias.
func (r *relatorio) dataValida(b []byte) bool {
	if r.dias[string(b)] != nil {
		return true
	}
	_, err := time.Parse(time.DateOnly, string(b))
	return err == nil
}

// somar acrescenta uma linha, e diz se ela esta certa.
func (r *relatorio) somar(linha []byte) bool {
	var campos [5][]byte
	for i := range 4 {
		j := bytes.IndexByte(linha, ';')
		if j < 0 {
			return false
		}
		campos[i], linha = linha[:j], linha[j+1:]
	}
	campos[4] = linha // se houver outro ;, numero recusa
	quantidade, ok1 := numero(campos[3])
	preco, ok2 := numero(campos[4])
	if !ok1 || !ok2 || quantidade == 0 || len(campos[1]) == 0 || len(campos[2]) == 0 || !r.dataValida(campos[0]) {
		return false
	}
	valor := quantidade * preco
	r.geral += valor
	r.dias.somar(campos[0], valor)
	r.lojas.somar(campos[1], valor)
	r.produtos.somar(campos[2], quantidade)
	return true
}

func ler(entrada io.Reader) (*relatorio, error) {
	r := &relatorio{lojas: make(totais), produtos: make(totais), dias: make(totais)}
	br := bufio.NewReaderSize(entrada, 64<<10)
	var longa []byte // junta as linhas que nao cabem no buffer
	for {
		linha, err := br.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			longa = append(longa, linha...)
			continue
		}
		if len(longa) > 0 {
			longa = append(longa, linha...)
			linha = longa
			longa = longa[:0]
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		if len(linha) > 0 {
			r.linhas++
			if !r.somar(bytes.TrimSuffix(linha, []byte("\n"))) {
				r.erradas++
				if r.primeira == 0 {
					r.primeira = r.linhas
				}
			}
		}
		if err != nil {
			return r, nil
		}
	}
}

func reais(centavos int) string { return fmt.Sprintf("R$ %d,%02d", centavos/100, centavos%100) }

func (r *relatorio) escrever(saida io.Writer) error {
	w := bufio.NewWriter(saida)
	fmt.Fprintf(w, "linhas: %d\n", r.linhas)
	if r.erradas > 0 {
		fmt.Fprintf(w, "erradas: %d, a primeira na linha %d\n", r.erradas, r.primeira)
	}
	fmt.Fprintln(w, "total:", reais(r.geral))
	fmt.Fprintln(w, "lojas:")
	for _, l := range r.lojas.emOrdem() {
		fmt.Fprintf(w, "  %s %s\n", l.nome, reais(l.valor))
	}
	fmt.Fprintln(w, "mais vendidos:")
	produtos := r.produtos.emOrdem()
	for i, p := range produtos[:min(5, len(produtos))] {
		fmt.Fprintf(w, "  %d. %s %d\n", i+1, p.nome, p.valor)
	}
	if dias := r.dias.emOrdem(); len(dias) > 0 {
		fmt.Fprintf(w, "melhor dia: %s %s\n", dias[0].nome, reais(dias[0].valor))
	}
	fmt.Fprintln(w, "dias com vendas:", len(r.dias))
	return w.Flush()
}

func executar(entrada io.Reader, saida io.Writer) error {
	r, err := ler(entrada)
	if err != nil {
		return err
	}
	return r.escrever(saida)
}

func main() {
	if err := executar(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
