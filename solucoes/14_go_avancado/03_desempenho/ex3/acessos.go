// Package acessos resume o registro de acessos de um site.
package acessos

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

type rota struct {
	nome   string
	erros  int
	soma   int
	tempos []int
}

func soTem(s string, de, ate byte) bool {
	for i := range len(s) {
		if s[i] < de || s[i] > ate {
			return false
		}
	}
	return s != ""
}

// interpretar divide a linha; nome e o metodo e o caminho.
func interpretar(linha string) (nome string, status, tempo int, ok bool) {
	resto, t, ok1 := cortarFim(linha)
	nome, s, ok2 := cortarFim(resto)
	metodo, caminho, ok3 := strings.Cut(nome, " ")
	if !ok1 || !ok2 || !ok3 || !soTem(metodo, 'A', 'Z') || !strings.HasPrefix(caminho, "/") || strings.ContainsFunc(caminho, espaco) || len(s) != 3 || !soTem(s, '0', '9') || !soTem(t, '0', '9') {
		return "", 0, 0, false
	}
	tempo, err := strconv.Atoi(t)
	if err != nil {
		return "", 0, 0, false
	}
	status, _ = strconv.Atoi(s)
	return nome, status, tempo, true
}

func espaco(r rune) bool { return r < 128 && unicode.IsSpace(r) }

// cortarFim separa o que vem depois do ultimo espaco.
func cortarFim(s string) (antes, depois string, ok bool) {
	i := strings.LastIndexByte(s, ' ')
	if i < 0 {
		return "", "", false
	}
	return s[:i], s[i+1:], true
}

// Resumo mostra, para cada rota, da que gastou mais tempo para a que
// gastou menos: os acessos, os erros (status 500 ou maior), a media e o
// tempo que 95% dos acessos nao passaram. Linhas invalidas sao ignoradas.
func Resumo(texto string) string {
	porNome := make(map[string]*rota)
	var rotas []*rota
	for linha := range strings.SplitSeq(texto, "\n") {
		nome, status, tempo, ok := interpretar(linha)
		if !ok {
			continue
		}
		r := porNome[nome]
		if r == nil {
			r = &rota{nome: nome}
			porNome[nome] = r
			rotas = append(rotas, r)
		}
		if status >= 500 {
			r.erros++
		}
		r.soma += tempo
		r.tempos = append(r.tempos, tempo)
	}
	slices.SortFunc(rotas, func(a, b *rota) int {
		return cmp.Or(cmp.Compare(b.soma, a.soma), cmp.Compare(a.nome, b.nome))
	})
	var saida strings.Builder
	for _, r := range rotas {
		slices.Sort(r.tempos)
		n := len(r.tempos)
		fmt.Fprintf(&saida, "%s acessos=%d erros=%d media=%d p95=%d\n", r.nome, n, r.erros, r.soma/n, r.tempos[(n*95+99)/100-1])
	}
	return saida.String()
}
