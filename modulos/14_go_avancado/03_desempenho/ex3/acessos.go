// Package acessos resume o registro de acessos de um site.
package acessos

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type rota struct {
	nome   string
	erros  int
	tempos []int // em ordem crescente
}

// Resumo mostra, para cada rota, da que gastou mais tempo para a que
// gastou menos: os acessos, os erros (status 500 ou maior), a media e o
// tempo que 95% dos acessos nao passaram. Linhas invalidas sao ignoradas.
func Resumo(texto string) string {
	var rotas []rota
	for _, linha := range strings.Split(texto, "\n") {
		formato := regexp.MustCompile(`^([A-Z]+) (/\S*) (\d{3}) (\d+)$`)
		partes := formato.FindStringSubmatch(linha)
		if partes == nil {
			continue
		}
		nome := partes[1] + " " + partes[2]
		status, _ := strconv.Atoi(partes[3])
		tempo, err := strconv.Atoi(partes[4])
		if err != nil {
			continue
		}
		achou := false
		for i := range rotas {
			if rotas[i].nome == nome {
				rotas[i] = acrescentar(rotas[i], status, tempo)
				achou = true
			}
		}
		if !achou {
			rotas = append(rotas, acrescentar(rota{nome: nome}, status, tempo))
		}
	}
	ordenarRotas(rotas)
	saida := ""
	for _, r := range rotas {
		n := len(r.tempos)
		saida += fmt.Sprintf("%s acessos=%d erros=%d media=%d p95=%d\n", r.nome, n, r.erros, somar(r.tempos)/n, r.tempos[(n*95+99)/100-1])
	}
	return saida
}

func acrescentar(r rota, status, tempo int) rota {
	if status >= 500 {
		r.erros++
	}
	r.tempos = append(r.tempos, tempo)
	// mantem os tempos em ordem
	for i := 0; i < len(r.tempos); i++ {
		for j := i + 1; j < len(r.tempos); j++ {
			if r.tempos[j] < r.tempos[i] {
				r.tempos[i], r.tempos[j] = r.tempos[j], r.tempos[i]
			}
		}
	}
	return r
}

func somar(tempos []int) int {
	soma := 0
	for _, t := range tempos {
		soma += t
	}
	return soma
}

func ordenarRotas(rotas []rota) {
	for i := range rotas {
		for j := i + 1; j < len(rotas); j++ {
			a, b := somar(rotas[i].tempos), somar(rotas[j].tempos)
			if b > a || b == a && rotas[j].nome < rotas[i].nome {
				rotas[i], rotas[j] = rotas[j], rotas[i]
			}
		}
	}
}
