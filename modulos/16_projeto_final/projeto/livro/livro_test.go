package livro

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

func dia(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

func TestLerValor(t *testing.T) {
	for s, certo := range map[string]int64{
		"0": 0, "7": 700, "12,5": 1250, "12,50": 1250, "0,05": 5, "-34,56": -3456, "1.234,56": 123456, "1.234.567": 123456700,
		"1234567,89": 123456789, " R$ 10,00 ": 1000, "-R$ 1.000": -100000, "R$5": 500, "999999999,99": 99999999999,
	} {
		if v, err := LerValor(s); v != certo || err != nil {
			t.Errorf("LerValor(%q) deu %d e %v; o certo e %d", s, v, err, certo)
		}
	}
	for _, s := range []string{"", "x", "-", "R$", ",50", "1,", "1,234", "1.5", "1.23,00", "12.34.567", ".123", "1..234", "1234.567", "1,2,3", "--5", "+5", "1 000", "1e3", "٣", "1000000000", "99999999999999999999999"} {
		if v, err := LerValor(s); err == nil {
			t.Errorf("LerValor(%q) deu %d, sem erro", s, v)
		}
	}
}

func TestReais(t *testing.T) {
	for v, certo := range map[int64]string{0: "R$ 0,00", 5: "R$ 0,05", -5: "-R$ 0,05", 123456: "R$ 1.234,56", -100000: "-R$ 1.000,00", 99999: "R$ 999,99", 123456789012: "R$ 1.234.567.890,12", math.MinInt64 + 1: "-R$ 92.233.720.368.547.758,07"} {
		if s := Reais(v); s != certo {
			t.Errorf("Reais(%d) deu %q; o certo e %q", v, s, certo)
		}
	}
}

func TestValidar(t *testing.T) {
	bom := Lancamento{ID: 3, Data: dia("2026-03-05"), Descricao: "  feira   do\tbairro ", Categoria: " Mercado Livre ", Centavos: -500}
	certo := Lancamento{ID: 3, Data: dia("2026-03-05"), Descricao: "feira do bairro", Categoria: "mercado livre", Centavos: -500}
	if l, err := bom.Validar(); l != certo || err != nil {
		t.Errorf("Validar deu %+v e %v; o certo e %+v", l, err, certo)
	}
	limite := bom
	limite.Descricao, limite.Categoria = strings.Repeat("ã", 100), strings.Repeat("é", 30)
	if _, err := limite.Validar(); err != nil {
		t.Errorf("com 100 e 30 letras, Validar deu %v", err)
	}
	for nome, mudar := range map[string]func(*Lancamento){
		"descricao vazia":   func(l *Lancamento) { l.Descricao = "  " },
		"descricao longa":   func(l *Lancamento) { l.Descricao = strings.Repeat("a", 101) },
		"categoria vazia":   func(l *Lancamento) { l.Categoria = "" },
		"categoria longa":   func(l *Lancamento) { l.Categoria = strings.Repeat("a", 31) },
		"valor zero":        func(l *Lancamento) { l.Centavos = 0 },
		"valor alto demais": func(l *Lancamento) { l.Centavos = 100_000_000_000 },
		"despesa alta":      func(l *Lancamento) { l.Centavos = -100_000_000_000 },
		"ano 1999":          func(l *Lancamento) { l.Data = dia("1999-12-31") },
		"ano 2101":          func(l *Lancamento) { l.Data = dia("2101-01-01") },
		"sem data":          func(l *Lancamento) { l.Data = time.Time{} },
	} {
		l := bom
		mudar(&l)
		if _, err := l.Validar(); err == nil {
			t.Errorf("%s: Validar nao deu erro", nome)
		}
	}
	_, err := Lancamento{}.Validar()
	if err == nil {
		t.Fatal("o lancamento vazio foi aceito")
	}
	for _, s := range []string{"data", "descricao", "categoria", "valor"} {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("os erros do lancamento vazio nao falam de %q:\n%v", s, err)
		}
	}
}

func TestMes(t *testing.T) {
	m, err := LerMes("2026-03")
	if m != "2026-03" || err != nil || !m.Inicio().Equal(dia("2026-03-01")) {
		t.Errorf("LerMes deu %q e %v, com o inicio em %v", m, err, m.Inicio())
	}
	if s := fmt.Sprintf("%s %s %s %s", m.Somar(1), m.Somar(-3), m.Somar(12), m.Somar(0)); s != "2026-04 2025-12 2027-03 2026-03" {
		t.Errorf("Somar 1, -3, 12 e 0 deu %s", s)
	}
	for _, s := range []string{"", "2026", "2026-13", "2026-3", "2026-03-01", "março", "1999-12", "2101-01"} {
		if m, err := LerMes(s); err == nil {
			t.Errorf("LerMes(%q) deu %q, sem erro", s, m)
		}
	}
}

func TestResumir(t *testing.T) {
	lista := []Lancamento{
		{Categoria: "salario", Centavos: 300000}, {Categoria: "casa", Centavos: -100000}, {Categoria: "mercado", Centavos: -20000},
		{Categoria: "mercado", Centavos: -3456}, {Categoria: "lazer", Centavos: -100000}, {Categoria: "casa", Centavos: 5000},
	}
	r := Resumir(lista, map[string]int64{"mercado": 20000, "casa": 100000, "viagem": 50000})
	if r.Receitas != 305000 || r.Despesas != 223456 || r.Saldo() != 81544 {
		t.Errorf("receitas %d, despesas %d e saldo %d; o certo e 305000, 223456 e 81544", r.Receitas, r.Despesas, r.Saldo())
	}
	s := ""
	for _, g := range r.Gastos {
		s += fmt.Sprintf("%s %d/%d %v, ", g.Categoria, g.Centavos, g.Limite, g.Passou())
	}
	if certo := "casa 100000/100000 false, lazer 100000/0 false, mercado 23456/20000 true, viagem 0/50000 false, "; s != certo {
		t.Errorf("os gastos sao\n%s\no certo (os maiores primeiro; no empate, por nome) e\n%s", s, certo)
	}
	if r := Resumir(nil, nil); r.Receitas != 0 || r.Despesas != 0 || len(r.Gastos) != 0 {
		t.Errorf("sem lancamentos, o resumo e %+v", r)
	}
}
