package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/iotest"
)

func relatorioDe(t testing.TB, entrada string) string {
	t.Helper()
	var b strings.Builder
	if err := executar(strings.NewReader(entrada), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// tem confere se o relatorio tem o trecho.
func tem(t *testing.T, entrada, trecho string) {
	t.Helper()
	if s := relatorioDe(t, entrada); !strings.Contains(s, trecho) {
		t.Errorf("falta %q em\n%s", trecho, s)
	}
}

const vendas = "2026-03-10;sul;cafe;2;150\n2026-03-11;norte;pao;10;50\n2026-03-10;sul;pao;1;55\n"

func TestCompleto(t *testing.T) {
	certo := `linhas: 3
total: R$ 8,55
lojas:
  norte R$ 5,00
  sul R$ 3,55
mais vendidos:
  1. pao 11
  2. cafe 2
melhor dia: 2026-03-11 R$ 5,00
dias com vendas: 2
`
	if s := relatorioDe(t, vendas); s != certo {
		t.Errorf("veio\n%s\nesperado\n%s", s, certo)
	}
}

func TestVazio(t *testing.T) {
	if s := relatorioDe(t, ""); s != "linhas: 0\ntotal: R$ 0,00\nlojas:\nmais vendidos:\ndias com vendas: 0\n" {
		t.Errorf("veio %q", s)
	}
}

func TestSemQuebraNoFim(t *testing.T) {
	if relatorioDe(t, vendas) != relatorioDe(t, strings.TrimSuffix(vendas, "\n")) {
		t.Error("a ultima linha sem quebra muda o resultado")
	}
}

func TestLinhasErradas(t *testing.T) {
	for _, linha := range []string{"", "x", "2026-02-30;a;b;1;1", "2026-03-10;;b;1;1", "2026-03-10;a;;1;1", "2026-03-10;a;b;0;1", "2026-03-10;a;b;-1;1", "2026-03-10;a;b;1;", "2026-03-10;a;b;1;1;1", "2026-03-10;a;b;1;1\r", "2026-03-10;a;b;1000000000;1"} {
		tem(t, vendas+linha+"\n"+linha+"\n", "linhas: 5\nerradas: 2, a primeira na linha 4\ntotal: R$ 8,55\n")
	}
}

func TestEmpates(t *testing.T) {
	tem(t, "2026-03-11;b;y;1;5\n2026-03-10;a;x;1;5\n", "  a R$ 0,05\n  b R$ 0,05\nmais vendidos:\n  1. x 1\n  2. y 1\nmelhor dia: 2026-03-10")
}

func TestSoCincoProdutos(t *testing.T) {
	var b strings.Builder
	for i := range 9 {
		fmt.Fprintf(&b, "2026-03-10;a;p%d;%d;1\n", i, i+1)
	}
	s := relatorioDe(t, b.String())
	if !strings.Contains(s, "  5. p4 5\nmelhor dia") {
		t.Errorf("veio\n%s", s)
	}
}

func TestLinhaMaiorQueOBuffer(t *testing.T) {
	nome := strings.Repeat("a", 200_000)
	tem(t, "2026-03-10;"+nome+";x;1;5\n"+vendas, "linhas: 4\ntotal: R$ 8,60\n")
	tem(t, vendas+nome+"\n"+vendas, "linhas: 7\nerradas: 1, a primeira na linha 4\n")
}

func TestErroDeLeitura(t *testing.T) {
	if err := executar(iotest.ErrReader(errors.New("disco")), &strings.Builder{}); err == nil {
		t.Error("o erro de leitura sumiu")
	}
}

func BenchmarkExecutar(b *testing.B) {
	entrada := strings.Repeat(vendas, 5000)
	b.SetBytes(int64(len(entrada)))
	for b.Loop() {
		relatorioDe(b, entrada)
	}
}
