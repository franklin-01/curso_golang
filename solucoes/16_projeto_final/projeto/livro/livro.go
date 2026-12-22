// Package livro tem as regras do controle financeiro.
package livro

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	centavosMaximo  = 99_999_999_999
	descricaoMaxima = 100
	categoriaMaxima = 30
	anoMinimo       = 2000
	anoMaximo       = 2100
)

// ErrNaoExiste indica um lancamento desconhecido, ou de outra conta.
var ErrNaoExiste = errors.New("lancamento nao existe")

var errValor = errors.New("valor invalido: use, por exemplo, 1.234,56")

func soAlgarismos(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}

// semPontos tira os pontos de milhar, que precisam estar no lugar certo.
func semPontos(s string) (string, bool) {
	grupos := strings.Split(s, ".")
	for i, g := range grupos {
		if !soAlgarismos(g) || i > 0 && len(g) != 3 || i == 0 && len(grupos) > 1 && len(g) > 3 {
			return "", false
		}
	}
	return strings.Join(grupos, ""), true
}

// LerValor le um valor em reais, e o devolve em centavos.
func LerValor(s string) (int64, error) {
	s, negativo := strings.CutPrefix(strings.TrimSpace(s), "-")
	s = strings.TrimSpace(strings.TrimPrefix(s, "R$"))
	inteiros, decimais, temVirgula := strings.Cut(s, ",")
	inteiros, ok := semPontos(inteiros)
	if !ok || temVirgula && (len(decimais) > 2 || !soAlgarismos(decimais)) {
		return 0, errValor
	}
	n, err := strconv.ParseInt(inteiros+(decimais + "00")[:2], 10, 64)
	if err != nil || n > centavosMaximo {
		return 0, errValor
	}
	if negativo {
		n = -n
	}
	return n, nil
}

// Reais escreve um valor como R$ 1.234,56.
func Reais(centavos int64) string {
	sinal := ""
	if centavos < 0 {
		sinal, centavos = "-", -centavos
	}
	inteiros := strconv.FormatInt(centavos/100, 10)
	for i := len(inteiros) - 3; i > 0; i -= 3 {
		inteiros = inteiros[:i] + "." + inteiros[i:]
	}
	return fmt.Sprintf("%sR$ %s,%02d", sinal, inteiros, centavos%100)
}

// Lancamento de uma receita, ou de uma despesa (Centavos negativo).
type Lancamento struct {
	ID        int64
	Data      time.Time
	Descricao string
	Categoria string
	Centavos  int64
}

// ArrumarCategoria deixa o nome como ele e guardado.
func ArrumarCategoria(s string) (string, error) {
	s = strings.ToLower(strings.Join(strings.Fields(s), " "))
	if n := utf8.RuneCountInString(s); n < 1 || n > categoriaMaxima {
		return "", fmt.Errorf("a categoria precisa ter de 1 a %d letras", categoriaMaxima)
	}
	return s, nil
}

// Validar devolve o lancamento arrumado, ou todos os erros.
func (l Lancamento) Validar() (Lancamento, error) {
	var erros []error
	if l.Data.Year() < anoMinimo || l.Data.Year() > anoMaximo {
		erros = append(erros, fmt.Errorf("a data precisa ser de %d a %d", anoMinimo, anoMaximo))
	}
	l.Descricao = strings.Join(strings.Fields(l.Descricao), " ")
	if n := utf8.RuneCountInString(l.Descricao); n < 1 || n > descricaoMaxima {
		erros = append(erros, fmt.Errorf("a descricao precisa ter de 1 a %d letras", descricaoMaxima))
	}
	categoria, err := ArrumarCategoria(l.Categoria)
	if err != nil {
		erros = append(erros, err)
	}
	l.Categoria = categoria
	if l.Centavos == 0 || max(l.Centavos, -l.Centavos) > centavosMaximo {
		erros = append(erros, errors.New("o valor nao pode ser zero, nem passar de 1 bilhao"))
	}
	if len(erros) > 0 {
		return Lancamento{}, errors.Join(erros...)
	}
	return l, nil
}

const formatoMes = "2006-01"

// Mes no formato AAAA-MM.
type Mes string

// MesDe devolve o mes de uma data.
func MesDe(t time.Time) Mes { return Mes(t.Format(formatoMes)) }

// LerMes confere o formato e o ano.
func LerMes(s string) (Mes, error) {
	t, err := time.Parse(formatoMes, s)
	if err != nil || t.Year() < anoMinimo || t.Year() > anoMaximo {
		return "", fmt.Errorf("mes invalido: %q; use, por exemplo, 2026-03", s)
	}
	return Mes(s), nil
}

// Inicio devolve o dia 1.
func (m Mes) Inicio() time.Time {
	t, _ := time.Parse(formatoMes, string(m)) // LerMes ja conferiu
	return t
}

// Somar anda para a frente ou, com um numero negativo, para tras.
func (m Mes) Somar(meses int) Mes { return MesDe(m.Inicio().AddDate(0, meses, 0)) }

// Gasto do mes em uma categoria. Limite 0 quer dizer que nao ha um.
type Gasto struct {
	Categoria string
	Centavos  int64
	Limite    int64
}

// Passou diz se o gasto e maior que o limite.
func (g Gasto) Passou() bool { return g.Limite > 0 && g.Centavos > g.Limite }

// Resumo de um mes. As despesas e os gastos sao positivos.
type Resumo struct {
	Receitas int64
	Despesas int64
	Gastos   []Gasto
}

// Saldo do mes.
func (r Resumo) Saldo() int64 { return r.Receitas - r.Despesas }

// Resumir soma os lancamentos. Os maiores gastos vem primeiro.
func Resumir(lista []Lancamento, limites map[string]int64) Resumo {
	var r Resumo
	gastos := make(map[string]int64)
	for categoria := range limites {
		gastos[categoria] = 0
	}
	for _, l := range lista {
		if l.Centavos > 0 {
			r.Receitas += l.Centavos
			continue
		}
		r.Despesas -= l.Centavos
		gastos[l.Categoria] -= l.Centavos
	}
	for categoria, centavos := range gastos {
		r.Gastos = append(r.Gastos, Gasto{categoria, centavos, limites[categoria]})
	}
	slices.SortFunc(r.Gastos, func(a, b Gasto) int {
		return cmp.Or(cmp.Compare(b.Centavos, a.Centavos), cmp.Compare(a.Categoria, b.Categoria))
	})
	return r
}
