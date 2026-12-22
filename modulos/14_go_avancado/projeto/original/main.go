// O programa vendas faz um relatorio das vendas. A entrada tem linhas com
// data;loja;produto;quantidade;centavos.
package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type venda struct {
	data, loja, produto string
	quantidade, preco   int
}

type total struct {
	nome  string
	valor int
}

func ler(r io.Reader) string {
	texto := ""
	pedaco := make([]byte, 512)
	for {
		n, err := r.Read(pedaco)
		texto += string(pedaco[:n])
		if err != nil {
			return texto
		}
	}
}

func interpretar(linha string) (venda, bool) {
	numero := regexp.MustCompile(`^[0-9]{1,9}$`)
	nome := regexp.MustCompile(`^[^;]+$`)
	campos := strings.Split(linha, ";")
	if len(campos) != 5 {
		return venda{}, false
	}
	if _, err := time.Parse("2006-01-02", campos[0]); err != nil {
		return venda{}, false
	}
	if !nome.MatchString(campos[1]) || !nome.MatchString(campos[2]) || !numero.MatchString(campos[3]) || !numero.MatchString(campos[4]) {
		return venda{}, false
	}
	quantidade, _ := strconv.Atoi(campos[3])
	preco, _ := strconv.Atoi(campos[4])
	if quantidade == 0 {
		return venda{}, false
	}
	return venda{campos[0], campos[1], campos[2], quantidade, preco}, true
}

func somar(totais []total, nome string, valor int) []total {
	for i := range totais {
		if totais[i].nome == nome {
			totais[i].valor += valor
			return totais
		}
	}
	return append(totais, total{nome, valor})
}

func ordenar(totais []total) []total {
	for i := 0; i < len(totais); i++ {
		for j := 0; j < len(totais)-1; j++ {
			a, b := totais[j], totais[j+1]
			if b.valor > a.valor || b.valor == a.valor && b.nome < a.nome {
				totais[j], totais[j+1] = b, a
			}
		}
	}
	return totais
}

func reais(centavos int) string { return fmt.Sprintf("R$ %d,%02d", centavos/100, centavos%100) }

func main() {
	texto := ler(os.Stdin)
	linhas := strings.Split(texto, "\n")
	if linhas[len(linhas)-1] == "" {
		linhas = linhas[:len(linhas)-1]
	}
	var vendas []venda
	erradas, primeira := 0, 0
	for i, linha := range linhas {
		v, ok := interpretar(linha)
		if !ok {
			erradas++
			if primeira == 0 {
				primeira = i + 1
			}
			continue
		}
		vendas = append(vendas, v)
	}

	geral := 0
	var lojas, produtos, dias []total
	for _, v := range vendas {
		valor := v.quantidade * v.preco
		geral += valor
		lojas = ordenar(somar(lojas, v.loja, valor))
		produtos = ordenar(somar(produtos, v.produto, v.quantidade))
		dias = somar(dias, v.data, valor)
	}
	dias = ordenar(dias)

	fmt.Printf("linhas: %d\n", len(linhas))
	if erradas > 0 {
		fmt.Printf("erradas: %d, a primeira na linha %d\n", erradas, primeira)
	}
	fmt.Println("total:", reais(geral))
	fmt.Println("lojas:")
	for _, l := range lojas {
		fmt.Printf("  %s %s\n", l.nome, reais(l.valor))
	}
	fmt.Println("mais vendidos:")
	for i, p := range produtos {
		if i == 5 {
			break
		}
		fmt.Printf("  %d. %s %d\n", i+1, p.nome, p.valor)
	}
	if len(dias) > 0 {
		fmt.Printf("melhor dia: %s %s\n", dias[0].nome, reais(dias[0].valor))
	}
	fmt.Println("dias com vendas:", len(dias))
}
