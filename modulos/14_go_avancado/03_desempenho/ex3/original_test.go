package acessos

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// A versao original, para comparar. Nao altere.

type rotaOriginal struct {
	nome   string
	erros  int
	tempos []int
}

func resumoOriginal(texto string) string {
	var rotas []rotaOriginal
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
				rotas[i] = acrescentarOriginal(rotas[i], status, tempo)
				achou = true
			}
		}
		if !achou {
			rotas = append(rotas, acrescentarOriginal(rotaOriginal{nome: nome}, status, tempo))
		}
	}
	for i := range rotas {
		for j := i + 1; j < len(rotas); j++ {
			a, b := somarOriginal(rotas[i].tempos), somarOriginal(rotas[j].tempos)
			if b > a || b == a && rotas[j].nome < rotas[i].nome {
				rotas[i], rotas[j] = rotas[j], rotas[i]
			}
		}
	}
	saida := ""
	for _, r := range rotas {
		n := len(r.tempos)
		saida += fmt.Sprintf("%s acessos=%d erros=%d media=%d p95=%d\n", r.nome, n, r.erros, somarOriginal(r.tempos)/n, r.tempos[(n*95+99)/100-1])
	}
	return saida
}

func acrescentarOriginal(r rotaOriginal, status, tempo int) rotaOriginal {
	if status >= 500 {
		r.erros++
	}
	r.tempos = append(r.tempos, tempo)
	for i := 0; i < len(r.tempos); i++ {
		for j := i + 1; j < len(r.tempos); j++ {
			if r.tempos[j] < r.tempos[i] {
				r.tempos[i], r.tempos[j] = r.tempos[j], r.tempos[i]
			}
		}
	}
	return r
}

func somarOriginal(tempos []int) int {
	soma := 0
	for _, t := range tempos {
		soma += t
	}
	return soma
}
